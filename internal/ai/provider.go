package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Provider abstracts an AI backend.
type Provider interface {
	Ask(ctx context.Context, prompt string) (string, error)
	Name() string
}

// Detect returns the best available provider based on env vars, or nil.
func Detect() Provider {
	if key := os.Getenv("STEWARD_AZURE_OPENAI_KEY"); key != "" {
		endpoint := os.Getenv("STEWARD_AZURE_OPENAI_ENDPOINT")
		deployment := os.Getenv("STEWARD_AZURE_OPENAI_DEPLOYMENT")
		if endpoint != "" && deployment != "" {
			return &azureOpenAI{key: key, endpoint: endpoint, deployment: deployment}
		}
	}
	if key := os.Getenv("STEWARD_OPENAI_KEY"); key != "" {
		return &openAI{key: key}
	}
	if url := os.Getenv("STEWARD_OLLAMA_URL"); url != "" {
		model := os.Getenv("STEWARD_OLLAMA_MODEL")
		if model == "" {
			model = "llama3"
		}
		return &ollama{url: url, model: model}
	}
	return nil
}

// --- Azure OpenAI ---

type azureOpenAI struct {
	key, endpoint, deployment string
}

func (a *azureOpenAI) Name() string { return "Azure OpenAI" }

func (a *azureOpenAI) Ask(ctx context.Context, prompt string) (string, error) {
	url := fmt.Sprintf("%s/openai/deployments/%s/chat/completions?api-version=2024-02-01",
		strings.TrimRight(a.endpoint, "/"), a.deployment)
	return chatCompletion(ctx, url, a.key, "api-key", prompt)
}

// --- OpenAI ---

type openAI struct {
	key string
}

func (o *openAI) Name() string { return "OpenAI" }

func (o *openAI) Ask(ctx context.Context, prompt string) (string, error) {
	return chatCompletion(ctx, "https://api.openai.com/v1/chat/completions", o.key, "bearer", prompt)
}

// --- Ollama (local) ---

type ollama struct {
	url, model string
}

func (ol *ollama) Name() string { return "Ollama (" + ol.model + ")" }

func (ol *ollama) Ask(ctx context.Context, prompt string) (string, error) {
	body := map[string]interface{}{
		"model":  ol.model,
		"prompt": prompt,
		"stream": false,
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ol.url+"/api/generate", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var result struct {
		Response string `json:"response"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	return result.Response, nil
}

// --- shared chat completion for OpenAI-compatible APIs ---

func chatCompletion(ctx context.Context, url, key, authScheme, prompt string) (string, error) {
	body := map[string]interface{}{
		"messages": []map[string]string{
			{"role": "system", "content": "You are a Kubernetes and Azure AKS expert assistant. Be concise and practical."},
			{"role": "user", "content": prompt},
		},
		"max_tokens": 300,
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if authScheme == "bearer" {
		req.Header.Set("Authorization", "Bearer "+key)
	} else {
		req.Header.Set("api-key", key)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 {
		return "(no response)", nil
	}
	return result.Choices[0].Message.Content, nil
}
