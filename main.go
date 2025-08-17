package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/gzm/CurrencyTools/internal/ai"
	"github.com/gzm/CurrencyTools/internal/api"
	"github.com/gzm/CurrencyTools/internal/config"
	"github.com/gzm/CurrencyTools/internal/export"
	"github.com/gzm/CurrencyTools/internal/scraper"
	"github.com/gzm/CurrencyTools/internal/storage"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize components
	scraper := scraper.NewScraper()
	defer scraper.Close()

	storage := storage.NewStorage(cfg.Storage.TempPath, cfg.Storage.ExportPath)

	analyzer, err := ai.NewAnalyzer(ai.Config{
		Provider:    ai.Provider(cfg.AI.Provider),
		APIKey:      cfg.AI.APIKey,
		APIEndpoint: cfg.AI.APIEndpoint,
	})
	if err != nil {
		log.Fatalf("Failed to initialize AI analyzer: %v", err)
	}

	// Initialize exporter
	exporter := export.NewExporter(cfg.Storage.ExportPath)

	// Initialize API handlers
	handler := api.NewHandler(scraper, storage, analyzer, exporter, cfg)

	// Initialize router
	r := gin.Default()

	// Serve static files
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// Routes
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "Binance KOL Article Analyzer",
		})
	})

	// API routes
	apiGroup := r.Group("/api")
	{
		apiGroup.POST("/scrape", handler.StartScrape)
		apiGroup.GET("/progress/:sessionID", handler.GetProgress)
		apiGroup.GET("/articles", handler.GetArticles)
		apiGroup.POST("/analyze/:articleId", handler.AnalyzeArticle)
		apiGroup.GET("/export", handler.ExportToExcel)

		// AI设置
		apiGroup.GET("/ai/settings", handler.GetAISettings)
		apiGroup.POST("/ai/settings", handler.UpdateAISettings)
	}

	// Start server
	if err := r.Run(fmt.Sprintf(":%d", cfg.Server.Port)); err != nil {
		log.Fatal(err)
	}
}
