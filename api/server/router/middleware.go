package router

import (
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/api/httputils"
	"github.com/puzhihao/promhub/pkg/logging"
	"github.com/puzhihao/promhub/pkg/db/model"
	"github.com/puzhihao/promhub/pkg/types"
	"golang.org/x/crypto/bcrypt"
)

const requestIDKey = "request_id"

var requestSeq uint64

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-Id")
		if requestID == "" {
			requestID = fmt.Sprintf("%d-%d", time.Now().UnixNano(), atomic.AddUint64(&requestSeq, 1))
		}
		c.Set(requestIDKey, requestID)
		c.Header("X-Request-Id", requestID)
		c.Next()
	}
}

func AccessLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		latency := time.Since(start)
		requestID := GetRequestID(c)
		if len(c.Errors) > 0 {
			logging.Errorf("http request failed request_id=%s method=%s path=%s raw_query=%q status=%d latency=%s client_ip=%s errors=%q",
				requestID, c.Request.Method, c.FullPath(), c.Request.URL.RawQuery, c.Writer.Status(), latency, c.ClientIP(), c.Errors.String())
			return
		}

		logging.Infof("http request request_id=%s method=%s path=%s raw_query=%q status=%d latency=%s client_ip=%s",
			requestID, c.Request.Method, c.FullPath(), c.Request.URL.RawQuery, c.Writer.Status(), latency, c.ClientIP())
	}
}

func RecoveryLogMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		logging.Errorf("http panic request_id=%s method=%s path=%s client_ip=%s panic=%v stack=%s",
			GetRequestID(c), c.Request.Method, c.FullPath(), c.ClientIP(), recovered, string(debug.Stack()))
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"code":    http.StatusInternalServerError,
			"message": "internal server error",
		})
	})
}

func GetRequestID(c *gin.Context) string {
	if v, ok := c.Get(requestIDKey); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func (pr *promhubRouter) VirtualDatasourceAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req types.GetVirtualDatasourceRequest
		if err := c.ShouldBindUri(&req); err != nil {
			httputils.SetPrometheusFailed(c, err)
			c.Abort()
			return
		}

		virtualDatasource, err := pr.c.VirtualDatasource().Get(c, req)
		if err != nil {
			httputils.SetPrometheusFailed(c, err)
			c.Abort()
			return
		}
		if !virtualDatasource.AuthEnabled {
			c.Next()
			return
		}
		if virtualDatasource.AuthType != model.VirtualDatasourceAuthTypeBasic {
			abortVirtualDatasourceUnauthorized(c, errors.New("virtual datasource auth type is not supported"))
			return
		}

		username, password, ok := c.Request.BasicAuth()
		if !ok {
			abortVirtualDatasourceUnauthorized(c, errors.New("basic auth is required"))
			return
		}
		if username != virtualDatasource.AuthUser {
			abortVirtualDatasourceUnauthorized(c, errors.New("basic auth username or password is invalid"))
			return
		}
		if err := bcrypt.CompareHashAndPassword([]byte(virtualDatasource.AuthPass), []byte(password)); err != nil {
			abortVirtualDatasourceUnauthorized(c, errors.New("basic auth username or password is invalid"))
			return
		}

		c.Next()
	}
}

func abortVirtualDatasourceUnauthorized(c *gin.Context, err error) {
	c.Header("WWW-Authenticate", `Basic realm="promhub"`)
	c.AbortWithStatusJSON(http.StatusUnauthorized, &httputils.PrometheusErrorResponse{
		Status:    "error",
		ErrorType: "unauthorized",
		Error:     err.Error(),
	})
}
