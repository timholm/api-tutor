package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config holds all configuration for api-tutor.
type Config struct {
	LLM    LLMConfig    `json:"llm"`
	Store  StoreConfig  `json:"store"`
	Synth  SynthConfig  `json:"synth"`
	Server ServerConfig `json:"server"`
}

// LLMConfig configures which LLM backend to use for synthesis.
type LLMConfig struct {
	Provider   string `json:"provider"`    // "ollama", "openai", "anthropic"
	Model      string `json:"model"`       // model name/ID
	BaseURL    string `json:"base_url"`    // override API base URL
	APIKey     string `json:"api_key"`     // API key (or from env)
	MaxTokens  int    `json:"max_tokens"`
	Temperature float64 `json:"temperature"`
}

// StoreConfig configures the persistent store.
type StoreConfig struct {
	Path string `json:"path"` // path to SQLite database file
}

// SynthConfig configures the synthesis process.
type SynthConfig struct {
	MaxExamples     int     `json:"max_examples"`      // max training examples to generate
	MinQuality      float64 `json:"min_quality"`       // minimum quality score to keep
	DiversityThreshold float64 `json:"diversity_threshold"` // similarity threshold for dedup
	MaxClusterSize  int     `json:"max_cluster_size"`  // max API entities per example
	MinClusterSize  int     `json:"min_cluster_size"`  // min API entities per example
}

// ServerConfig configures the optional HTTP server.
type ServerConfig struct {
	Address string `json:"address"`
	Port    int    `json:"port"`
}

// Defaults returns a Config with sensible defaults.
func Defaults() *Config {
	return &Config{
		LLM: LLMConfig{
			Provider:    "ollama",
			Model:       "llama3.2",
			BaseURL:     "http://localhost:11434",
			MaxTokens:   2048,
			Temperature: 0.7,
		},
		Store: StoreConfig{
			Path: "api-tutor.db",
		},
		Synth: SynthConfig{
			MaxExamples:        500,
			MinQuality:         0.5,
			DiversityThreshold: 0.8,
			MaxClusterSize:     4,
			MinClusterSize:     1,
		},
		Server: ServerConfig{
			Address: "0.0.0.0",
			Port:    8080,
		},
	}
}

// Load reads config from a file, returning defaults for any missing values.
// If path is empty, it looks for ~/.api-tutor.json then .api-tutor.json in cwd.
func Load(path string) (*Config, error) {
	cfg := Defaults()

	if path == "" {
		candidates := []string{
			filepath.Join(os.Getenv("HOME"), ".api-tutor.json"),
			".api-tutor.json",
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				path = c
				break
			}
		}
	}

	if path == "" {
		applyEnv(cfg)
		return cfg, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	if err := json.NewDecoder(f).Decode(cfg); err != nil {
		return nil, err
	}

	applyEnv(cfg)
	return cfg, nil
}

// applyEnv overlays environment variable values onto cfg.
func applyEnv(cfg *Config) {
	if v := os.Getenv("OPENAI_API_KEY"); v != "" && cfg.LLM.Provider == "openai" {
		cfg.LLM.APIKey = v
	}
	if v := os.Getenv("ANTHROPIC_API_KEY"); v != "" && cfg.LLM.Provider == "anthropic" {
		cfg.LLM.APIKey = v
	}
	if v := os.Getenv("API_TUTOR_DB"); v != "" {
		cfg.Store.Path = v
	}
	if v := os.Getenv("API_TUTOR_MODEL"); v != "" {
		cfg.LLM.Model = v
	}
}
