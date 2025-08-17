package api

import (
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func (h *Handler) ExportToExcel(c *gin.Context) {
	// 获取最新的文章
	articles, err := h.storage.LoadLatestArticles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load articles"})
		return
	}

	// 导出到Excel
	filePath, err := h.exporter.ExportToExcel(articles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to export to Excel"})
		return
	}

	// 发送文件
	fileName := filepath.Base(filePath)
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.File(filePath)
}
