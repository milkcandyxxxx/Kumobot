/**
 * @author milkcandy
 * @date 2026/7/6
 * @description cli工具用于初始化项目
 */

package main

import (
	"bytes"
	"embed"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"text/template"

	"github.com/charmbracelet/huh"
)

// 将templates/*文件下的模板文件打包进二进制文件
//
//go:embed templates/*
var templatesFS embed.FS

// Info 需要注入的模板数据
type Info struct {
	Name           string   // 名称
	Protocol       string   // 协议
	Plugins        []string // 启用插件列表
	ProtocolExpand string   // 使用的协议
}

var Infos Info

func main() {
	// 项目名称
	projectNameInfo := huh.
		NewInput().
		Value(&Infos.Name).Title("项目名称")
	// 项目协议选择
	// 项目协议选择
	protocolInfo := huh.
		NewSelect[string]().
		Title("协议选择").
		Description("协议扩展列表 · 当前可用 OneBot V11").
		Options(
			huh.NewOption("OneBot V11", "onebot11"),
			huh.NewOption("OneBot V12", "onebot12"),
			huh.NewOption("Milky", "milky"),
			huh.NewOption("Satori", "satori"),
			huh.NewOption("QQ Official Bot", "qqbot"),
			huh.NewOption("Telegram", "telegram"),
			huh.NewOption("Discord", "discord"),
			huh.NewOption("KOOK", "kook"),
		).
		Validate(func(protocol string) error {
			if protocol != "onebot11" {
				return fmt.Errorf("当前版本暂不可用")
			}
			return nil
		}).
		Value(&Infos.Protocol)
	// 插件选择
	// 插件选择
	pluginsInfo := huh.
		NewMultiSelect[string]().
		Title("内置插件选择").
		Description("插件扩展列表 · 当前内置 ping").
		Options(
			huh.NewOption("ping         基础连通性测试", "ping"),
			huh.NewOption("status       运行状态查询", "status"),
			huh.NewOption("echo         消息复读", "echo"),
			huh.NewOption("sign         每日签到", "sign"),
			huh.NewOption("weather      天气查询", "weather"),
			huh.NewOption("chat         AI 智能对话", "chat"),
			huh.NewOption("statistics   消息统计", "statistics"),
			huh.NewOption("game         猜数字游戏", "game"),
		).
		Value(&Infos.Plugins)
	// 注册表单
	GUI := huh.
		NewForm(huh.NewGroup(projectNameInfo),
			huh.NewGroup(protocolInfo),
			huh.NewGroup(pluginsInfo))
	err := GUI.Run()
	if err != nil {
		panic(err)
	}
	switch Infos.Protocol {
	case "onebot11":
		Infos.ProtocolExpand = "ON11"
		log.Println("选择协议OneBot V11")

	}

	// 创建文件夹
	os.Mkdir(Infos.Name, 0777)
	createFile("main", Infos.Name, "go")
	createFile("config", Infos.Name, "yaml")
	createFile("go", Infos.Name, "mod")
	firstPath := filepath.Join(Infos.Name, "plugins")
	os.MkdirAll(firstPath, 0777)

	for _, plugin := range Infos.Plugins {
		secondPath := filepath.Join(firstPath, plugin)

		if err := os.MkdirAll(secondPath, 0755); err != nil {
			panic(err)
		}

		createFile(plugin, secondPath, "go")
		log.Println("已创建插件：", plugin)
	}

	fmt.Println("创建完毕")
	fmt.Scan()

}
func createFile(fileName string, path string, t string) {
	// 从内存中读取模板文件
	tmpl, err := template.ParseFS(templatesFS, fmt.Sprintf("templates/%s.tmpl", fileName))
	if err != nil {
		panic(err)
	}
	// 存储注入信息的模板
	var buf bytes.Buffer
	// 注入信息
	if err := tmpl.Execute(&buf, Infos); err != nil {
		panic(err)
	}
	//fmt.Println(buf.String()) 调试

	outPath := filepath.Join(path, fmt.Sprintf("%s.%s", fileName, t))
	// 创建文件
	err = os.WriteFile(outPath, buf.Bytes(), 0777)
	if err != nil {
		panic(err)
	}
}
