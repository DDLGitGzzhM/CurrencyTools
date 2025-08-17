package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	Server  ServerConfig  `mapstructure:"server"`
	Scraper ScraperConfig `mapstructure:"scraper"`
	AI      AIConfig      `mapstructure:"ai"`
	Storage StorageConfig `mapstructure:"storage"`
}

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

type ScraperConfig struct {
	MaxDays     int      `mapstructure:"max_days"`
	KOLProfiles []string `mapstructure:"kol_profiles"`
}

type AIConfig struct {
	Provider    string `mapstructure:"provider"`
	APIKey      string `mapstructure:"api_key"`
	APIEndpoint string `mapstructure:"api_endpoint"`
}

type StorageConfig struct {
	TempPath   string `mapstructure:"temp_path"`
	ExportPath string `mapstructure:"export_path"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")

	// Set default values
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("scraper.max_days", 2)
	viper.SetDefault("storage.temp_path", "./data/temp")
	viper.SetDefault("storage.export_path", "./data/exports")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	// Create storage directories if they don't exist
	if err := createStorageDirectories(&config.Storage); err != nil {
		return nil, err
	}

	return &config, nil
}

func createStorageDirectories(storage *StorageConfig) error {
	dirs := []string{
		storage.TempPath,
		storage.ExportPath,
	}

	for _, dir := range dirs {
		absPath, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(absPath, 0755); err != nil {
			return err
		}
	}

	return nil
}
