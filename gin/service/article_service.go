package service

import (
	"McpServer/global"
	"McpServer/model/postgres"
	"time"
)

// ArticleService 文章服务

type ArticleService struct{}

// NewArticleService 创建文章服务实例
func NewArticleService() *ArticleService {
	return &ArticleService{}
}

// SaveArticle 保存文章
func (s *ArticleService) SaveArticle(title, content string) (int, error) {
	// 创建文章实体
	article := postgres.Article{
		Title:      title,
		Content:    content,
		ImgUrls:    make([]string, 0), // 默认空数组
		CreateTime: time.Now(),
	}

	// 保存到数据库
	result := global.PostDB.Create(&article)
	if result.Error != nil {
		return 0, result.Error
	}

	// 返回文章ID
	return article.ID, nil
}

// GetArticleList 获取文章列表
func (s *ArticleService) GetArticleList(page, pageSize int, keyword string) ([]postgres.Article, int64, error) {
	var articles []postgres.Article
	var total int64

	// 构建查询
	query := global.PostDB.Model(&postgres.Article{})

	// 如果有关键词，添加搜索条件
	if keyword != "" {
		query = query.Where("title LIKE ?", "%"+keyword+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Order("create_time DESC").Offset(offset).Limit(pageSize).Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// GetArticleById 根据ID获取文章详情
func (s *ArticleService) GetArticleById(id int) (*postgres.Article, error) {
	var article postgres.Article
	if err := global.PostDB.First(&article, id).Error; err != nil {
		return nil, err
	}
	return &article, nil
}
