package article

import (
	"McpServer/api/article/dto"
	"McpServer/api/article/vo"
	"McpServer/common/sendHttp"
	"McpServer/service"
	"McpServer/utils"
	"encoding/json"
	"strconv"

	"github.com/gin-gonic/gin"
)

// Article 文章控制器

type Article struct{}

// NewArticle 创建文章控制器实例
func NewArticle() *Article {
	return &Article{}
}

// SaveArticleApi 保存文章接口
func (a *Article) SaveArticleApi(ctx *gin.Context) {
	var createArticleDto dto.CreateArticleDto
	if err := ctx.ShouldBindJSON(&createArticleDto); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 创建文章服务
	articleService := service.NewArticleService()

	// 调用服务层保存文章
	id, err := articleService.SaveArticle(createArticleDto.Title, createArticleDto.Content)
	if err != nil {
		utils.Fail(ctx, "保存文章失败: "+err.Error())
		return
	}

	// 返回成功响应
	result := vo.CreateArticleVo{
		ID: id,
	}
	utils.Success(ctx, result)
}

// GenerateArticleApi 调用dify平台autoArticle自动生成文章
func (a *Article) GenerateArticleApi(ctx *gin.Context) {
	var generateArticleDto dto.GenerateArticleDto
	if err := ctx.ShouldBindJSON(&generateArticleDto); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 调用dify平台生成文章
	err := sendHttp.DifyWorkflowTHttpClient.AutoArticle(ctx, generateArticleDto.Title)
	if err != nil {
		utils.Fail(ctx, "生成文章失败: "+err.Error())
		return
	}

	// 由于autoArticle方法目前没有返回文章内容，这里只返回成功状态
	// 实际项目中可能需要根据dify的返回结果进一步处理
	utils.Success(ctx, gin.H{
		"message": "文章生成请求已发送",
		"title":   generateArticleDto.Title,
	})
}

// GetArticleListApi 获取文章列表
func (a *Article) GetArticleListApi(ctx *gin.Context) {
	var query dto.ArticleListQueryDto
	if err := ctx.ShouldBindQuery(&query); err != nil {
		message := utils.ShowErrorMessage(err)
		utils.Fail(ctx, message)
		return
	}

	// 设置默认分页参数
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 || query.PageSize > 100 {
		query.PageSize = 10
	}

	// 创建文章服务
	articleService := service.NewArticleService()

	// 获取文章列表
	articles, total, err := articleService.GetArticleList(query.Page, query.PageSize, query.Keyword)
	if err != nil {
		utils.Fail(ctx, "获取文章列表失败: "+err.Error())
		return
	}

	// 转换为VO
	var articleListItems []vo.ArticleListItem
	for _, article := range articles {
		articleListItems = append(articleListItems, vo.ArticleListItem{
			ID:         article.ID,
			Title:      article.Title,
			CreateTime: article.CreateTime,
		})
	}

	// 返回分页数据
	utils.Success(ctx, gin.H{
		"list":  articleListItems,
		"total": total,
		"page":  query.Page,
		"size":  query.PageSize,
	})
}

// GetArticleDetailApi 根据ID获取文章详情
func (a *Article) GetArticleDetailApi(ctx *gin.Context) {
	// 获取路径参数中的ID
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.Fail(ctx, "无效的文章ID")
		return
	}

	// 创建文章服务
	articleService := service.NewArticleService()

	// 获取文章详情
	article, err := articleService.GetArticleById(id)
	if err != nil {
		utils.Fail(ctx, "获取文章详情失败: "+err.Error())
		return
	}

	// 转换ImgUrls为JSON字符串
	imgUrlsJSON, _ := json.Marshal(article.ImgUrls)

	// 转换为VO
	articleDetailVo := vo.ArticleDetailVo{
		ID:         article.ID,
		Title:      article.Title,
		Content:    article.Content,
		ImgUrls:    string(imgUrlsJSON),
		CreateTime: article.CreateTime,
	}

	utils.Success(ctx, articleDetailVo)
}
