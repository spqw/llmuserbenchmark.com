package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

type Result struct {
	ID                string  `json:"id"`
	SubmittedAt       string  `json:"submitted_at"`
	ModelName         string  `json:"model_name"`
	ModelFamily       string  `json:"model_family"`
	ModelParams       string  `json:"model_params"`
	Quantization      string  `json:"quantization"`
	DurationTier      string  `json:"duration_tier"`
	TasksCompleted    int     `json:"tasks_completed"`
	AvgTokensPerSec   float64 `json:"avg_tokens_per_sec"`
	AvgTTFTMs         float64 `json:"avg_ttft_ms"`
	ScoreMath         float64 `json:"score_math"`
	ScoreCoding       float64 `json:"score_coding"`
	ScoreReasoning    float64 `json:"score_reasoning"`
	ScoreInstruction  float64 `json:"score_instruction"`
	ScoreOverall      float64 `json:"score_overall"`
	HardwareChip      *string `json:"hardware_chip,omitempty"`
	HardwareRAMGB     *int    `json:"hardware_ram_gb,omitempty"`
	HardwareGPUVRAMGB *int    `json:"hardware_gpu_vram_gb,omitempty"`
	OSVersion         *string `json:"os_version,omitempty"`
	Runtime           *string `json:"runtime,omitempty"`
	ShareSystemInfo   bool    `json:"share_system_info"`
	ShareResults      bool    `json:"share_results"`
}

type LeaderboardEntry struct {
	Rank             int     `json:"rank"`
	ModelName        string  `json:"model_name"`
	ModelFamily      string  `json:"model_family"`
	ModelParams      string  `json:"model_params"`
	Quantization     string  `json:"quantization"`
	AvgTokensPerSec  float64 `json:"avg_tokens_per_sec"`
	AvgTTFTMs        float64 `json:"avg_ttft_ms"`
	ScoreOverall     float64 `json:"score_overall"`
	ScoreMath        float64 `json:"score_math"`
	ScoreCoding      float64 `json:"score_coding"`
	ScoreReasoning   float64 `json:"score_reasoning"`
	ScoreInstruction float64 `json:"score_instruction"`
	HardwareChip     *string `json:"hardware_chip,omitempty"`
	DurationTier     string  `json:"duration_tier"`
	SubmittedAt      string  `json:"submitted_at"`
}

type Stats struct {
	TotalBenchmarks int     `json:"total_benchmarks"`
	UniqueModels    int     `json:"unique_models"`
	AvgTokensPerSec float64 `json:"avg_tokens_per_sec"`
	AvgOverallScore float64 `json:"avg_overall_score"`
	LastUpdated     string  `json:"last_updated"`
}

func boolEnv(name string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(name)))
	return v == "1" || v == "true" || v == "yes"
}

func initDB() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/bench.db"
	}

	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		log.Fatalf("failed to create DB directory: %v", err)
	}

	var err error
	db, err = sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		log.Fatal("failed to open database:", err)
	}

	schema := `
	CREATE TABLE IF NOT EXISTS results (
		id TEXT PRIMARY KEY,
		submitted_at DATETIME DEFAULT (datetime('now')),
		model_name TEXT NOT NULL,
		model_family TEXT NOT NULL,
		model_params TEXT,
		quantization TEXT,
		duration_tier TEXT NOT NULL,
		tasks_completed INTEGER DEFAULT 0,
		avg_tokens_per_sec REAL DEFAULT 0,
		avg_time_to_first_token_ms REAL DEFAULT 0,
		score_math REAL DEFAULT 0,
		score_coding REAL DEFAULT 0,
		score_reasoning REAL DEFAULT 0,
		score_instruction REAL DEFAULT 0,
		score_overall REAL DEFAULT 0,
		hardware_chip TEXT,
		hardware_ram_gb INTEGER,
		hardware_gpu_vram_gb INTEGER,
		os_version TEXT,
		runtime TEXT,
		share_system_info BOOLEAN DEFAULT 0,
		share_results BOOLEAN DEFAULT 1
	);
	CREATE INDEX IF NOT EXISTS idx_results_overall ON results(score_overall DESC);
	CREATE INDEX IF NOT EXISTS idx_results_model ON results(model_family);
	CREATE INDEX IF NOT EXISTS idx_results_submitted ON results(submitted_at DESC);
	`
	if _, err := db.Exec(schema); err != nil {
		log.Fatal("failed to create schema:", err)
	}

	if boolEnv("SEED_ON_START") {
		seedSyntheticDataIfEmpty()
	}
}

