package io

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"webchecker/pkg/http"
)

// ReadTargets 从文件读取目标列表
func ReadTargets(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var targets []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		target := strings.TrimSpace(scanner.Text())
		if target != "" {
			targets = append(targets, target)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return targets, nil
}

// CSVExporter CSV导出器
type CSVExporter struct{}

// NewCSVExporter 创建新的CSV导出器
func NewCSVExporter() *CSVExporter {
	return &CSVExporter{}
}

// Export 导出结果到CSV文件
func (e *CSVExporter) Export(results []http.Result, filename string, showErrors bool) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	file.WriteString("\xEF\xBB\xBF")

	writer := csv.NewWriter(file)
	defer writer.Flush()

	err = writer.Write([]string{"原始URL", "协议", "状态码", "网页Title", "banner", "ContentLength", "重定向目标", "错误信息"})
	if err != nil {
		return err
	}

	for _, result := range results {
		if result.Error == nil {
			err = writer.Write([]string{
				result.OriginalURL,
				result.Protocol,
				fmt.Sprintf("%d", result.Status),
				result.Title,
				result.Banner,
				fmt.Sprintf("%d", result.ContentLength),
				result.RedirectedTo, // 新增：重定向目标
				"",
			})
		} else if showErrors {
			err = writer.Write([]string{
				result.OriginalURL,
				result.Protocol,
				"",
				"",
				"",
				"",
				"",
				result.Error.Error(),
			})
		} else {
			continue
		}

		if err != nil {
			return err
		}
	}

	return nil
}
