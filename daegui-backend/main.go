// main.go
package main

import (
	"daegui-backend/api"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web/index.html web/vite.svg web/assets/*
var webEmbeddedFiles embed.FS

func mustSubFS(root fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(root, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func main() {
	// 设置为 release 模式可隐藏冗余日志
	// gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	// 解决前端 Vue 开发时的跨域问题 (CORS)
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 注册 API 路由
	apiGroup := r.Group("/api")
	{
		apiGroup.GET("/config", api.GetConfigHandler)
		apiGroup.POST("/config", api.PostConfigHandler)
		apiGroup.GET("/status", api.GetStatusHandler)
		apiGroup.GET("/logs", api.GetLogsHandler)
	}

	// 前端静态资源已内嵌到可执行文件中。
	webFS := mustSubFS(webEmbeddedFiles, "web")
	assetsFS := mustSubFS(webEmbeddedFiles, "web/assets")
	r.StaticFS("/assets", http.FS(assetsFS))
	r.GET("/vite.svg", func(c *gin.Context) {
		c.FileFromFS("vite.svg", http.FS(webFS))
	})
	r.GET("/", func(c *gin.Context) {
		c.FileFromFS("index.html", http.FS(webFS))
	})
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api") {
			c.JSON(http.StatusNotFound, gin.H{"error": "API 路径不存在"})
			return
		}
		c.FileFromFS("index.html", http.FS(webFS))
	})

	fmt.Println("======================================")
	fmt.Println("🚀 Dae GUI 后端服务已启动: 0.0.0.0:8888")
	fmt.Println("======================================")

	// 启动服务
	if err := r.Run(":8888"); err != nil {
		fmt.Printf("服务启动失败: %v\n", err)
	}
}
