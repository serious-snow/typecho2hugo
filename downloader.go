package main

import (
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// markdownInlineImageRegex 匹配内联式 Markdown 图片 ![alt](url)
var markdownInlineImageRegex = regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)

// markdownRefImageRegex 匹配引用式 Markdown 图片 ![alt][ref] 或 ![alt][]
var markdownRefImageRegex = regexp.MustCompile(`!\[([^\]]*)\]\[([^\]]*)\]`)

// markdownRefDefRegex 匹配引用定义 [ref]: url（允许前导空格）
var markdownRefDefRegex = regexp.MustCompile(`(?m)^\s*\[([^\]]+)\]:\s+(\S+)`)

// htmlImageRegex 匹配 HTML img 标签
var htmlImageRegex = regexp.MustCompile(`<img\s+[^>]*src=["']([^"']+)["'][^>]*>`)

// markdownLinkRegex 匹配普通 Markdown 链接 [text](url)（排除图片）
var markdownLinkRegex = regexp.MustCompile(`(?<!!)\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)

// Downloader 资源下载器
type Downloader struct {
	baseURL             string
	downloadExternal    bool
	downloadAttachments bool
	client              *http.Client
}

// NewDownloader 创建下载器
func NewDownloader(baseURL string, downloadExternal bool, downloadAttachments bool) *Downloader {
	return &Downloader{
		baseURL:             strings.TrimRight(baseURL, "/"),
		downloadExternal:    downloadExternal,
		downloadAttachments: downloadAttachments,
		client: &http.Client{
			Timeout: 30e9, // 30 秒超时
		},
	}
}

// ProcessContent 处理文章内容，下载图片并替换 URL
func (d *Downloader) ProcessContent(text string, outputDir string) (string, []string) {
	var downloaded []string
	// 跟踪已使用的文件名，处理冲突
	usedNames := make(map[string]int)

	// 第一步：处理引用式图片
	// 收集所有引用定义，下载图片，构建 ref -> newPath 映射
	refMap := make(map[string]string)
	// 先扫描引用式图片，收集 ref -> alt 映射
	refAltMap := make(map[string]string)
	markdownRefImageRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := markdownRefImageRegex.FindStringSubmatch(match)
		if len(parts) >= 3 {
			ref := parts[2]
			if ref == "" {
				ref = parts[1]
			}
			refAltMap[ref] = parts[1]
		}
		return match
	})

	text = markdownRefDefRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := markdownRefDefRegex.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		ref := parts[1]
		url := parts[2]

		alt := refAltMap[ref]
		newPath, err := d.downloadImage(url, outputDir, alt, usedNames)
		if err != nil {
			fmt.Printf("  警告: 下载图片失败 %s: %v\n", url, err)
			refMap[ref] = url
			return match
		}
		downloaded = append(downloaded, newPath)
		refMap[ref] = newPath
		return ""
	})

	// 将引用式图片转为内联式
	text = markdownRefImageRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := markdownRefImageRegex.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		alt := parts[1]
		ref := parts[2]
		if ref == "" {
			ref = alt
		}
		newPath, ok := refMap[ref]
		if !ok {
			return match
		}
		return fmt.Sprintf("![%s](%s)", alt, newPath)
	})

	// 第二步：处理内联式图片
	text = markdownInlineImageRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := markdownInlineImageRegex.FindStringSubmatch(match)
		if len(parts) < 3 {
			return match
		}
		alt := parts[1]
		url := parts[2]

		newPath, err := d.downloadImage(url, outputDir, alt, usedNames)
		if err != nil {
			fmt.Printf("  警告: 下载图片失败 %s: %v\n", url, err)
			return match
		}
		downloaded = append(downloaded, newPath)
		return fmt.Sprintf("![%s](%s)", alt, newPath)
	})

	// 第三步：处理 HTML img 标签
	text = htmlImageRegex.ReplaceAllStringFunc(text, func(match string) string {
		parts := htmlImageRegex.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}
		url := parts[1]

		newPath, err := d.downloadImage(url, outputDir, "", usedNames)
		if err != nil {
			fmt.Printf("  警告: 下载图片失败 %s: %v\n", url, err)
			return match
		}
		downloaded = append(downloaded, newPath)
		return strings.Replace(match, url, newPath, 1)
	})

	// 第四步：处理普通链接（附件下载）
	if d.downloadAttachments {
		text = markdownLinkRegex.ReplaceAllStringFunc(text, func(match string) string {
			parts := markdownLinkRegex.FindStringSubmatch(match)
			if len(parts) < 3 {
				return match
			}
			linkText := parts[1]
			url := parts[2]

			// 跳过锚点链接和邮件链接
			if strings.HasPrefix(url, "#") || strings.HasPrefix(url, "mailto:") {
				return match
			}

			newPath, err := d.downloadImage(url, outputDir, linkText, usedNames)
			if err != nil {
				fmt.Printf("  警告: 下载附件失败 %s: %v\n", url, err)
				return match
			}
			downloaded = append(downloaded, newPath)
			return fmt.Sprintf("[%s](%s)", linkText, newPath)
		})
	}

	// 清理多余的空行（移除引用定义后可能留下空行）
	text = regexp.MustCompile(`\n{3,}`).ReplaceAllString(text, "\n\n")

	return text, downloaded
}

// downloadImage 下载单张图片，返回相对路径
// alt: 图片的 alt 文本，如果看起来像文件名则用它作为文件名
// usedNames: 跟踪已使用的文件名，用于处理冲突
func (d *Downloader) downloadImage(url string, outputDir string, alt string, usedNames map[string]int) (string, error) {
	// 未指定 base-url 时不下载图片
	if d.baseURL == "" {
		return url, nil
	}

	// 判断是否为外部图片
	isExternal := !strings.HasPrefix(url, d.baseURL)
	if isExternal && !d.downloadExternal {
		return url, nil // 保留原 URL
	}

	// 处理相对路径（以 / 开头的 URL）
	if strings.HasPrefix(url, "/") {
		url = d.baseURL + url
	}

	// 确定文件名：优先用 alt（如果像文件名），否则从 URL 提取
	filename := d.extractFilename(url, alt, usedNames)

	// 下载图片
	resp, err := d.client.Get(url)
	if err != nil {
		return url, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return url, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	// 保存到本地
	destPath := filepath.Join(outputDir, filename)
	f, err := os.Create(destPath)
	if err != nil {
		return url, fmt.Errorf("创建文件失败: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp.Body); err != nil {
		return url, fmt.Errorf("写入文件失败: %w", err)
	}

	return "./" + filename, nil
}

// extractFilename 提取文件名，优先用 alt，否则从 URL 提取
func (d *Downloader) extractFilename(url string, alt string, usedNames map[string]int) string {
	var name string

	// 如果 alt 看起来像文件名（有扩展名），用它
	if alt != "" && filepath.Ext(alt) != "" {
		name = alt
	} else {
		// 从 URL 提取文件名
		name = filepath.Base(url)
		// 移除查询参数
		if idx := strings.Index(name, "?"); idx >= 0 {
			name = name[:idx]
		}
		// 如果提取不出来或为空，用 MD5
		if name == "" || name == "." || name == "/" {
			ext := filepath.Ext(url)
			if idx := strings.Index(ext, "?"); idx >= 0 {
				ext = ext[:idx]
			}
			if ext == "" {
				ext = ".jpg"
			}
			name = fmt.Sprintf("%x%s", md5.Sum([]byte(url)), ext)
		}
	}

	// 处理文件名冲突：同名文件加序号
	lowerName := strings.ToLower(name)
	usedNames[lowerName]++
	if usedNames[lowerName] > 1 {
		ext := filepath.Ext(name)
		base := strings.TrimSuffix(name, ext)
		name = fmt.Sprintf("%s-%d%s", base, usedNames[lowerName], ext)
	}

	return name
}