func seedSyntheticDataIfEmpty() {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM results").Scan(&count); err != nil {
		log.Printf("seed check failed: %v", err)
		return
	}
	if count > 0 {
		return
	}

	type seedEntry struct {
		Model  string
		Family string
		Params string
		Quant  string
		Chip   string
		RAM    int
		TPS    float64
		TTFT   float64
		Score  float64
		Tier   string
	}

	seed := []seedEntry{
		{"llama3.3:8b-q4_K_M", "llama3.3", "8B", "Q4_K_M", "Apple M1", 16, 33.2, 490, 66.4, "5m"},
		{"llama3.3:8b-q8_0", "llama3.3", "8B", "Q8_0", "Apple M3 Max", 64, 41.8, 360, 74.3, "15m"},
		{"llama3.3:70b-q4_K_M", "llama3.3", "70B", "Q4_K_M", "Apple M4 Max", 128, 9.4, 1320, 82.1, "1h"},
		{"mistral:7b-instruct-q4_K_M", "mistral", "7B", "Q4_K_M", "Apple M2 Pro", 32, 37.1, 430, 68.5, "15m"},
		{"mixtral:8x7b-q4_K_M", "mixtral", "8x7B", "Q4_K_M", "Apple M3 Max", 64, 18.7, 930, 79.2, "1h"},
		{"phi-3:3.8b-q4_K_M", "phi-3", "3.8B", "Q4_K_M", "Apple M2", 24, 52.0, 290, 58.6, "5m"},
		{"phi-3:14b-q4_K_M", "phi-3", "14B", "Q4_K_M", "Apple M3 Pro", 36, 27.3, 620, 71.3, "15m"},
		{"gemma2:9b-q4_K_M", "gemma2", "9B", "Q4_K_M", "Apple M2 Max", 64, 31.9, 520, 69.4, "15m"},
		{"gemma2:27b-q5_K_M", "gemma2", "27B", "Q5_K_M", "Apple M4 Pro", 48, 16.5, 860, 75.8, "1h"},
		{"qwen2.5:7b-q4_K_M", "qwen2.5", "7B", "Q4_K_M", "Apple M1 Pro", 32, 35.7, 470, 67.9, "5m"},
		{"qwen2.5:72b-q4_K_M", "qwen2.5", "72B", "Q4_K_M", "Apple M4 Max", 128, 8.1, 1410, 84.4, "1h"},
		{"deepseek-r1:8b-q4_K_M", "deepseek-r1", "8B", "Q4_K_M", "Apple M3", 24, 29.4, 540, 72.8, "15m"},
		{"deepseek-r1:32b-q4_K_M", "deepseek-r1", "32B", "Q4_K_M", "Apple M3 Ultra", 192, 12.6, 1010, 86.0, "1h"},
		{"llama3.2:3b-q4_K_M", "llama3.2", "3B", "Q4_K_M", "Apple M1", 8, 59.8, 210, 52.4, "5m"},
		{"llama3.2:1b-q4_K_M", "llama3.2", "1B", "Q4_K_M", "Apple M1", 8, 88.1, 130, 43.2, "1m"},
		{"mistral-nemo:12b-q4_K_M", "mistral", "12B", "Q4_K_M", "Apple M2 Pro", 32, 25.0, 610, 70.2, "15m"},
		{"qwen2.5-coder:14b-q4_K_M", "qwen2.5", "14B", "Q4_K_M", "Apple M3 Pro", 36, 21.8, 700, 78.1, "15m"},
		{"gemma2:2b-q4_K_M", "gemma2", "2B", "Q4_K_M", "Apple M2", 16, 73.4, 170, 47.5, "1m"},
		{"phi-4-mini:q4_K_M", "phi-4", "14B", "Q4_K_M", "Apple M4", 32, 28.4, 640, 73.0, "15m"},
		{"llama3.1:8b-q5_K_M", "llama3.1", "8B", "Q5_K_M", "Apple M2 Max", 64, 35.3, 460, 71.7, "15m"},
	}

	insertSQL := `
		INSERT INTO results (
			id, submitted_at, model_name, model_family, model_params, quantization,
			duration_tier, tasks_completed, avg_tokens_per_sec, avg_time_to_first_token_ms,
			score_math, score_coding, score_reasoning, score_instruction, score_overall,
			hardware_chip, hardware_ram_gb, runtime, share_system_info, share_results
		) VALUES (?, datetime('now', ?), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 1)
	`

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i, s := range seed {
		id := fmt.Sprintf("seed-%03d", i+1)
		minsAgo := -(i*17 + rng.Intn(30))
		math := clampScore(s.Score + float64(rng.Intn(11)-5))
		coding := clampScore(s.Score + float64(rng.Intn(11)-5))
		reasoning := clampScore(s.Score + float64(rng.Intn(11)-5))
		instruction := clampScore(s.Score + float64(rng.Intn(11)-5))
		overall := (math*0.25 + coding*0.30 + reasoning*0.25 + instruction*0.20)
		tasks := map[string]int{"1m": 8, "5m": 25, "15m": 60, "1h": 200, "8h": 800}[s.Tier]

		if _, err := db.Exec(insertSQL,
			id, fmt.Sprintf("%d minutes", minsAgo), s.Model, s.Family, s.Params, s.Quant,
			s.Tier, tasks, s.TPS, s.TTFT,
			math, coding, reasoning, instruction, overall,
			s.Chip, s.RAM, "ollama",
		); err != nil {
			log.Printf("seed insert failed for %s: %v", s.Model, err)
		}
	}

	log.Printf("seeded %d synthetic benchmark rows", len(seed))
}

