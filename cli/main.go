package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spqw/llmuserbenchmark.com/cli/bench"
)

var version = "0.1.0"

const apiBaseURL = "https://llmuserbenchmark.com"

func main() {
	duration := flag.String("duration", "5m", "Benchmark duration: 1m, 5m, 15m, 1h, 8h")
	endpoint := flag.String("endpoint", "", "LLM server endpoint (auto-detected if empty)")
	model := flag.String("model", "", "Model name (will prompt to choose if empty)")
	noUpload := flag.Bool("no-upload", false, "Don't upload results to leaderboard")
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("llm-bench v%s\n", version)
		os.Exit(0)
	}

	fmt.Println()
	fmt.Println("  ╔═══════════════════════════════════════╗")
	fmt.Println("  ║     LLM User Benchmark v" + version + "        ║")
	fmt.Println("  ║     llmuserbenchmark.com              ║")
	fmt.Println("  ╚═══════════════════════════════════════╝")
	fmt.Println()

	// Validate duration
	validDurations := map[string]bool{"1m": true, "5m": true, "15m": true, "1h": true, "8h": true}
	if !validDurations[*duration] {
		fmt.Fprintf(os.Stderr, "Error: invalid duration '%s'. Use: 1m, 5m, 15m, 1h, 8h\n", *duration)
		os.Exit(1)
	}

	// Detect or use provided endpoint
	var serverType bench.ServerType
	if *endpoint == "" {
		fmt.Print("  Detecting LLM server... ")
		ep, st, err := bench.DetectServer()
		if err != nil {
			fmt.Println("FAILED")
			fmt.Fprintf(os.Stderr, "\n  %s\n", err)
			fmt.Fprintln(os.Stderr, "  Start one of: ollama serve, llama-server, LM Studio")
			os.Exit(1)
		}
		*endpoint = ep
		serverType = st
		fmt.Printf("found %s at %s\n", st, ep)
	} else {
		// Try to detect server type from endpoint
		if strings.Contains(*endpoint, "11434") {
			serverType = bench.ServerOllama
		} else if strings.Contains(*endpoint, "8080") {
			serverType = bench.ServerLlamaCpp
		} else {
			serverType = bench.ServerLMStudio
		}
	}

	// List models and select
	if *model == "" {
		models, err := bench.ListModels(*endpoint, serverType)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error listing models: %v\n", err)
			os.Exit(1)
		}
		if len(models) == 0 {
			fmt.Fprintln(os.Stderr, "  No models found. Pull a model first (e.g., ollama pull llama3.2)")
			os.Exit(1)
		}
		if len(models) == 1 {
			*model = models[0]
			fmt.Printf("  Using model: %s\n", *model)
		} else {
			fmt.Println("\n  Available models:")
			for i, m := range models {
				fmt.Printf("    [%d] %s\n", i+1, m)
			}
			fmt.Print("\n  Select model [1]: ")
			var choice string
			fmt.Scanln(&choice)
			idx := 0
			if choice != "" {
				idx, _ = strconv.Atoi(choice)
				idx--
			}
			if idx < 0 || idx >= len(models) {
				idx = 0
			}
			*model = models[idx]
		}
	}

	// Parse model info
	modelFamily, modelParams, quantization := parseModelName(*model)

	// Collect system info
	chip, ramGB := getSystemInfo()

	tasks := bench.TasksForDuration(*duration)
	fmt.Printf("\n  Model:     %s\n", *model)
	fmt.Printf("  Duration:  %s (%d tasks)\n", *duration, len(tasks))
	fmt.Printf("  Server:    %s @ %s\n", serverType, *endpoint)
	if chip != "" {
		fmt.Printf("  Hardware:  %s, %d GB RAM\n", chip, ramGB)
	}
	fmt.Println()
	fmt.Println("  Starting benchmark...")
	fmt.Println("  " + strings.Repeat("─", 50))

	// Run benchmark
	cfg := bench.Config{
		Endpoint:     *endpoint,
		ServerType:   serverType,
		Model:        *model,
		DurationTier: *duration,
	}

	startTime := time.Now()
	result, err := bench.RunBenchmark(cfg, func(completed, total int, taskID string) {
		pct := 0
		if total > 0 {
			pct = (completed * 100) / total
		}
		bar := strings.Repeat("█", pct/5) + strings.Repeat("░", 20-pct/5)
		fmt.Printf("\r  [%s] %d/%d %s  ", bar, completed, total, taskID)
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nBenchmark error: %v\n", err)
		os.Exit(1)
	}
	elapsed := time.Since(startTime)

	// Clear progress line
	fmt.Print("\r" + strings.Repeat(" ", 80) + "\r")

	// Display results
	fmt.Println()
	fmt.Println("  ╔═══════════════════════════════════════╗")
	fmt.Println("  ║           BENCHMARK RESULTS           ║")
	fmt.Println("  ╚═══════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("  Model:          %s\n", *model)
	fmt.Printf("  Tasks:          %d/%d completed\n", result.TasksCompleted, len(tasks))
	fmt.Printf("  Duration:       %s\n", elapsed.Round(time.Second))
	fmt.Println()
	fmt.Println("  ── Speed ──────────────────────────────")
	fmt.Printf("  Tokens/sec:     %.1f\n", result.AvgTokensPerSec)
	fmt.Printf("  Avg TTFT:       %.0f ms\n", result.AvgTTFTMs)
	fmt.Println()
	fmt.Println("  ── Quality Scores (0-100) ─────────────")
	fmt.Printf("  Math:           %s\n", formatScore(result.ScoreMath))
	fmt.Printf("  Coding:         %s\n", formatScore(result.ScoreCoding))
	fmt.Printf("  Reasoning:      %s\n", formatScore(result.ScoreReasoning))
	fmt.Printf("  Instruction:    %s\n", formatScore(result.ScoreInstruction))
	fmt.Println("  ──────────────────────────────────────")
	fmt.Printf("  OVERALL:        %s\n", formatScore(result.ScoreOverall))
	fmt.Println()

	if *noUpload {
		fmt.Println("  Results saved locally (--no-upload flag set)")
		return
	}

	// Ask to share
	fmt.Print("  Share results to leaderboard? [Y/n]: ")
	var shareChoice string
	fmt.Scanln(&shareChoice)
	shareResults := shareChoice == "" || strings.ToLower(shareChoice) == "y"

	shareSystem := false
	if shareResults && chip != "" {
		fmt.Print("  Include system info (hardware, OS)? [y/N]: ")
		var sysChoice string
		fmt.Scanln(&sysChoice)
		shareSystem = strings.ToLower(sysChoice) == "y"
	}

	if shareResults {
		ur, err := uploadResults(result, modelFamily, modelParams, quantization,
			chip, ramGB, string(serverType), shareSystem)
		if err != nil {
			fmt.Printf("  Upload failed: %v\n", err)
			fmt.Println("  Results were not uploaded. You can try again later.")
		} else {
			fmt.Println()
			fmt.Printf("  Ranked #%d out of %d (top %.0f%%)\n", ur.Rank, ur.Total, ur.Percentile)
			fmt.Println()
			fmt.Println("  Share your result:")
			fmt.Printf("  %s\n", ur.URL)
		}
	} else {
		fmt.Println("  Results kept private.")
	}
	fmt.Println()
}

func formatScore(score float64) string {
	bar := ""
	filled := int(score / 5)
	if filled > 20 {
		filled = 20
	}
	bar = strings.Repeat("█", filled) + strings.Repeat("░", 20-filled)
	return fmt.Sprintf("%.1f  [%s]", score, bar)
}

func parseModelName(name string) (family, params, quant string) {
	// Ollama format: "llama3.2:3b-q4_K_M" or "mistral:7b"
	parts := strings.SplitN(name, ":", 2)
	family = parts[0]
	if len(parts) > 1 {
		sub := parts[1]
		// Extract parameter count
		for _, segment := range strings.Split(sub, "-") {
			lower := strings.ToLower(segment)
			if strings.HasSuffix(lower, "b") || strings.HasSuffix(lower, "m") {
				if _, err := strconv.ParseFloat(strings.TrimRight(lower, "bm"), 64); err == nil {
					params = strings.ToUpper(segment)
				}
			}
			if strings.HasPrefix(strings.ToUpper(segment), "Q") || strings.HasPrefix(strings.ToUpper(segment), "F") {
				quant = strings.ToUpper(segment)
			}
		}
		// If no separate quant found, check for common patterns
		if quant == "" && strings.Contains(strings.ToUpper(sub), "Q4") {
			quant = "Q4_K_M"
		}
	}
	return
}

func getSystemInfo() (chip string, ramGB int) {
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output()
		if err == nil {
			chip = strings.TrimSpace(string(out))
		}
		out, err = exec.Command("sysctl", "-n", "hw.memsize").Output()
		if err == nil {
			memBytes, _ := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
			if memBytes > 0 {
				ramGB = int(memBytes / (1024 * 1024 * 1024))
			}
		}
	case "linux":
		cpuInfo, err := os.ReadFile("/proc/cpuinfo")
		if err == nil {
			for _, line := range strings.Split(string(cpuInfo), "\n") {
				if strings.HasPrefix(line, "model name") {
					parts := strings.SplitN(line, ":", 2)
					if len(parts) == 2 {
						chip = strings.TrimSpace(parts[1])
						break
					}
				}
			}
		}
		memInfo, err := os.ReadFile("/proc/meminfo")
		if err == nil {
			for _, line := range strings.Split(string(memInfo), "\n") {
				if strings.HasPrefix(line, "MemTotal:") {
					fields := strings.Fields(line)
					if len(fields) >= 2 {
						kb, _ := strconv.ParseInt(fields[1], 10, 64)
						if kb > 0 {
							ramGB = int(kb / (1024 * 1024))
						}
					}
					break
				}
			}
		}
		// Check for NVIDIA GPU
		nv, err := exec.Command("nvidia-smi", "--query-gpu=name", "--format=csv,noheader,nounits").Output()
		if err == nil {
			gpuName := strings.TrimSpace(string(nv))
			if gpuName != "" {
				chip = gpuName
			}
		}
	}
	return
}

