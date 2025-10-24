package vo

import "time"

// CreateArticleVo 创建文章成功响应
type CreateArticleVo struct {
	ID int `json:"id"`
}

// ArticleListVo 文章列表响应
type ArticleListVo struct {
	List []ArticleListItem `json:"list"`
	Total int64 `json:"total"`
	Page int `json:"page"`
	PageSize int `json:"page_size"`
}

// ArticleListItem 文章列表项
type ArticleListItem struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	CreateTime time.Time `json:"create_time"`
}

// ArticleDetailVo 文章详情响应
type ArticleDetailVo struct {
	ID         int       `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	ImgUrls    string    `json:"img_urls"`
	CreateTime time.Time `json:"create_time"`
}

// GenerateArticleVo 生成文章响应
type GenerateArticleVo struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
}
