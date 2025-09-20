# WebChecker

WebChecker 是一个用 Go 语言开发的网站存活检测工具，能够批量检测网站存活状态并提取网站信息。

## 功能特性

- ✅ 批量网站存活状态检测
- ✅ 支持 HTTP 和 HTTPS 协议检测
- ✅ 并发请求处理（可配置并发数）
- ✅ 网站信息提取（标题、服务器信息、内容长度）
- ✅ HTTP 状态码检测
- ✅ CSV 结果导出
- ✅ TOML 配置文件支持
- ✅ 自定义请求头和用户代理

## 安装

### 从源码编译

```bash
git clone <repository-url>
cd webchecker
make build
```

或者直接使用 Go 命令：

```bash
go build -o webchecker cmd/webchecker/main.go
```

### 使用 Makefile

项目提供了完整的 Makefile 支持：

```bash
make all      # 编译项目
make clean    # 清理编译文件
make run      # 运行程序（需要配置目标文件）
make install  # 安装到系统路径
```

## 使用方法

### 基本用法

```bash
webchecker -t targets.txt -o results.csv
```

### 命令行参数

| 参数 | 缩写 | 默认值 | 描述 |
|------|------|--------|------|
| `--config` | `-c` | `configs/config.toml` | 配置文件路径 |
| `--targets` | `-t` | 无 | 包含目标URL的文件路径 |
| `--output` | `-o` | `result.csv` | 输出CSV文件路径 |
| `--show-errors` | `-e` | `false` | 显示错误信息 |

### 配置文件示例

创建 `configs/config.toml`：

```toml
timeout = 10
concurrency = 50
user_agent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36"
cookies = ""

[headers]
Accept = "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"
Accept-Language = "en-US,en;q=0.5"
```

### 目标文件格式

创建 `targets.txt`，每行一个目标域名或IP：`example.com` `google.com` `github.com` `192.168.1.1`


## 输出格式

程序会生成CSV文件，包含以下字段：

- 原始URL
- 协议 (http/https)
- 状态码 (HTTP响应状态码)
- 网页Title (网页标题)
- banner (服务器信息)
- ContentLength (内容长度)
- 错误信息 (如果有错误)

## 依赖

- Go 1.25+
- github.com/spf13/cobra - 命令行框架
- github.com/BurntSushi/toml - TOML配置解析

## 许可证

本项目使用 MIT 许可证 - 详见 [LICENSE](LICENSE) 文件。

## 贡献

欢迎提交 Issue 和 Pull Request！

## 作者

由 MrBanana 开发。
