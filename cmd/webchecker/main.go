package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"webchecker/pkg/checker"
	"webchecker/pkg/config"
)

var (
	configFile  string
	targetsFile string
	outputFile  string
	showErrors  bool
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "webchecker",
		Short: "WebChecker是一个网站存活检测工具",
		Long:  "WebChecker是一个用于检测网站存活状态并提取网站信息的工具",
		Run: func(cmd *cobra.Command, args []string) {
			// 验证目标文件参数
			if targetsFile == "" {
				fmt.Println("请指定目标文件: -t 文件名")
				os.Exit(1)
			}

			// 如果未指定输出文件，则默认使用result.csv
			if outputFile == "" {
				outputFile = "result.csv"
			}

			// 加载配置
			cfg, err := config.Load(configFile)
			if err != nil {
				fmt.Printf("加载配置文件失败: %v\n", err)
				os.Exit(1)
			}

			// 读取目标列表
			targets, err := checker.ReadTargets(targetsFile)
			if err != nil {
				fmt.Printf("读取目标文件失败: %v\n", err)
				os.Exit(1)
			}

			// 处理所有目标
			results := checker.ProcessTargets(targets, cfg)

			// 导出结果到CSV文件
			err = checker.ExportResultsToCSV(results, outputFile, showErrors)
			if err != nil {
				fmt.Printf("导出结果到CSV文件失败: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("结果已导出到 %s\n", outputFile)
		},
	}

	rootCmd.Flags().StringVarP(&configFile, "config", "c", "configs/config.toml", "配置文件路径")
	rootCmd.Flags().StringVarP(&targetsFile, "targets", "t", "", "包含目标的文件路径")
	rootCmd.Flags().StringVarP(&outputFile, "output", "o", "", "输出CSV文件路径(默认: result.csv)")
	rootCmd.Flags().BoolVarP(&showErrors, "show-errors", "e", false, "显示错误信息")

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
