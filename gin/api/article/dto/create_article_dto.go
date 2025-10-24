package dto

// CreateArticleDto 创建文章请求参数
type CreateArticleDto struct {
	Title   string `json:"title" binding:"required,max=1000"`
	Content string `json:"content" binding:"required"`
}

// GenerateArticleDto 生成文章请求参数
type GenerateArticleDto struct {
	Title string `json:"title"`
}

// ArticleListQueryDto 文章列表查询参数
type ArticleListQueryDto struct {
	Page     int    `form:"page" json:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"page_size" json:"page_size" binding:"omitempty,min=1,max=100"`
	Keyword  string `form:"keyword" json:"keyword" binding:"omitempty,max=1000"`
}
