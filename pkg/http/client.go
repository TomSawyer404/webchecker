package http

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"webchecker/pkg/config"
)

// Result 存储请求结果信息
type Result struct {
	OriginalURL   string
	Protocol      string
	Status        int
	Title         string
	Banner        string
	ContentLength int
	Error         error
}

// CheckTarget 检查单个目标的存活状态
func CheckTarget(target, protocol, originalURL string, cfg config.Config) Result {
	url := fmt.Sprintf("%s://%s", protocol, target)
	result := Result{
		OriginalURL: originalURL,
		Protocol:    protocol,
	}

	client := &http.Client{
		Timeout: cfg.GetTimeout(),
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		result.Error = err
		return result
	}

	req.Header.Set("User-Agent", cfg.UserAgent)
	if cfg.Cookies != "" {
		req.Header.Set("Cookie", cfg.Cookies)
	}
	for key, value := range cfg.Headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		result.Error = err
		return result
	}
	defer resp.Body.Close()

	result.Status = resp.StatusCode

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = err
		return result
	}

	result.ContentLength = len(body)
	result.Banner = resp.Header.Get("Server")
	result.Title = extractTitle(string(body))

	return result
}

func extractTitle(html string) string {
	re := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
	matches := re.FindStringSubmatch(html)
	if len(matches) > 1 {
		return strings.TrimSpace(matches[1])
	}
	return ""
}
