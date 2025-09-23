package ui

import "fmt"

// ProgressBar 进度条
type ProgressBar struct {
	total int
}

// NewProgressBar 创建新的进度条
func NewProgressBar(total int) *ProgressBar {
	fmt.Printf("开始测试 %d 个目标...\n", total)
	return &ProgressBar{total: total}
}

// Update 更新进度显示
func (p *ProgressBar) Update(progress float32, current, total int) {
	fmt.Printf("\r进度: %.1f%% (%d/%d)", progress, current, total)
}

// Complete 完成进度显示
func (p *ProgressBar) Complete() {
	fmt.Println("\n测试完成!")
}
