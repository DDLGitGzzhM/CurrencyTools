package api

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gzm/CurrencyTools/internal/ai"
	"github.com/gzm/CurrencyTools/internal/config"
	"github.com/gzm/CurrencyTools/internal/export"
	"github.com/gzm/CurrencyTools/internal/scraper"
	"github.com/gzm/CurrencyTools/internal/storage"
)

type ScrapeRequest struct {
	URLs []string `json:"urls" binding:"required,min=1"`
	Days int      `json:"days" binding:"required,min=1,max=7"`
}

type ScrapeProgress struct {
	Total    int  `json:"total"`
	Current  int  `json:"current"`
	Complete bool `json:"complete"`
}

type Handler struct {
	scraper  *scraper.Scraper
	storage  *storage.Storage
	analyzer ai.Analyzer
	exporter *export.Exporter
	config   *config.Config
	progress map[string]*ScrapeProgress
	mu       sync.RWMutex
}

func NewHandler(scraper *scraper.Scraper, storage *storage.Storage, analyzer ai.Analyzer, exporter *export.Exporter, config *config.Config) *Handler {
	return &Handler{
		scraper:  scraper,
		storage:  storage,
		analyzer: analyzer,
		exporter: exporter,
		config:   config,
		progress: make(map[string]*ScrapeProgress),
	}
}

func (h *Handler) StartScrape(c *gin.Context) {
	var req ScrapeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Generate session ID
	sessionID := time.Now().Format("20060102150405")

	// Initialize progress
	h.mu.Lock()
	h.progress[sessionID] = &ScrapeProgress{
		Total:    len(req.URLs),
		Current:  0,
		Complete: false,
	}
	h.mu.Unlock()

	// Start scraping in background
	go h.scrapeArticles(sessionID, req.URLs, req.Days)

	c.JSON(http.StatusOK, gin.H{
		"session_id": sessionID,
		"message":    "Scraping started",
	})
}

func (h *Handler) GetProgress(c *gin.Context) {
	sessionID := c.Param("sessionID")

	h.mu.RLock()
	progress, exists := h.progress[sessionID]
	h.mu.RUnlock()

	if !exists {
		c.JSON(http.StatusNotFound, gin.H{"error": "Session not found"})
		return
	}

	c.JSON(http.StatusOK, progress)
}

func (h *Handler) scrapeArticles(sessionID string, urls []string, days int) {
	var allArticles []storage.Article

	for i, url := range urls {
		articles, err := h.scraper.ScrapeArticles(url, days, func(current, total int) {
			h.mu.Lock()
			if prog := h.progress[sessionID]; prog != nil {
				prog.Current = i
			}
			h.mu.Unlock()
		})

		if err != nil {
			continue
		}

		// Convert to storage.Article
		for _, article := range articles {
			storageArticle := storage.Article{
				Title:    article.Title,
				Content:  article.Content,
				URL:      article.URL,
				Author:   article.Author,
				PostTime: article.PostTime,
			}
			allArticles = append(allArticles, storageArticle)
		}
	}

	// Save articles
	if err := h.storage.SaveArticles(allArticles); err != nil {
		// Log error
	}

	// Mark as complete
	h.mu.Lock()
	if prog := h.progress[sessionID]; prog != nil {
		prog.Complete = true
	}
	h.mu.Unlock()
}
