package checker

import (
	"webchecker/pkg/concurrency"
	"webchecker/pkg/config"
	"webchecker/pkg/http"
	"webchecker/pkg/io"
	"webchecker/pkg/ui"
)

// ProcessTargets 并发处理所有目标
func ProcessTargets(targets []string, cfg config.Config) []http.Result {
	processor := concurrency.NewProcessor(cfg)
	progressBar := ui.NewProgressBar(len(targets))

	return processor.Process(targets, func(progress float32, current, total int) {
		progressBar.Update(progress, current, total)
	})
}

// ReadTargets 从文件读取目标列表
func ReadTargets(filename string) ([]string, error) {
	return io.ReadTargets(filename)
}

// ExportResultsToCSV 将结果导出到CSV文件
func ExportResultsToCSV(results []http.Result, filename string, showErrors bool) error {
	return io.NewCSVExporter().Export(results, filename, showErrors)
}
