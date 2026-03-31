package controller

import (
	"net/http"

	restfulmodel "github.com/Anonymouscn/go-partner/restful/model"
	"github.com/gin-gonic/gin"
)

// Health
// @Tags 容器集群监控回调接口
// @Summary 健康检查接口
// @Accept application/json
// @Produce application/json
// @Success 200 {object} map[string]any
// @Failure 500 {object} map[string]any
// @Router /health [get]
func Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, restfulmodel.Success())
}
