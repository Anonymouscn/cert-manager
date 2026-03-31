package router

import (
	"net/http"

	"github.com/Anonymouscn/cert-manager/src/api/module/cert/controller"
	"github.com/gin-gonic/gin"
)

func certRouter(router *gin.RouterGroup) {
	RegistryRouter(router, &RouteConfig{
		ApiName:       "获取证书列表",
		ActionName:    "获取证书列表",
		RequestMethod: http.MethodGet,
		RequestPath:   "/list",
	}, controller.GetCertList)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "获取证书详细信息",
		ActionName:    "获取证书详细信息",
		RequestMethod: http.MethodGet,
		RequestPath:   "/details/:id",
	}, controller.GetCertDetails)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "获取证书申请时间",
		ActionName:    "获取证书申请时间",
		RequestMethod: http.MethodGet,
		RequestPath:   "/time/apply/:id",
	}, controller.GetCertApplyTime)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "获取证书过期时间",
		ActionName:    "获取证书过期时间",
		RequestMethod: http.MethodGet,
		RequestPath:   "/time/expire/:id",
	}, controller.GetCertExpireTime)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "申请证书",
		ActionName:    "申请证书",
		RequestMethod: http.MethodPost,
		RequestPath:   "/apply",
	}, controller.ApplyCert)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "更新证书",
		ActionName:    "更新证书",
		RequestMethod: http.MethodPost,
		RequestPath:   "/renew",
	}, controller.RenewCert)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "下载证书",
		ActionName:    "下载证书",
		RequestMethod: http.MethodGet,
		RequestPath:   "/download/:id",
	}, controller.DownloadCert)

	RegistryRouter(router, &RouteConfig{
		ApiName:       "吊销证书",
		ActionName:    "吊销证书",
		RequestMethod: http.MethodPost,
		RequestPath:   "/revoke/:id",
	}, controller.RevokeCert)
}
