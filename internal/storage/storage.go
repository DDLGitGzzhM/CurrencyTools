package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Article struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Content  string    `json:"content"`
	URL      string    `json:"url"`
	Author   string    `json:"author"`
	PostTime time.Time `json:"post_time"`
	Analysis string    `json:"analysis,omitempty"`
}

type Storage struct {
	tempPath   string
	exportPath string
}

func NewStorage(tempPath, exportPath string) *Storage {
	return &Storage{
		tempPath:   tempPath,
		exportPath: exportPath,
	}
}

// SaveArticles saves articles to temporary storage
func (s *Storage) SaveArticles(articles []Article) error {
	// Create a new file with timestamp
	filename := filepath.Join(s.tempPath, "articles_"+time.Now().Format("20060102_150405")+".json")

	// Convert articles to JSON
	data, err := json.MarshalIndent(articles, "", "  ")
	if err != nil {
		return err
	}

	// Write to file
	if err := os.WriteFile(filename, data, 0644); err != nil {
		return err
	}

	// Remove old files
	return s.cleanupOldFiles()
}

// LoadLatestArticles loads the most recent articles from storage
func (s *Storage) LoadLatestArticles() ([]Article, error) {
	// Get list of article files
	files, err := filepath.Glob(filepath.Join(s.tempPath, "articles_*.json"))
	if err != nil {
		return nil, err
	}

	if len(files) == 0 {
		return []Article{}, nil
	}

	// Get the most recent file
	latestFile := files[len(files)-1]

	// Read file
	data, err := os.ReadFile(latestFile)
	if err != nil {
		return nil, err
	}

	// Parse JSON
	var articles []Article
	if err := json.Unmarshal(data, &articles); err != nil {
		return nil, err
	}

	return articles, nil
}

// cleanupOldFiles removes all but the most recent articles file
func (s *Storage) cleanupOldFiles() error {
	files, err := filepath.Glob(filepath.Join(s.tempPath, "articles_*.json"))
	if err != nil {
		return err
	}

	// Keep only the most recent file
	if len(files) > 1 {
		for _, file := range files[:len(files)-1] {
			if err := os.Remove(file); err != nil {
				return err
			}
		}
	}

	return nil
}
