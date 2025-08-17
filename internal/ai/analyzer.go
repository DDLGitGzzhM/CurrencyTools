package ai

import (
	"errors"
)

type Provider string

const (
	ProviderChatGPT  Provider = "chatgpt"
	ProviderDeepseek Provider = "deepseek"
)

type Config struct {
	Provider    Provider
	APIKey      string
	APIEndpoint string
}

type Analyzer interface {
	Analyze(content string) (string, error)
}

func NewAnalyzer(config Config) (Analyzer, error) {
	switch config.Provider {
	case ProviderChatGPT:
		return NewChatGPTAnalyzer(config)
	case ProviderDeepseek:
		return NewDeepseekAnalyzer(config)
	default:
		return nil, errors.New("unsupported AI provider")
	}
}