func clampScore(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func jsonResponse(w http.ResponseWriter, data any, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func durationIsValid(t string) bool {
	switch t {
	case "1m", "5m", "15m", "1h", "8h":
		return true
	default:
		return false
	}
}

func handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonResponse(w, map[string]string{"error": "method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	var result Result
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&result); err != nil {
		jsonResponse(w, map[string]string{"error": "invalid JSON"}, http.StatusBadRequest)
		return
	}

	if result.ID == "" || result.ModelName == "" || result.DurationTier == "" {
		jsonResponse(w, map[string]string{"error": "id, model_name, and duration_tier are required"}, http.StatusBadRequest)
		return
	}
	if !durationIsValid(result.DurationTier) {
		jsonResponse(w, map[string]string{"error": "invalid duration_tier"}, http.StatusBadRequest)
		return
	}
	if result.ModelFamily == "" {
		result.ModelFamily = strings.Split(result.ModelName, ":")[0]
	}
	if result.ScoreOverall < 0 || result.ScoreOverall > 100 {
		jsonResponse(w, map[string]string{"error": "score_overall must be between 0 and 100"}, http.StatusBadRequest)
		return
	}

	shareResults := result.ShareResults
	if !result.ShareResults {
		shareResults = false
	}

	var hwChip, osVer, runtime sql.NullString
	var hwRAM, hwVRAM sql.NullInt64
	if result.ShareSystemInfo {
		if result.HardwareChip != nil {
			hwChip = sql.NullString{String: *result.HardwareChip, Valid: true}
		}
		if result.HardwareRAMGB != nil {
			hwRAM = sql.NullInt64{Int64: int64(*result.HardwareRAMGB), Valid: true}
		}
		if result.HardwareGPUVRAMGB != nil {
			hwVRAM = sql.NullInt64{Int64: int64(*result.HardwareGPUVRAMGB), Valid: true}
		}
		if result.OSVersion != nil {
			osVer = sql.NullString{String: *result.OSVersion, Valid: true}
		}
		if result.Runtime != nil {
			runtime = sql.NullString{String: *result.Runtime, Valid: true}
		}
	}

	_, err := db.Exec(`
		INSERT INTO results (
			id, model_name, model_family, model_params, quantization,
			duration_tier, tasks_completed, avg_tokens_per_sec, avg_time_to_first_token_ms,
			score_math, score_coding, score_reasoning, score_instruction, score_overall,
			hardware_chip, hardware_ram_gb, hardware_gpu_vram_gb, os_version, runtime,
			share_system_info, share_results
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		result.ID, result.ModelName, result.ModelFamily, result.ModelParams, result.Quantization,
		result.DurationTier, result.TasksCompleted, result.AvgTokensPerSec, result.AvgTTFTMs,
		result.ScoreMath, result.ScoreCoding, result.ScoreReasoning, result.ScoreInstruction, result.ScoreOverall,
		hwChip, hwRAM, hwVRAM, osVer, runtime,
		result.ShareSystemInfo, shareResults,
	)
	if err != nil {
		jsonResponse(w, map[string]string{"error": "failed to store result"}, http.StatusInternalServerError)
		log.Printf("db insert error: %v", err)
		return
	}

	jsonResponse(w, map[string]string{"status": "ok", "id": result.ID}, http.StatusCreated)
}

func handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResponse(w, map[string]string{"error": "method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if offset < 0 {
		offset = 0
	}
	family := strings.TrimSpace(r.URL.Query().Get("family"))
	tier := strings.TrimSpace(r.URL.Query().Get("duration"))

	sortBy := strings.TrimSpace(r.URL.Query().Get("sort"))
	validSorts := map[string]string{
		"overall":   "score_overall",
		"speed":     "avg_tokens_per_sec",
		"math":      "score_math",
		"coding":    "score_coding",
		"reasoning": "score_reasoning",
		"ttft":      "avg_time_to_first_token_ms",
		"duration":  "duration_tier",
		"submitted": "submitted_at",
	}
	sortCol, ok := validSorts[sortBy]
	if !ok {
		sortCol = "score_overall"
	}
	sortDir := "DESC"
	if sortBy == "ttft" {
		sortDir = "ASC"
	}

	where := []string{"share_results = 1"}
	args := []any{}
	if family != "" {
		where = append(where, "LOWER(model_family) = LOWER(?)")
		args = append(args, family)
	}
	if tier != "" && durationIsValid(tier) {
		where = append(where, "duration_tier = ?")
		args = append(args, tier)
	}

	query := fmt.Sprintf(`
		SELECT model_name, model_family, model_params, quantization,
			avg_tokens_per_sec, avg_time_to_first_token_ms,
			score_overall, score_math, score_coding, score_reasoning, score_instruction,
			CASE WHEN share_system_info = 1 THEN hardware_chip ELSE NULL END AS hardware_chip,
			duration_tier, submitted_at
		FROM results
		WHERE %s
		ORDER BY %s %s
		LIMIT ? OFFSET ?
	`, strings.Join(where, " AND "), sortCol, sortDir)

	args = append(args, limit, offset)
	rows, err := db.Query(query, args...)
	if err != nil {
		jsonResponse(w, map[string]string{"error": "query failed"}, http.StatusInternalServerError)
		log.Printf("leaderboard query error: %v", err)
		return
	}
	defer rows.Close()

	entries := []LeaderboardEntry{}
	rank := offset + 1
	for rows.Next() {
		var e LeaderboardEntry
		if err := rows.Scan(
			&e.ModelName, &e.ModelFamily, &e.ModelParams, &e.Quantization,
			&e.AvgTokensPerSec, &e.AvgTTFTMs,
			&e.ScoreOverall, &e.ScoreMath, &e.ScoreCoding, &e.ScoreReasoning, &e.ScoreInstruction,
			&e.HardwareChip,
			&e.DurationTier, &e.SubmittedAt,
		); err != nil {
			log.Printf("row scan error: %v", err)
			continue
		}
		e.Rank = rank
		rank++
		entries = append(entries, e)
	}

	jsonResponse(w, entries, http.StatusOK)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResponse(w, map[string]string{"error": "method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	var stats Stats
	err := db.QueryRow(`
		SELECT
			COUNT(*) as total,
			COUNT(DISTINCT model_family) as unique_models,
			COALESCE(AVG(avg_tokens_per_sec), 0) as avg_tps,
			COALESCE(AVG(score_overall), 0) as avg_score
		FROM results
		WHERE share_results = 1
	`).Scan(&stats.TotalBenchmarks, &stats.UniqueModels, &stats.AvgTokensPerSec, &stats.AvgOverallScore)
	if err != nil {
		jsonResponse(w, map[string]string{"error": "query failed"}, http.StatusInternalServerError)
		return
	}
	stats.LastUpdated = time.Now().UTC().Format(time.RFC3339)
	jsonResponse(w, stats, http.StatusOK)
}

func handleFamilies(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		jsonResponse(w, map[string]string{"error": "method not allowed"}, http.StatusMethodNotAllowed)
		return
	}

	rows, err := db.Query(`
		SELECT model_family, COUNT(*) as cnt
		FROM results
		WHERE share_results = 1
		GROUP BY model_family
		ORDER BY cnt DESC, model_family ASC
	`)
	if err != nil {
		jsonResponse(w, map[string]string{"error": "query failed"}, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	type family struct {
		Name  string `json:"name"`
		Count int    `json:"count"`
	}
	families := []family{}
	for rows.Next() {
		var f family
		if err := rows.Scan(&f.Name, &f.Count); err == nil {
			families = append(families, f)
		}
	}
	jsonResponse(w, families, http.StatusOK)
}

func main() {
	initDB()
	defer db.Close()

	port := os.Getenv("API_PORT")
	if port == "" {
		port = "3001"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/submit", corsMiddleware(handleSubmit))
	mux.HandleFunc("/api/leaderboard", corsMiddleware(handleLeaderboard))
	mux.HandleFunc("/api/stats", corsMiddleware(handleStats))
	mux.HandleFunc("/api/families", corsMiddleware(handleFamilies))
	mux.HandleFunc("/api/health", corsMiddleware(func(w http.ResponseWriter, _ *http.Request) {
		jsonResponse(w, map[string]string{"status": "ok"}, http.StatusOK)
	}))

	addr := ":" + port
	log.Printf("llmuserbenchmark API listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
