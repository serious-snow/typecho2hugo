package main

import "flag"

// Config 迁移工具配置
type Config struct {
	DSN                 string // 数据库连接串
	DBType              string // 数据库类型：mysql, sqlite, postgres
	OutputDir           string // Hugo 输出目录
	BaseURL             string // Typecho 站点基础 URL
	DownloadExternal    bool   // 是否下载外部资源
	DownloadAttachments bool   // 是否下载附件（非图片文件）
	TitleToSlug         bool   // 是否将标题转换为 slug（替换纯数字 slug）
}

// ParseConfig 从命令行参数解析配置
func ParseConfig() *Config {
	cfg := &Config{}
	flag.StringVar(&cfg.DSN, "dsn", "", "数据库连接串")
	flag.StringVar(&cfg.DBType, "db-type", "", "数据库类型: mysql, sqlite, postgres")
	flag.StringVar(&cfg.OutputDir, "output", "./output", "Hugo 内容输出目录")
	flag.StringVar(&cfg.BaseURL, "base-url", "", "Typecho 站点基础 URL，如 https://example.com")
	flag.BoolVar(&cfg.DownloadExternal, "download-external", false, "是否下载外部资源（默认只下载本站资源）")
	flag.BoolVar(&cfg.DownloadAttachments, "download-attachments", false, "是否下载附件（非图片文件）")
	flag.BoolVar(&cfg.TitleToSlug, "title-to-slug", false, "是否将标题转换为 slug（替换纯数字 slug）")
	flag.Parse()
	return cfg
}
