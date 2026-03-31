package router

import (
	"github.com/Anonymouscn/cert-manager/src/api/module/health/controller"
	"github.com/gin-gonic/gin"
)

func CreateRouter() *gin.Engine {
	router := gin.New()
	gin.SetMode(gin.DebugMode)

	// 健康检查
	RegistryRouter(router, &RouteConfig{
		ApiName:       "健康检查",
		ActionName:    "健康检查",
		RequestMethod: "ANY",
		RequestPath:   "/health",
		ShouldMonitor: false,
	}, controller.Health)

	if gin.Mode() == gin.DebugMode {
		dev := router.Group("/dev")
		devRouter(dev)
	}

	cert := router.Group("/cert")
	certRouter(cert)

	return router
}
