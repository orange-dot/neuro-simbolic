// Package llm provides LLM integration for neuro-symbolic candidate generation.
package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Provider identifies the LLM provider.
type Provider string

const (
	// ProviderOpenAI uses OpenAI's API.
	ProviderOpenAI Provider = "openai"
	// ProviderAnthropic uses Anthropic's API.
	ProviderAnthropic Provider = "anthropic"
	// ProviderLocal uses a local model (e.g., Ollama).
	ProviderLocal Provider = "local"
)

// Client provides access to LLM APIs.
type Client struct {
	mu sync.RWMutex

	// Provider identifies which API to use.
	Provider Provider

	// APIKey for authentication.
	APIKey string

	// BaseURL for the API endpoint.
	BaseURL string

	// Model to use for completions.
	Model string

	// HTTPClient for making requests.
	HTTPClient *http.Client

	// MaxRetries for failed requests.
	MaxRetries int

	// RetryDelay between retries.
	RetryDelay time.Duration

	// RateLimiter controls request rate.
	RateLimiter *RateLimiter

	// Stats tracks usage statistics.
	Stats ClientStats
}

// ClientStats tracks API usage.
type ClientStats struct {
	TotalRequests   int64         `json:"total_requests"`
	SuccessfulCalls int64         `json:"successful_calls"`
	FailedCalls     int64         `json:"failed_calls"`
	TotalTokens     int64         `json:"total_tokens"`
	TotalLatency    time.Duration `json:"total_latency"`
}

// ClientConfig configures the LLM client.
type ClientConfig struct {
	Provider   Provider
	APIKey     string
	BaseURL    string
	Model      string
	MaxRetries int
	Timeout    time.Duration
	RateLimit  float64 // Requests per second
}

// DefaultOpenAIConfig returns default config for OpenAI.
func DefaultOpenAIConfig(apiKey string) ClientConfig {
	return ClientConfig{
		Provider:   ProviderOpenAI,
		APIKey:     apiKey,
		BaseURL:    "https://api.openai.com/v1",
		Model:      "gpt-4",
		MaxRetries: 3,
		Timeout:    60 * time.Second,
		RateLimit:  10,
	}
}

// DefaultAnthropicConfig returns default config for Anthropic.
func DefaultAnthropicConfig(apiKey string) ClientConfig {
	return ClientConfig{
		Provider:   ProviderAnthropic,
		APIKey:     apiKey,
		BaseURL:    "https://api.anthropic.com/v1",
		Model:      "claude-3-sonnet-20240229",
		MaxRetries: 3,
		Timeout:    60 * time.Second,
		RateLimit:  10,
	}
}

// DefaultLocalConfig returns default config for local models.
func DefaultLocalConfig(baseURL string) ClientConfig {
	return ClientConfig{
		Provider:   ProviderLocal,
		BaseURL:    baseURL,
		Model:      "llama2",
		MaxRetries: 2,
		Timeout:    120 * time.Second,
		RateLimit:  100, // No real limit for local
	}
}

// NewClient creates a new LLM client.
func NewClient(config ClientConfig) *Client {
	client := &Client{
		Provider:   config.Provider,
		APIKey:     config.APIKey,
		BaseURL:    config.BaseURL,
		Model:      config.Model,
		MaxRetries: config.MaxRetries,
		RetryDelay: time.Second,
		HTTPClient: &http.Client{
			Timeout: config.Timeout,
		},
	}

	if config.RateLimit > 0 {
		client.RateLimiter = NewRateLimiter(config.RateLimit)
	}

	return client
}

// Message represents a chat message.
type Message struct {
	Role    string `json:"role"` // "system", "user", "assistant"
	Content string `json:"content"`
}

// CompletionRequest is a request for chat completion.
type CompletionRequest struct {
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	TopP        float64   `json:"top_p,omitempty"`
	Stop        []string  `json:"stop,omitempty"`
}

