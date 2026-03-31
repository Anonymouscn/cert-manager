package controller

import (
	restfulmodel "github.com/Anonymouscn/go-partner/restful/model"
	"github.com/gin-gonic/gin"
)

// GetCertList
// @Tags Cert 证书管理
// @Summary 获取证书列表
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/list [get]
func GetCertList(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// GetCertDetails
// @Tags Cert 证书管理
// @Summary 获取证书详细信息
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/details/:id [get]
func GetCertDetails(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// GetCertApplyTime
// @Tags Cert 证书管理
// @Summary 获取证书申请时间
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/time/apply/:id [get]
func GetCertApplyTime(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// GetCertExpireTime
// @Tags Cert 证书管理
// @Summary 获取证书过期时间
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/time/expire/:id [get]
func GetCertExpireTime(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// ApplyCert
// @Tags Cert 证书管理
// @Summary 申请证书
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/apply [post]
func ApplyCert(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// RenewCert
// @Tags Cert 证书管理
// @Summary 更新证书
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/renew [post]
func RenewCert(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// DownloadCert
// @Tags Cert 证书管理
// @Summary 下载证书
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/download/:id [get]
func DownloadCert(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}

// RevokeCert
// @Tags Cert 证书管理
// @Summary 吊销证书
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /cert/revoke/:id [post]
func RevokeCert(ctx *gin.Context) {
	ctx.JSON(200, restfulmodel.Success())
}
