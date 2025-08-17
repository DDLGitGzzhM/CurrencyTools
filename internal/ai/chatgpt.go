package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type ChatGPTRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatGPTResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type ChatGPTAnalyzer struct {
	config Config
}

func NewChatGPTAnalyzer(config Config) (*ChatGPTAnalyzer, error) {
	if config.APIKey == "" {
		return nil, fmt.Errorf("ChatGPT API key is required")
	}
	return &ChatGPTAnalyzer{config: config}, nil
}

func (a *ChatGPTAnalyzer) Analyze(content string) (string, error) {
	endpoint := a.config.APIEndpoint
	if endpoint == "" {
		endpoint = "https://api.openai.com/v1/chat/completions"
	}

	// 准备请求
	request := ChatGPTRequest{
		Model: "gpt-3.5-turbo",
		Messages: []ChatMessage{
			{
				Role: "system",
				Content: "你是一个专业的加密货币市场分析师。请分析以下文章内容，" +
					"提供关键信息摘要和市场影响分析。重点关注：\n" +
					"1. 主要观点和论据\n" +
					"2. 可能对市场产生的影响\n" +
					"3. 风险提示（如果有）",
			},
			{
				Role:    "user",
				Content: content,
			},
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// 发送请求
	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+a.config.APIKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API request failed with status: %d", resp.StatusCode)
	}

	// 解析响应
	var response ChatGPTResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no response from ChatGPT")
	}

	return response.Choices[0].Message.Content, nil
}
