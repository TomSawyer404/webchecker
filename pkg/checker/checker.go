package checker

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"webchecker/pkg/config"
)

// Result 存储请求结果信息
type Result struct {
	OriginalURL   string
	Protocol      string
	Status        int // 新增：HTTP状态码
	Title         string
	Banner        string
	ContentLength int
	Error         error
}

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

// ProcessTargets 并发处理所有目标
func ProcessTargets(targets []string, cfg config.Config) []Result {
	var results []Result
	resultChan := make(chan Result, len(targets)*2)
	var wg sync.WaitGroup

	// 计算总任务数
	totalTasks := 0
	for _, target := range targets {
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			totalTasks++
		} else {
			totalTasks += 2
		}
	}

	// 进度计数器
	var completedTasks int32

	// 控制并发数量的信号量
	semaphore := make(chan struct{}, cfg.Concurrency)

	// 显示初始进度
	fmt.Printf("开始测试 %d 个目标...\n", totalTasks)

	for _, target := range targets {
		// 判断输入类型：如果包含协议头，则只测试该协议；否则测试HTTP和HTTPS
		if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
			// 带协议的URL，提取协议和域名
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
			go func(t, proto, orig string) {
				defer wg.Done()
				defer func() { <-semaphore }()
				result := checkTarget(t, proto, orig, cfg)
				resultChan <- result

				// 更新进度
				atomic.AddInt32(&completedTasks, 1)
				progress := float32(atomic.LoadInt32(&completedTasks)) / float32(totalTasks) * 100
				fmt.Printf("\r进度: %.1f%% (%d/%d)", progress, atomic.LoadInt32(&completedTasks), totalTasks)
			}(cleanTarget, protocol, target)
		} else {
			// 只有域名，测试HTTP和HTTPS两种协议
			wg.Add(2)

			// 测试HTTP协议
			semaphore <- struct{}{}
			go func(t, orig string) {
				defer wg.Done()
				defer func() { <-semaphore }()
				result := checkTarget(t, "http", orig, cfg)
				resultChan <- result

				// 更新进度
				atomic.AddInt32(&completedTasks, 1)
				progress := float32(atomic.LoadInt32(&completedTasks)) / float32(totalTasks) * 100
				fmt.Printf("\r进度: %.1f%% (%d/%d)", progress, atomic.LoadInt32(&completedTasks), totalTasks)
			}(target, target)

			// 测试HTTPS协议
			semaphore <- struct{}{}
			go func(t, orig string) {
				defer wg.Done()
				defer func() { <-semaphore }()
				result := checkTarget(t, "https", orig, cfg)
				resultChan <- result

				// 更新进度
				atomic.AddInt32(&completedTasks, 1)
				progress := float32(atomic.LoadInt32(&completedTasks)) / float32(totalTasks) * 100
				fmt.Printf("\r进度: %.1f%% (%d/%d)", progress, atomic.LoadInt32(&completedTasks), totalTasks)
			}(target, target)
		}
	}

	// 等待所有goroutine完成并关闭channel
	go func() {
		wg.Wait()
		close(resultChan)
		fmt.Println("\n测试完成!")
	}()

	// 收集结果
	for result := range resultChan {
		results = append(results, result)
	}

	return results
}

// checkTarget 检查单个目标的存活状态
func checkTarget(target, protocol, originalURL string, cfg config.Config) Result {
	url := fmt.Sprintf("%s://%s", protocol, target)
	result := Result{
		OriginalURL: originalURL, // 使用原始URL
		Protocol:    protocol,
	}

	// 创建HTTP客户端
	client := &http.Client{
		Timeout: cfg.GetTimeout(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse // 不跟随重定向
		},
	}

	// 创建请求
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		result.Error = err
		return result
	}

	// 设置请求头
	req.Header.Set("User-Agent", cfg.UserAgent)
	if cfg.Cookies != "" {
		req.Header.Set("Cookie", cfg.Cookies)
	}
	for key, value := range cfg.Headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	resp, err := client.Do(req)
	if err != nil {
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	// 获取HTTP状态码
	result.Status = resp.StatusCode

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = err
		return result
	}

	// 提取响应信息
	result.ContentLength = len(body)
	result.Banner = resp.Header.Get("Server")
	result.Title = extractTitle(string(body))

	return result
}

// extractTitle 从HTML内容中提取标题
func extractTitle(html string) string {
	// 简单的正则表达式提取标题
	re := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}

// ExportResultsToCSV 将结果导出到CSV文件
func ExportResultsToCSV(results []Result, filename string, showErrors bool) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// 添加UTF-8 BOM头以避免乱码
	file.WriteString("\xEF\xBB\xBF")

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// 写入表头（在协议字段后添加status字段）
	err = writer.Write([]string{"原始URL", "协议", "状态码", "网页Title", "banner", "ContentLength", "错误信息"})
	if err != nil {
		return err
	}

	// 写入数据
	for _, result := range results {
		if result.Error == nil {
			err = writer.Write([]string{
				result.OriginalURL,
				result.Protocol,
				fmt.Sprintf("%d", result.Status), // 新增状态码数据
				result.Title,
				result.Banner,
				fmt.Sprintf("%d", result.ContentLength),
				"",
			})
		} else if showErrors {
			err = writer.Write([]string{
				result.OriginalURL,
				result.Protocol,
				"", // 状态码为空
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
