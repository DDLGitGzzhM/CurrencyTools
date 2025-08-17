package scraper

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

type Article struct {
	Title    string    `json:"title"`
	Content  string    `json:"content"`
	URL      string    `json:"url"`
	Author   string    `json:"author"`
	PostTime time.Time `json:"post_time"`
}

type ProgressCallback func(current, total int)

type Scraper struct {
	ctx    context.Context
	cancel context.CancelFunc
}

func NewScraper() *Scraper {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
	)

	allocCtx, _ := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx)

	return &Scraper{
		ctx:    ctx,
		cancel: cancel,
	}
}

func (s *Scraper) Close() {
	s.cancel()
}

func (s *Scraper) ScrapeArticles(profileURL string, days int, progress ProgressCallback) ([]Article, error) {
	var articles []Article

	// Navigate to profile page
	if err := chromedp.Run(s.ctx, chromedp.Navigate(profileURL)); err != nil {
		return nil, fmt.Errorf("failed to navigate to profile: %w", err)
	}

	// Wait for articles to load
	if err := chromedp.Run(s.ctx, chromedp.WaitVisible(".article-list", chromedp.ByQuery)); err != nil {
		return nil, fmt.Errorf("failed to find articles: %w", err)
	}

	// Get total number of articles
	var totalArticles int
	if err := chromedp.Run(s.ctx, chromedp.Evaluate(`document.querySelectorAll('.article-item').length`, &totalArticles)); err != nil {
		return nil, fmt.Errorf("failed to count articles: %w", err)
	}

	// Extract article data
	var articleNodes []map[string]interface{}
	if err := chromedp.Run(s.ctx, chromedp.Evaluate(`
		Array.from(document.querySelectorAll('.article-item')).map(item => ({
			title: item.querySelector('.title')?.textContent?.trim(),
			content: item.querySelector('.content')?.textContent?.trim(),
			url: item.querySelector('a')?.href,
			author: item.querySelector('.author')?.textContent?.trim(),
			postTime: item.querySelector('.time')?.getAttribute('data-time')
		}))
	`, &articleNodes)); err != nil {
		return nil, fmt.Errorf("failed to extract articles: %w", err)
	}

	// Process articles
	cutoffTime := time.Now().AddDate(0, 0, -days)
	for i, node := range articleNodes {
		if progress != nil {
			progress(i+1, totalArticles)
		}

		// Parse article data
		postTime, err := time.Parse(time.RFC3339, node["postTime"].(string))
		if err != nil {
			continue
		}

		// Skip old articles
		if postTime.Before(cutoffTime) {
			continue
		}

		article := Article{
			Title:    node["title"].(string),
			Content:  node["content"].(string),
			URL:      node["url"].(string),
			Author:   node["author"].(string),
			PostTime: postTime,
		}

		articles = append(articles, article)
	}

	return articles, nil
}

// ScrollToBottom scrolls to the bottom of the page until no more content loads
func (s *Scraper) ScrollToBottom() error {
	return chromedp.Run(s.ctx, chromedp.Evaluate(`
		new Promise((resolve, reject) => {
			let lastHeight = document.documentElement.scrollHeight;
			let attempts = 0;
			const maxAttempts = 10;
			
			function scroll() {
				window.scrollTo(0, document.documentElement.scrollHeight);
				setTimeout(() => {
					let newHeight = document.documentElement.scrollHeight;
					if (newHeight > lastHeight) {
						lastHeight = newHeight;
						attempts = 0;
						scroll();
					} else if (attempts < maxAttempts) {
						attempts++;
						scroll();
					} else {
						resolve();
					}
				}, 1000);
			}
			
			scroll();
		})
	`, nil))
}
