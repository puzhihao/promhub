package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/puzhihao/promhub/api/middleware"
	"github.com/puzhihao/promhub/cmd/app/server"
	_ "github.com/puzhihao/promhub/docs"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type RegisterFunc func(o *server.Options)

func InstallRouters(o *server.Options) {
	o.HttpEngine.Use(
		middleware.CORS(),
		RequestIDMiddleware(),
		AccessLogMiddleware(),
		RecoveryLogMiddleware(),
	)

	fs := []RegisterFunc{
		NewRouter,
	}

	install(o, fs...)

	o.HttpEngine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	o.HttpEngine.GET("/healthz", func(c *gin.Context) { c.String(http.StatusOK, "ok") })
}

func install(o *server.Options, fs ...RegisterFunc) {
	for _, f := range fs {
		f(o)
	}
}
