package logging

import "github.com/gin-gonic/gin"

const RequestIDHeader = "X-Request-Id"

type requestIDGetter interface {
	Get(key any) (value any, exists bool)
}

func RequestIDFromGin(c *gin.Context) string {
	return RequestID(c)
}

func RequestID(v requestIDGetter) string {
	if v == nil {
		return ""
	}
	value, ok := v.Get("request_id")
	if !ok {
		return ""
	}
	requestID, _ := value.(string)
	return requestID
}
