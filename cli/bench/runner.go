package bench

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// ServerType represents the type of LLM server.
type ServerType string

const (
	ServerOllama   ServerType = "ollama"
	ServerLlamaCpp ServerType = "llama.cpp"
	ServerLMStudio ServerType = "lm-studio"
)

// Config holds benchmark run configuration.
type Config struct {
	Endpoint     string
	ServerType   ServerType
	Model        string
	DurationTier string
}

// TaskResult holds the result of a single benchmark task.
type TaskResult struct {
	TaskID          string
	Category        string
	TokensPerSec    float64
	TTFTMs          float64
	Score           float64
	TotalTokens     int
	DurationMs      float64
	ResponsePreview string
}

// RunResult holds the aggregate results of a benchmark run.
type RunResult struct {
	ModelName        string
	DurationTier     string
	TasksCompleted   int
	TaskResults      []TaskResult
	AvgTokensPerSec  float64
	AvgTTFTMs        float64
	ScoreMath        float64
	ScoreCoding      float64
	ScoreReasoning   float64
	ScoreInstruction float64
	ScoreOverall     float64
	TotalDuration    time.Duration
}

// DetectServer tries to find a running LLM server.
func DetectServer() (string, ServerType, error) {
	endpoints := []struct {
		url        string
		serverType ServerType
		checkPath  string
	}{
		{"http://localhost:11434", ServerOllama, "/api/tags"},
		{"http://localhost:8080", ServerLlamaCpp, "/health"},
		{"http://localhost:1234", ServerLMStudio, "/v1/models"},
	}

	client := &http.Client{Timeout: 2 * time.Second}
	for _, ep := range endpoints {
		resp, err := client.Get(ep.url + ep.checkPath)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return ep.url, ep.serverType, nil
			}
		}
	}
	return "", "", fmt.Errorf("no LLM server found. Please start Ollama, llama.cpp, or LM Studio")
}