type uploadResponse struct {
	Status     string  `json:"status"`
	ID         string  `json:"id"`
	Rank       int     `json:"rank"`
	Total      int     `json:"total"`
	Percentile float64 `json:"percentile"`
	URL        string  `json:"url"`
}

func uploadResults(result *bench.RunResult, family, params, quant, chip string, ramGB int, rt string, shareSystem bool) (*uploadResponse, error) {
	id := uuid.New().String()

	payload := map[string]interface{}{
		"id":                 id,
		"model_name":         result.ModelName,
		"model_family":       family,
		"model_params":       params,
		"quantization":       quant,
		"duration_tier":      result.DurationTier,
		"tasks_completed":    result.TasksCompleted,
		"avg_tokens_per_sec": result.AvgTokensPerSec,
		"avg_ttft_ms":        result.AvgTTFTMs,
		"score_math":         result.ScoreMath,
		"score_coding":       result.ScoreCoding,
		"score_reasoning":    result.ScoreReasoning,
		"score_instruction":  result.ScoreInstruction,
		"score_overall":      result.ScoreOverall,
		"share_system_info":  shareSystem,
		"share_results":      true,
	}

	if shareSystem {
		if chip != "" {
			payload["hardware_chip"] = chip
		}
		if ramGB > 0 {
			payload["hardware_ram_gb"] = ramGB
		}
		payload["runtime"] = rt
	}

	body, _ := json.Marshal(payload)
	resp, err := http.Post(apiBaseURL+"/api/submit", "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 201 {
		return nil, fmt.Errorf("server returned %d", resp.StatusCode)
	}

	var ur uploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&ur); err != nil {
		return nil, err
	}
	return &ur, nil
}
