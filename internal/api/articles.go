package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gzm/CurrencyTools/internal/storage"
)

func (h *Handler) GetArticles(c *gin.Context) {
	articles, err := h.storage.LoadLatestArticles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load articles"})
		return
	}

	c.JSON(http.StatusOK, articles)
}

func (h *Handler) AnalyzeArticle(c *gin.Context) {
	articleId := c.Param("articleId")

	// 获取文章
	articles, err := h.storage.LoadLatestArticles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load articles"})
		return
	}

	// 查找指定文章
	var targetArticle *storage.Article
	for i := range articles {
		if articles[i].ID == articleId {
			targetArticle = &articles[i]
			break
		}
	}

	if targetArticle == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article not found"})
		return
	}

	// 进行AI分析
	analysis, err := h.analyzer.Analyze(targetArticle.Content)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to analyze article"})
		return
	}

	// 更新文章的分析结果
	targetArticle.Analysis = analysis
	if err := h.storage.SaveArticles(articles); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save analysis result"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"analysis": analysis,
	})
}
