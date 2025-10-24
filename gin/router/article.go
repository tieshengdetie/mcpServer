package router

import (
	"McpServer/api/article"

	"github.com/gin-gonic/gin"
)

// InitArticleRouter 初始化文章相关路由
func InitArticleRouter(Router *gin.RouterGroup) {
	articleRouter := Router.Group("article")
	// 不需要登录的接口
	newArticle := article.NewArticle()
	articleRouter.POST("save", newArticle.SaveArticleApi)             // 保存文章
	articleRouter.POST("generate", newArticle.GenerateArticleApi)    // 调用dify平台autoArticle自动生成文章
	articleRouter.GET("list", newArticle.GetArticleListApi)          // 获取文章列表
	articleRouter.GET("detail/:id", newArticle.GetArticleDetailApi)  // 根据ID获取文章详情

	// 需要登录的接口可以添加中间件
	//articleRouter.POST("save", middleware.AuthMiddleWare(), newArticle.SaveArticleApi)
}
