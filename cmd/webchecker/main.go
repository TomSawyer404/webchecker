package main

import (
	"flag"
	"fmt"
	"os"

	"webchecker/pkg/checker"
	"webchecker/pkg/config"
)

func main() {
	// 解析命令行参数
	configFile := flag.String("config", "configs/config.toml", "配置文件路径")
	targetsFile := flag.String("targets", "", "包含目标的文件路径")
	showErrors := flag.Bool("show-errors", false, "显示错误信息")
	flag.Parse()

	// 验证目标文件参数
	if *targetsFile == "" {
		fmt.Println("请指定目标文件: -targets 文件名")
		flag.Usage()
		os.Exit(1)
	}

	// 加载配置
	cfg, err := config.Load(*configFile)
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		os.Exit(1)
	}

	// 读取目标列表
	targets, err := checker.ReadTargets(*targetsFile)
	if err != nil {
		fmt.Printf("读取目标文件失败: %v\n", err)
		os.Exit(1)
	}

	// 处理所有目标
	results := checker.ProcessTargets(targets, cfg)

	// 输出结果
	checker.PrintResults(results, *showErrors)
}