// ListModels returns available models from the server.
func ListModels(endpoint string, serverType ServerType) ([]string, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	var models []string

	switch serverType {
	case ServerOllama:
		resp, err := client.Get(endpoint + "/api/tags")
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var data struct {
			Models []struct {
				Name string `json:"name"`
			} `json:"models"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return nil, err
		}
		for _, m := range data.Models {
			models = append(models, m.Name)
		}

	case ServerLlamaCpp, ServerLMStudio:
		resp, err := client.Get(endpoint + "/v1/models")
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var data struct {
			Data []struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
			return nil, err
		}
		for _, m := range data.Data {
			models = append(models, m.ID)
		}
	}

	return models, nil
}

// RunBenchmark executes the benchmark suite and returns results.
func RunBenchmark(cfg Config, progressFn func(completed, total int, taskID string)) (*RunResult, error) {
	tasks := TasksForDuration(cfg.DurationTier)
	result := &RunResult{
		ModelName:    cfg.Model,
		DurationTier: cfg.DurationTier,
	}

	start := time.Now()
	categoryScores := map[string][]float64{}

	for i, task := range tasks {
		if progressFn != nil {
			progressFn(i, len(tasks), task.ID)
		}

		tr, err := runSingleTask(cfg, task)
		if err != nil {
			// Skip failed tasks but count them
			continue
		}

		result.TaskResults = append(result.TaskResults, *tr)
		result.TasksCompleted++
		categoryScores[task.Category] = append(categoryScores[task.Category], tr.Score)
	}

	result.TotalDuration = time.Since(start)

	// Calculate averages
	if result.TasksCompleted > 0 {
		var totalTPS, totalTTFT float64
		for _, tr := range result.TaskResults {
			totalTPS += tr.TokensPerSec
			totalTTFT += tr.TTFTMs
		}
		result.AvgTokensPerSec = totalTPS / float64(result.TasksCompleted)
		result.AvgTTFTMs = totalTTFT / float64(result.TasksCompleted)
	}

	// Category scores
	result.ScoreMath = avgScores(categoryScores["math"])
	result.ScoreCoding = avgScores(categoryScores["coding"])
	result.ScoreReasoning = avgScores(categoryScores["reasoning"])
	result.ScoreInstruction = avgScores(categoryScores["instruction"])

	// Overall = weighted average
	totalWeight := 0.0
	weightedSum := 0.0
	weights := map[string]float64{"math": 0.25, "coding": 0.30, "reasoning": 0.25, "instruction": 0.20}
	for cat, w := range weights {
		if scores, ok := categoryScores[cat]; ok && len(scores) > 0 {
			weightedSum += avgScores(scores) * w
			totalWeight += w
		}
	}
	if totalWeight > 0 {
		result.ScoreOverall = weightedSum / totalWeight
	}

	return result, nil
}

func runSingleTask(cfg Config, task Task) (*TaskResult, error) {
	start := time.Now()

	response, ttftMs, totalTokens, err := callLLM(cfg, task.Prompt)
	if err != nil {
		return nil, err
	}

	duration := time.Since(start)
	tps := 0.0
	if duration.Seconds() > 0 && totalTokens > 0 {
		tps = float64(totalTokens) / duration.Seconds()
	}

	score := task.Eval(response)

	preview := response
	if len(preview) > 80 {
		preview = preview[:80] + "..."
	}

	return &TaskResult{
		TaskID:          task.ID,
		Category:        task.Category,
		TokensPerSec:    tps,
		TTFTMs:          ttftMs,
		Score:           score,
		TotalTokens:     totalTokens,
		DurationMs:      float64(duration.Milliseconds()),
		ResponsePreview: strings.ReplaceAll(preview, "\n", " "),
	}, nil
}

func callLLM(cfg Config, prompt string) (response string, ttftMs float64, totalTokens int, err error) {
	switch cfg.ServerType {
	case ServerOllama:
		return callOllama(cfg.Endpoint, cfg.Model, prompt)
	case ServerLlamaCpp, ServerLMStudio:
		return callOpenAICompat(cfg.Endpoint, cfg.Model, prompt)
	}
	return "", 0, 0, fmt.Errorf("unsupported server type: %s", cfg.ServerType)
}

func callOllama(endpoint, model, prompt string) (string, float64, int, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"model":  model,
		"prompt": prompt,
		"stream": false,
		"options": map[string]interface{}{
			"num_predict": 512,
		},
	})

	start := time.Now()
	resp, err := http.Post(endpoint+"/api/generate", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	ttft := float64(time.Since(start).Milliseconds())

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", 0, 0, err
	}

	var result struct {
		Response           string `json:"response"`
		TotalDuration      int64  `json:"total_duration"`
		EvalCount          int    `json:"eval_count"`
		EvalDuration       int64  `json:"eval_duration"`
		PromptEvalDuration int64  `json:"prompt_eval_duration"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", 0, 0, err
	}

	// Ollama provides prompt_eval_duration as nanoseconds for TTFT
	if result.PromptEvalDuration > 0 {
		ttft = float64(result.PromptEvalDuration) / 1e6 // ns to ms
	}

	return result.Response, ttft, result.EvalCount, nil
}

func callOpenAICompat(endpoint, model, prompt string) (string, float64, int, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": 512,
		"stream":     false,
	})

	start := time.Now()
	resp, err := http.Post(endpoint+"/v1/chat/completions", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", 0, 0, err
	}
	defer resp.Body.Close()
	ttft := float64(time.Since(start).Milliseconds())

	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", 0, 0, err
	}

	if len(result.Choices) == 0 {
		return "", 0, 0, fmt.Errorf("no response from model")
	}

	return result.Choices[0].Message.Content, ttft, result.Usage.CompletionTokens, nil
}

func avgScores(scores []float64) float64 {
	if len(scores) == 0 {
		return 0
	}
	sum := 0.0
	for _, s := range scores {
		sum += s
	}
	return sum / float64(len(scores))
}
