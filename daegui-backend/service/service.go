// service/service.go
package service

import (
	"bytes"
	"context"
	"daegui-backend/models"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"text/template"
	"time"
)

const (
	StateFile    = "gui-state.json"
	TempDaeFile  = "/tmp/dae_gui_temp.dae"
	FinalDaeFile = "/etc/dae/config.dae" // 测试时可以改为 "./config.dae"
)

// LoadState 读取本地 JSON 状态
func LoadState() (models.DaeConfig, error) {
	var config models.DaeConfig
	data, err := os.ReadFile(StateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil // 文件不存在返回空配置
		}
		return config, err
	}
	err = json.Unmarshal(data, &config)
	return config, err
}

// SaveState 保存配置到本地 JSON
func SaveState(config models.DaeConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(StateFile, data, 0644)
}

// GenerateDaeConfig 渲染模板并生成临时 dae 文件
func GenerateDaeConfig(config models.DaeConfig) error {
	funcMap := template.FuncMap{
		"join": strings.Join,
		"trimPrefix": func(url string) string {
			url = strings.TrimPrefix(url, "http://")
			return strings.TrimPrefix(url, "https://")
		},
	}

	tmpl, err := template.New("config.tmpl").Funcs(funcMap).ParseFiles("templates/config.tmpl")
	if err != nil {
		return fmt.Errorf("解析模板失败: %v", err)
	}

	// 使用 0600 权限创建临时文件，满足 dae 的安全要求
	file, err := os.OpenFile(TempDaeFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %v", err)
	}
	defer file.Close()
	// 加上这行！强行把文件权限锁死在 0600，管它之前存不存在
	os.Chmod(TempDaeFile, 0600)

	if err := tmpl.Execute(file, config); err != nil {
		return fmt.Errorf("渲染配置失败: %v", err)
	}
	return nil
}

// ValidateAndApply 校验配置 -> 覆盖正式文件 -> 热重载
func ValidateAndApply() error {
	// 1. 校验
	cmdVal := exec.Command("dae", "validate", "-c", TempDaeFile)
	var out bytes.Buffer
	cmdVal.Stdout = &out
	cmdVal.Stderr = &out
	if err := cmdVal.Run(); err != nil {
		return fmt.Errorf("配置校验失败:\n%s", out.String())
	}

	// 2. 覆盖
	if err := copyFile(TempDaeFile, FinalDaeFile); err != nil {
		return fmt.Errorf("应用配置文件失败: %v", err)
	}

	// 3. 重载或启动 (带 10 秒超时保护)
	status := GetDaeStatus()

	// 创建一个 10 秒的上下文超时控制
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if status == "active" {
		// 使用 CommandContext 代替 Command
		cmdRel := exec.CommandContext(ctx, "dae", "reload")
		var outRel bytes.Buffer
		cmdRel.Stdout = &outRel
		cmdRel.Stderr = &outRel
		if err := cmdRel.Run(); err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				return fmt.Errorf("dae reload 超时卡死，请检查系统状态")
			}
			return fmt.Errorf("dae reload 失败:\n%s", outRel.String())
		}
	} else {
		cmdStart := exec.CommandContext(ctx, "systemctl", "restart", "dae")
		var outStart bytes.Buffer
		cmdStart.Stdout = &outStart
		cmdStart.Stderr = &outStart
		if err := cmdStart.Run(); err != nil {
			if ctx.Err() == context.DeadlineExceeded {
				return fmt.Errorf("启动 dae 服务超时")
			}
			return fmt.Errorf("启动 dae 服务失败:\n%s", outStart.String())
		}
	}

	return nil
}

// GetDaeStatus 获取服务状态
func GetDaeStatus() string {
	cmd := exec.Command("systemctl", "is-active", "dae")
	out, err := cmd.Output()
	if err != nil {
		return "inactive/error"
	}
	return strings.TrimSpace(string(out))
}

// GetDaeLogs 获取最近日志
func GetDaeLogs() (string, error) {
	cmd := exec.Command("journalctl", "-u", "dae", "-n", "100", "--no-pager")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("读取日志失败: %v", err)
	}
	return string(out), nil
}

func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	destination, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)

	if err != nil {
		return err
	}
	defer destination.Close()
	// 加上这行！正式配置文件也强行锁死 0600
	os.Chmod(dst, 0600)
	_, err = io.Copy(destination, source)
	return err
}
