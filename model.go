package main

// Content Typecho 文章/页面表
type Content struct {
	CID      uint   `gorm:"column:cid;primaryKey"`
	Title    string `gorm:"column:title"`
	Slug     string `gorm:"column:slug"`
	Created  int64  `gorm:"column:created"`
	Modified int64  `gorm:"column:modified"`
	Text     string `gorm:"column:text"`
	AuthorID uint   `gorm:"column:authorId"`
	Type     string `gorm:"column:type"`
	Status   string `gorm:"column:status"`
	Password string `gorm:"column:password"`
}

func (Content) TableName() string { return "typecho_contents" }

// Meta Typecho 分类/标签表
type Meta struct {
	MID  uint   `gorm:"column:mid;primaryKey"`
	Name string `gorm:"column:name"`
	Slug string `gorm:"column:slug"`
	Type string `gorm:"column:type"` // "category" or "tag"
}

func (Meta) TableName() string { return "typecho_metas" }

// Relationship Typecho 文章与分类/标签的关联表
type Relationship struct {
	CID uint `gorm:"column:cid;primaryKey"`
	MID uint `gorm:"column:mid;primaryKey"`
}

func (Relationship) TableName() string { return "typecho_relationships" }

// Post 迁移用的文章结构，包含关联的分类和标签
type Post struct {
	Content
	Categories []string
	Tags       []string
}
