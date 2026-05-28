# typecho2hugo

将 Typecho 博客文章迁移到 Hugo 站点。

## 功能

- 迁移已发布和草稿文章
- 保留分类和标签
- 下载图片并替换为相对路径（Page Bundle 格式）
- 可选下载附件（.zip、.pdf 等）
- 支持 MySQL、SQLite、PostgreSQL
- 自动解码 URL 编码的 slug
- 可选将标题转换为 slug（替换纯数字 slug）
- 移除 Typecho 特有的 `<!--markdown-->` 标记

## 安装

```bash
go build -o typecho2hugo .
```

## 使用

### 基本用法

```bash
./typecho2hugo --db-type <数据库类型> --dsn <连接串> [选项]
```

### 必填参数

| 参数 | 说明 |
|------|------|
| `--dsn` | 数据库连接串 |
| `--db-type` | 数据库类型：`mysql`、`sqlite`、`postgres` |

### 可选参数

| 参数 | 默认值 | 说明 |
|------|--------|------|
| `--output` | `./output` | Hugo 内容输出目录 |
| `--base-url` | | Typecho 站点基础 URL（如 `https://example.com`），不指定则不下载图片 |
| `--download-external` | `false` | 是否下载外部资源（非本站的图片/附件） |
| `--download-attachments` | `false` | 是否下载附件（非图片文件，如 .zip、.pdf） |
| `--title-to-slug` | `false` | 将标题转换为 slug（替换纯数字 slug） |

## 数据库连接示例

### MySQL

```bash
./typecho2hugo \
  --db-type mysql \
  --dsn "user:pass@tcp(localhost:3306)/typecho?charset=utf8mb4" \
  --base-url "https://example.com"
```

### SQLite

```bash
./typecho2hugo \
  --db-type sqlite \
  --dsn "typecho.db" \
  --base-url "https://example.com"
```

### PostgreSQL

```bash
./typecho2hugo \
  --db-type postgres \
  --dsn "host=localhost port=5432 user=postgres password=pass dbname=typecho sslmode=disable" \
  --base-url "https://example.com"
```

## 输出结构

采用 Hugo Page Bundle 格式：

```
output/
  posts/
    my-post-slug/
      ├── index.md          # 文章内容 + front matter
      ├── image1.png        # 下载的图片
      └── document.pdf      # 下载的附件（需开启 --download-attachments）
```

### Front matter 示例

```toml
+++
title = "文章标题"
date = 2024-01-15T10:30:00+08:00
draft = false
slug = "my-post-slug"
categories = ["技术"]
tags = ["Go", "Hugo"]
+++
```

## 下载策略

### 下载什么

| 参数 | 说明 |
|------|------|
| 默认 | 只下载图片（`![](url)`、`<img src="url">`） |
| `--download-attachments` | 图片 + 附件（普通链接 `[text](url)`） |

### 从哪下载

| 参数 | 说明 |
|------|------|
| 默认 | 只下载本站资源（匹配 `--base-url`） |
| `--download-external` | 本站 + 外部站点都下载 |

### 组合示例

```bash
# 只下载本站图片
./typecho2hugo --db-type sqlite --dsn "typecho.db" --base-url "https://example.com"

# 下载本站图片 + 附件
./typecho2hugo --db-type sqlite --dsn "typecho.db" --base-url "https://example.com" --download-attachments

# 下载所有资源（包括外部站点）
./typecho2hugo --db-type sqlite --dsn "typecho.db" --base-url "https://example.com" --download-attachments --download-external
```

## 文件命名规则

- 优先使用图片 alt 文本作为文件名：`![migu.png](url)` → `migu.png`
- 其次从 URL 提取：`/uploads/image-1024x593.png` → `image-1024x593.png`
- 重名文件自动加序号：`image.png`、`image-2.png`

## Slug 处理

- 自动解码 URL 编码的 slug（Typecho 存储格式）
- 开启 `--title-to-slug` 后，纯数字 slug 会用标题重新生成：
  - `218` → `dnsdist-dns负载均衡器`
  - 非数字 slug 保持不变

## 迁移到 Hugo

1. 运行迁移工具生成 `output/posts/` 目录
2. 将内容复制到 Hugo 项目的 `content/` 目录：

```bash
cp -r output/posts/* your-hugo-project/content/posts/
```

3. 运行 Hugo 预览：

```bash
cd your-hugo-project
hugo server
```
