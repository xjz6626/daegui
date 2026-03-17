// api/api.go
package api

import (
	"daegui-backend/models"
	"daegui-backend/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetConfigHandler 获取当前配置
func GetConfigHandler(c *gin.Context) {
	config, err := service.LoadState()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取配置失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, config)
}

// PostConfigHandler 接收新配置并应用
func PostConfigHandler(c *gin.Context) {
	var config models.DaeConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "JSON格式错误: " + err.Error()})
		return
	}

	// 1. 生成模板临时文件
	tempFile, err := service.GenerateDaeConfig(config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 2. 校验并应用 (这一步如果失败，不会保存JSON，防止前端一直读取到坏配置)
	if err := service.ValidateAndApply(tempFile); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 3. 成功后，持久化 JSON 状态
	if err := service.SaveState(config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "应用成功，但保存状态文件失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "配置已成功应用并热重载！"})
}

// GetStatusHandler 获取服务状态
func GetStatusHandler(c *gin.Context) {
	status := service.GetDaeStatus()
	c.JSON(http.StatusOK, gin.H{"status": status})
}

// GetLogsHandler 获取服务日志
func GetLogsHandler(c *gin.Context) {
	logs, err := service.GetDaeLogs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"logs": logs})
}
