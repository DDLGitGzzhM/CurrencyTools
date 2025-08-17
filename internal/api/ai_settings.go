package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gzm/CurrencyTools/internal/ai"
)

type AISettings struct {
	Provider    string `json:"provider"`
	APIKey      string `json:"api_key"`
	APIEndpoint string `json:"api_endpoint"`
}

func (h *Handler) GetAISettings(c *gin.Context) {
	c.JSON(http.StatusOK, AISettings{
		Provider:    string(h.config.AI.Provider),
		APIKey:      h.config.AI.APIKey,
		APIEndpoint: h.config.AI.APIEndpoint,
	})
}

func (h *Handler) UpdateAISettings(c *gin.Context) {
	var settings AISettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid request format"})
		return
	}

	// 验证提供商
	if settings.Provider != string(ai.ProviderChatGPT) && settings.Provider != string(ai.ProviderDeepseek) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Invalid AI provider"})
		return
	}

	// 验证API密钥
	if settings.APIKey == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "API key is required"})
		return
	}

	// 更新配置
	h.config.AI.Provider = ai.Provider(settings.Provider)
	h.config.AI.APIKey = settings.APIKey
	h.config.AI.APIEndpoint = settings.APIEndpoint

	// 重新初始化AI分析器
	analyzer, err := ai.NewAnalyzer(ai.Config{
		Provider:    h.config.AI.Provider,
		APIKey:      h.config.AI.APIKey,
		APIEndpoint: h.config.AI.APIEndpoint,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Failed to initialize AI analyzer"})
		return
	}

	h.analyzer = analyzer
	c.JSON(http.StatusOK, gin.H{"success": true})
}
