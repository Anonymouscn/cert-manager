package router

import (
	"net/http"

	_ "github.com/Anonymouscn/cert-manager/docs" // 导入文档
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/gin-gonic/gin"
)

func devRouter(router *gin.RouterGroup) {
	router.GET("/docs/api", func(c *gin.Context) {
		c.Redirect(302, "/dev/docs/api/index.html")
	})

	RegistryRouter(router, &RouteConfig{
		ApiName:       "API 文档",
		ActionName:    "API 文档",
		RequestMethod: http.MethodGet,
		RequestPath:   "/docs/api/*any",
	}, ginSwagger.WrapHandler(swaggerFiles.Handler))
}