// CompletionResponse is the response from a completion request.
type CompletionResponse struct {
	Content      string        `json:"content"`
	FinishReason string        `json:"finish_reason"`
	TokensUsed   int           `json:"tokens_used"`
	Latency      time.Duration `json:"latency"`
	Model        string        `json:"model"`
}

// Complete sends a completion request.
func (c *Client) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	c.mu.Lock()
	c.Stats.TotalRequests++
	c.mu.Unlock()

	// Rate limiting
	if c.RateLimiter != nil {
		c.RateLimiter.Wait()
	}

	var lastErr error
	for attempt := 0; attempt <= c.MaxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(c.RetryDelay * time.Duration(attempt)):
			}
		}

		resp, err := c.doRequest(ctx, req)
		if err == nil {
			c.mu.Lock()
			c.Stats.SuccessfulCalls++
			c.Stats.TotalTokens += int64(resp.TokensUsed)
			c.Stats.TotalLatency += resp.Latency
			c.mu.Unlock()
			return resp, nil
		}

		lastErr = err

		// Don't retry on context errors
		if ctx.Err() != nil {
			break
		}

		// Don't retry on client errors (4xx)
		if isClientError(err) {
			break
		}
	}

	c.mu.Lock()
	c.Stats.FailedCalls++
	c.mu.Unlock()

	return nil, lastErr
}

// doRequest performs the actual API request.
func (c *Client) doRequest(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	start := time.Now()

	switch c.Provider {
	case ProviderOpenAI:
		return c.doOpenAIRequest(ctx, req, start)
	case ProviderAnthropic:
		return c.doAnthropicRequest(ctx, req, start)
	case ProviderLocal:
		return c.doLocalRequest(ctx, req, start)
	default:
		return nil, fmt.Errorf("unsupported provider: %s", c.Provider)
	}
}

// OpenAI request/response types
type openAIRequest struct {
	Model       string          `json:"model"`
	Messages    []Message       `json:"messages"`
	MaxTokens   int             `json:"max_tokens,omitempty"`
	Temperature float64         `json:"temperature,omitempty"`
	TopP        float64         `json:"top_p,omitempty"`
	Stop        []string        `json:"stop,omitempty"`
}

type openAIResponse struct {
	ID      string `json:"id"`
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		TotalTokens int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}

func (c *Client) doOpenAIRequest(ctx context.Context, req CompletionRequest, start time.Time) (*CompletionResponse, error) {
	oaiReq := openAIRequest{
		Model:       c.Model,
		Messages:    req.Messages,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		TopP:        req.TopP,
		Stop:        req.Stop,
	}

	if oaiReq.MaxTokens == 0 {
		oaiReq.MaxTokens = 2048
	}

	body, err := json.Marshal(oaiReq)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.APIKey)

	httpResp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var oaiResp openAIResponse
	if err := json.Unmarshal(respBody, &oaiResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	if oaiResp.Error != nil {
		return nil, &APIError{
			StatusCode: httpResp.StatusCode,
			Message:    oaiResp.Error.Message,
			Type:       oaiResp.Error.Type,
		}
	}

	if len(oaiResp.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	return &CompletionResponse{
		Content:      oaiResp.Choices[0].Message.Content,
		FinishReason: oaiResp.Choices[0].FinishReason,
		TokensUsed:   oaiResp.Usage.TotalTokens,
		Latency:      time.Since(start),
		Model:        c.Model,
	}, nil
}

// Anthropic request/response types
type anthropicRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	System      string    `json:"system,omitempty"`
	Temperature float64   `json:"temperature,omitempty"`
	TopP        float64   `json:"top_p,omitempty"`
	StopSeqs    []string  `json:"stop_sequences,omitempty"`
}

type anthropicResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

