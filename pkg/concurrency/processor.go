package concurrency

import (
	"strings"
	"sync"
	"sync/atomic"
	"webchecker/pkg/config"
	"webchecker/pkg/http"
)

// Processor 并发处理器
type Processor struct {
	cfg config.Config
}

// NewProcessor 创建新的处理器
func NewProcessor(cfg config.Config) *Processor {
	return &Processor{cfg: cfg}
}

// Process 处理目标列表
func (p *Processor) Process(targets []string, progressCallback func(float32, int, int)) []http.Result {
	var results []http.Result
	resultChan := make(chan http.Result, len(targets)*2)
	var wg sync.WaitGroup

	totalTasks := p.calculateTotalTasks(targets)
	var completedTasks int32

	semaphore := make(chan struct{}, p.cfg.Concurrency)

	for _, target := range targets {
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			p.processProtocolURL(target, resultChan, &wg, semaphore, &completedTasks, totalTasks, progressCallback)
		} else {
			p.processDomain(target, resultChan, &wg, semaphore, &completedTasks, totalTasks, progressCallback)
		}
	}

	go func() {
		wg.Wait()
		close(resultChan)
		if progressCallback != nil {
			progressCallback(100, totalTasks, totalTasks)
		}
	}()

	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

func (p *Processor) calculateTotalTasks(targets []string) int {
	total := 0
	for _, target := range targets {
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			total++
		} else {
			total += 2
		}
	}
	return total
}

func (p *Processor) processProtocolURL(target string, resultChan chan http.Result, wg *sync.WaitGroup, semaphore chan struct{}, completedTasks *int32, totalTasks int, progressCallback func(float32, int, int)) {
	var protocol, cleanTarget string
	if strings.HasPrefix(target, "http://") {
		protocol = "http"
		cleanTarget = strings.TrimPrefix(target, "http://")
	} else {
		protocol = "https"
		cleanTarget = strings.TrimPrefix(target, "https://")
	}

	wg.Add(1)
	semaphore <- struct{}{}
	go func() {
		defer wg.Done()
		defer func() { <-semaphore }()
		result := http.CheckTarget(cleanTarget, protocol, target, p.cfg)
		resultChan <- result
		p.updateProgress(completedTasks, totalTasks, progressCallback)
	}()
}

func (p *Processor) processDomain(target string, resultChan chan http.Result, wg *sync.WaitGroup, semaphore chan struct{}, completedTasks *int32, totalTasks int, progressCallback func(float32, int, int)) {
	wg.Add(2)

	// HTTP
	semaphore <- struct{}{}
	go func() {
		defer wg.Done()
		defer func() { <-semaphore }()
		result := http.CheckTarget(target, "http", target, p.cfg)
		resultChan <- result
		p.updateProgress(completedTasks, totalTasks, progressCallback)
	}()

	// HTTPS
	semaphore <- struct{}{}
	go func() {
		defer wg.Done()
		defer func() { <-semaphore }()
		result := http.CheckTarget(target, "https", target, p.cfg)
		resultChan <- result
		p.updateProgress(completedTasks, totalTasks, progressCallback)
	}()
}

func (p *Processor) updateProgress(completedTasks *int32, totalTasks int, progressCallback func(float32, int, int)) {
	if progressCallback != nil {
		atomic.AddInt32(completedTasks, 1)
		current := atomic.LoadInt32(completedTasks)
		progress := float32(current) / float32(totalTasks) * 100
		progressCallback(progress, int(current), totalTasks)
	}
}
