package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
)

// Migrator 核心迁移器
type Migrator struct {
	db         *gorm.DB
	cfg        *Config
	downloader *Downloader
}

// NewMigrator 创建迁移器
func NewMigrator(db *gorm.DB, cfg *Config) *Migrator {
	return &Migrator{
		db:         db,
		cfg:        cfg,
		downloader: NewDownloader(cfg.BaseURL, cfg.DownloadExternal, cfg.DownloadAttachments),
	}
}

// Run 执行迁移
func (m *Migrator) Run() error {
	// 查询所有文章（已发布 + 草稿）
	var contents []Content
	if err := m.db.Where("type = ? AND status IN ?", "post", []string{"publish", "draft"}).
		Order("created ASC").
		Find(&contents).Error; err != nil {
		return fmt.Errorf("查询文章失败: %w", err)
	}

	fmt.Printf("找到 %d 篇文章\n", len(contents))

	// 批量查询所有关联关系
	var relations []Relationship
	if err := m.db.Find(&relations).Error; err != nil {
		return fmt.Errorf("查询关联关系失败: %w", err)
	}

	// 批量查询所有分类和标签
	var metas []Meta
	if err := m.db.Find(&metas).Error; err != nil {
		return fmt.Errorf("查询分类标签失败: %w", err)
	}

	// 构建 mid -> Meta 映射
	metaMap := make(map[uint]Meta, len(metas))
	for _, meta := range metas {
		metaMap[meta.MID] = meta
	}

	// 构建 cid -> []mid 映射
	cidMids := make(map[uint][]uint)
	for _, rel := range relations {
		cidMids[rel.CID] = append(cidMids[rel.CID], rel.MID)
	}

	// 创建输出目录
	postsDir := filepath.Join(m.cfg.OutputDir, "posts")
	if err := os.MkdirAll(postsDir, 0755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}

	// 逐篇处理
	for i, content := range contents {
		post := Post{Content: content}

		// 关联分类和标签
		for _, mid := range cidMids[content.CID] {
			meta, ok := metaMap[mid]
			if !ok {
				continue
			}
			switch meta.Type {
			case "category":
				post.Categories = append(post.Categories, meta.Name)
			case "tag":
				post.Tags = append(post.Tags, meta.Name)
			}
		}

		fmt.Printf("[%d/%d] 迁移: %s\n", i+1, len(contents), post.Title)

		if err := m.exportPost(post); err != nil {
			fmt.Printf("  错误: %v\n", err)
		}
	}

	return nil
}

// exportPost 导出单篇文章为 Hugo Page Bundle
func (m *Migrator) exportPost(post Post) error {
	// 确定目录名，解码 URL 编码的 slug
	slug := post.Slug
	if slug == "" {
		slug = fmt.Sprintf("post-%d", post.CID)
	}
	// 解码 URL 编码的 slug（Typecho 存储的是编码后的）
	if decoded, err := url.PathUnescape(slug); err == nil {
		slug = decoded
	}

	// 如果启用了 title-to-slug 且当前 slug 是纯数字，用标题生成
	if m.cfg.TitleToSlug && isNumeric(slug) {
		slug = titleToSlug(post.Title)
		if slug == "" {
			slug = fmt.Sprintf("post-%d", post.CID)
		}
	}

	postDir := filepath.Join(m.cfg.OutputDir, "posts", slug)
	if err := os.MkdirAll(postDir, 0755); err != nil {
		return fmt.Errorf("创建文章目录失败: %w", err)
	}

	// 处理正文内容（下载图片、替换 URL）
	content, _ := m.downloader.ProcessContent(post.Text, postDir)

	// 移除 Typecho 的 markdown 标记
	content = strings.ReplaceAll(content, "<!--markdown-->", "")

	// 生成 front matter
	frontMatter := m.buildFrontMatter(post)

	// 写入 index.md
	mdContent := frontMatter + "\n" + content
	mdPath := filepath.Join(postDir, "index.md")
	if err := os.WriteFile(mdPath, []byte(mdContent), 0644); err != nil {
		return fmt.Errorf("写入 index.md 失败: %w", err)
	}

	return nil
}

// buildFrontMatter 生成 TOML 格式的 front matter
func (m *Migrator) buildFrontMatter(post Post) string {
	// 转换时间戳
	date := time.Unix(post.Created, 0).Format(time.RFC3339)
	isDraft := post.Status == "draft"

	fm := "+++\n"
	fm += fmt.Sprintf("title = %q\n", post.Title)
	fm += fmt.Sprintf("date = %s\n", date)
	fm += fmt.Sprintf("draft = %v\n", isDraft)

	if post.Slug != "" {
		// 解码 URL 编码的 slug
		slug := post.Slug
		if decoded, err := url.PathUnescape(slug); err == nil {
			slug = decoded
		}
		// 如果启用了 title-to-slug 且当前 slug 是纯数字，用标题生成
		if m.cfg.TitleToSlug && isNumeric(slug) {
			slug = titleToSlug(post.Title)
		}
		if slug != "" {
			fm += fmt.Sprintf("slug = %q\n", slug)
		}
	}

	// 分类（Hugo 通常只支持单分类，取第一个）
	if len(post.Categories) > 0 {
		fm += fmt.Sprintf("categories = [%q]\n", post.Categories[0])
	}

	// 标签
	if len(post.Tags) > 0 {
		fm += "tags = ["
		for i, tag := range post.Tags {
			if i > 0 {
				fm += ", "
			}
			fm += fmt.Sprintf("%q", tag)
		}
		fm += "]\n"
	}

	fm += "+++\n"
	return fm
}

// isNumeric 检查字符串是否为纯数字
func isNumeric(s string) bool {
	for _, c := range s {
		if !unicode.IsDigit(c) {
			return false
		}
	}
	return len(s) > 0
}

// titleToSlug 将标题转换为 URL 友好的 slug
func titleToSlug(title string) string {
	slug := strings.ToLower(title)
	// 将空格和常见分隔符替换为连字符
	slug = regexp.MustCompile(`[\s_]+`).ReplaceAllString(slug, "-")
	// 保留中文、字母、数字和连字符，移除其他字符
	slug = regexp.MustCompile(`[^a-z0-9一-鿿-]+`).ReplaceAllString(slug, "")
	// 移除首尾连字符
	slug = strings.Trim(slug, "-")
	// 合并连续连字符
	slug = regexp.MustCompile(`-{2,}`).ReplaceAllString(slug, "-")
	return slug
}