func (c *Client) doAnthropicRequest(ctx context.Context, req CompletionRequest, start time.Time) (*CompletionResponse, error) {
	// Extract system message
	var systemMsg string
	var messages []Message
	for _, msg := range req.Messages {
		if msg.Role == "system" {
			systemMsg = msg.Content
		} else {
			messages = append(messages, msg)
		}
	}

	antReq := anthropicRequest{
		Model:       c.Model,
		Messages:    messages,
		MaxTokens:   req.MaxTokens,
		System:      systemMsg,
		Temperature: req.Temperature,
		TopP:        req.TopP,
		StopSeqs:    req.Stop,
	}

	if antReq.MaxTokens == 0 {
		antReq.MaxTokens = 2048
	}

	body, err := json.Marshal(antReq)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("x-api-key", c.APIKey)
	httpReq.Header.Set("anthropic-version", "2023-06-01")

	httpResp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var antResp anthropicResponse
	if err := json.Unmarshal(respBody, &antResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	if antResp.Error != nil {
		return nil, &APIError{
			StatusCode: httpResp.StatusCode,
			Message:    antResp.Error.Message,
			Type:       antResp.Error.Type,
		}
	}

	var content string
	for _, c := range antResp.Content {
		if c.Type == "text" {
			content += c.Text
		}
	}

	return &CompletionResponse{
		Content:      content,
		FinishReason: antResp.StopReason,
		TokensUsed:   antResp.Usage.InputTokens + antResp.Usage.OutputTokens,
		Latency:      time.Since(start),
		Model:        c.Model,
	}, nil
}

// Local (Ollama-compatible) request
type localRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Options  struct {
		Temperature float64 `json:"temperature,omitempty"`
		TopP        float64 `json:"top_p,omitempty"`
		NumPredict  int     `json:"num_predict,omitempty"`
	} `json:"options,omitempty"`
}

type localResponse struct {
	Message struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"message"`
	Done bool `json:"done"`
}

func (c *Client) doLocalRequest(ctx context.Context, req CompletionRequest, start time.Time) (*CompletionResponse, error) {
	localReq := localRequest{
		Model:    c.Model,
		Messages: req.Messages,
		Stream:   false,
	}
	localReq.Options.Temperature = req.Temperature
	localReq.Options.TopP = req.TopP
	localReq.Options.NumPredict = req.MaxTokens

	body, err := json.Marshal(localReq)
	if err != nil {
		return nil, fmt.Errorf("marshaling request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("making request: %w", err)
	}
	defer httpResp.Body.Close()

	respBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	var localResp localResponse
	if err := json.Unmarshal(respBody, &localResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return &CompletionResponse{
		Content:      localResp.Message.Content,
		FinishReason: "stop",
		Latency:      time.Since(start),
		Model:        c.Model,
	}, nil
}

// APIError represents an API error.
type APIError struct {
	StatusCode int
	Message    string
	Type       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d (%s): %s", e.StatusCode, e.Type, e.Message)
}

func isClientError(err error) bool {
	if apiErr, ok := err.(*APIError); ok {
		return apiErr.StatusCode >= 400 && apiErr.StatusCode < 500
	}
	return false
}

// RateLimiter limits request rate.
type RateLimiter struct {
	mu       sync.Mutex
	rate     float64
	lastCall time.Time
}

// NewRateLimiter creates a rate limiter.
func NewRateLimiter(requestsPerSecond float64) *RateLimiter {
	return &RateLimiter{
		rate: requestsPerSecond,
	}
}

// Wait blocks until a request can be made.
func (rl *RateLimiter) Wait() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	if rl.rate <= 0 {
		return
	}

	minInterval := time.Duration(float64(time.Second) / rl.rate)
	elapsed := time.Since(rl.lastCall)

	if elapsed < minInterval {
		time.Sleep(minInterval - elapsed)
	}

	rl.lastCall = time.Now()
}

// GetStats returns client statistics.
func (c *Client) GetStats() ClientStats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Stats
}

// SimpleComplete is a convenience method for simple completions.
func (c *Client) SimpleComplete(ctx context.Context, prompt string) (string, error) {
	resp, err := c.Complete(ctx, CompletionRequest{
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
	})
	if err != nil {
		return "", err
	}
	return resp.Content, nil
}

// ChatComplete is a convenience method for chat completions with system prompt.
func (c *Client) ChatComplete(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	resp, err := c.Complete(ctx, CompletionRequest{
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
	})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(resp.Content), nil
}
