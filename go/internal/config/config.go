package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// ConfigData 配置数据结构
type ConfigData struct {
	Port                    int      `json:"port,omitempty"`
	AdminKey                string   `json:"adminKey,omitempty"`
	MaxReplayMessages       int      `json:"maxReplayMessages,omitempty"`
	MaxQueryChars           int      `json:"maxQueryChars,omitempty"`
	ContextResetThreshold   int      `json:"contextResetThreshold,omitempty"`
	MaxConcurrentPerAccount int      `json:"maxConcurrentPerAccount,omitempty"`
	ThinkMode               string   `json:"thinkMode,omitempty"` // "passthrough", "strip", "separate"
	SessionTtlDays          int      `json:"sessionTtlDays,omitempty"`
	SessionIsolation        string   `json:"sessionIsolation,omitempty"` // "manual", "auto", "per-request"
	ApiKeys                 []ApiKeyRecord `json:"api_keys,omitempty"`
	Sessions                []SessionRecord `json:"sessions,omitempty"`
}

// ApiKeyRecord API 密钥记录
type ApiKeyRecord struct {
	ID           string  `json:"id"`
	Key          string  `json:"key"`
	Name         *string `json:"name"`
	IsActive     int     `json:"is_active"`
	CreatedAt    string  `json:"created_at"`
	LastUsedAt   *string `json:"last_used_at"`
	RequestCount int     `json:"request_count"`
}

// SessionRecord 会话记录
type SessionRecord struct {
	ID                     string `json:"id"`
	AccountID              string `json:"account_id"`
	ClientSessionID        string `json:"client_session_id"`
	ConversationID         string `json:"conversation_id"`
	LastMessageFingerprint string `json:"last_message_fingerprint"`
	CumulativePromptTokens int    `json:"cumulative_prompt_tokens"`
	IsExpired              int    `json:"is_expired"`
	CreatedAt              string `json:"created_at"`
	LastUsedAt             string `json:"last_used_at"`
}

// AccountRecord 账号记录
type AccountRecord struct {
	ID             string  `json:"id"`
	Alias          *string `json:"alias"`
	ServiceToken   string  `json:"service_token"`
	UserID         string  `json:"user_id"`
	PhToken        string  `json:"ph_token"`
	ApiKey         string  `json:"api_key"`
	IsActive       int     `json:"is_active"`
	ActiveRequests int     `json:"active_requests"`
	RequestCount   int     `json:"request_count"`
	CreatedAt      string  `json:"created_at"`
}

// RequestLogRecord 请求日志记录
type RequestLogRecord struct {
	ID               string  `json:"id"`
	AccountID        string  `json:"account_id"`
	SessionID        *string `json:"session_id"`
	ApiKeyId         *string `json:"api_key_id"`
	Endpoint         string  `json:"endpoint"`
	Model            string  `json:"model"`
	PromptTokens     *int    `json:"prompt_tokens"`
	CompletionTokens *int    `json:"completion_tokens"`
	ReasoningTokens  *int    `json:"reasoning_tokens"`
	DurationMs       int     `json:"duration_ms"`
	Status           string  `json:"status"`
	Error            *string `json:"error"`
	CreatedAt        string  `json:"created_at"`
}

var defaults = ConfigData{
	Port:                    8080,
	AdminKey:                "admin",
	MaxReplayMessages:       20,
	MaxQueryChars:           100000,
	ContextResetThreshold:   150000,
	MaxConcurrentPerAccount: 99999,
	ThinkMode:               "separate",
	SessionTtlDays:          7,
	SessionIsolation:        "auto",
}

var cfg ConfigData

// GetConfig 获取全局配置
func GetConfig() *ConfigData {
	return &cfg
}

// LoadConfig 加载配置
func LoadConfig() {
	cfg = ConfigData{}
	data := loadJsonConfig()

	// 复制数值字段
	if data.Port > 0 {
		cfg.Port = data.Port
	} else {
		cfg.Port = defaults.Port
	}

	if data.AdminKey != "" {
		cfg.AdminKey = data.AdminKey
	} else {
		cfg.AdminKey = defaults.AdminKey
	}

	if data.MaxReplayMessages > 0 {
		cfg.MaxReplayMessages = data.MaxReplayMessages
	} else {
		cfg.MaxReplayMessages = defaults.MaxReplayMessages
	}

	if data.MaxQueryChars > 0 {
		cfg.MaxQueryChars = data.MaxQueryChars
	} else {
		cfg.MaxQueryChars = defaults.MaxQueryChars
	}

	if data.ContextResetThreshold > 0 {
		cfg.ContextResetThreshold = data.ContextResetThreshold
	} else {
		cfg.ContextResetThreshold = defaults.ContextResetThreshold
	}

	if data.MaxConcurrentPerAccount > 0 {
		cfg.MaxConcurrentPerAccount = data.MaxConcurrentPerAccount
	} else {
		cfg.MaxConcurrentPerAccount = defaults.MaxConcurrentPerAccount
	}

	if data.ThinkMode != "" && isValidThinkMode(data.ThinkMode) {
		cfg.ThinkMode = data.ThinkMode
	} else {
		cfg.ThinkMode = defaults.ThinkMode
	}

	if data.SessionIsolation != "" && isValidSessionIsolation(data.SessionIsolation) {
		cfg.SessionIsolation = data.SessionIsolation
	} else {
		cfg.SessionIsolation = defaults.SessionIsolation
	}

	if data.SessionTtlDays > 0 {
		cfg.SessionTtlDays = data.SessionTtlDays
	} else {
		cfg.SessionTtlDays = defaults.SessionTtlDays
	}

	cfg.ApiKeys = data.ApiKeys
	cfg.Sessions = data.Sessions

	log.Printf("[CONFIG] Loaded from JSON: %+v", map[string]interface{}{
		"port":                    cfg.Port,
		"adminKey":                cfg.AdminKey,
		"maxReplayMessages":       cfg.MaxReplayMessages,
		"maxQueryChars":           cfg.MaxQueryChars,
		"contextResetThreshold":   cfg.ContextResetThreshold,
		"maxConcurrentPerAccount": cfg.MaxConcurrentPerAccount,
		"thinkMode":               cfg.ThinkMode,
		"sessionTtlDays":          cfg.SessionTtlDays,
		"sessionIsolation":        cfg.SessionIsolation,
	})
}

func isValidThinkMode(mode string) bool {
	return mode == "passthrough" || mode == "strip" || mode == "separate"
}

func isValidSessionIsolation(mode string) bool {
	return mode == "manual" || mode == "auto" || mode == "per-request"
}

// SaveSetting 保存设置
func SaveSetting(key string, value string) {
	data := loadJsonConfig()

	// 根据 key 设置对应的值
	switch key {
	case "port":
		var port int
		if fmt.Sscanf(value, "%d", &port) == nil && port > 0 {
			data.Port = port
		}
	case "adminKey":
		data.AdminKey = value
	case "maxReplayMessages":
		var v int
		if fmt.Sscanf(value, "%d", &v) == nil && v > 0 {
			data.MaxReplayMessages = v
		}
	case "maxQueryChars":
		var v int
		if fmt.Sscanf(value, "%d", &v) == nil && v > 0 {
			data.MaxQueryChars = v
		}
	case "contextResetThreshold":
		var v int
		if fmt.Sscanf(value, "%d", &v) == nil && v > 0 {
			data.ContextResetThreshold = v
		}
	case "maxConcurrentPerAccount":
		var v int
		if fmt.Sscanf(value, "%d", &v) == nil && v > 0 {
			data.MaxConcurrentPerAccount = v
		}
	case "thinkMode":
		if isValidThinkMode(value) {
			data.ThinkMode = value
		}
	case "sessionIsolation":
		if isValidSessionIsolation(value) {
			data.SessionIsolation = value
		}
	case "sessionTtlDays":
		var v int
		if fmt.Sscanf(value, "%d", &v) == nil && v > 0 {
			data.SessionTtlDays = v
		}
	}

	saveConfig(data)
}

// getConfigPath 获取配置文件路径
func getConfigPath() string {
	execPath, _ := os.Executable()
	execDir := filepath.Dir(execPath)
	return filepath.Join(execDir, "data", "config.json")
}

// loadJsonConfig 加载 JSON 配置
func loadJsonConfig() ConfigData {
	configPath := getConfigPath()
	
	data, err := os.ReadFile(configPath)
	if err != nil {
		// 文件不存在或读取失败，返回默认值
		return ConfigData{
			ApiKeys:  []ApiKeyRecord{},
			Sessions: []SessionRecord{},
		}
	}

	var config ConfigData
	if err := json.Unmarshal(data, &config); err != nil {
		// JSON 解析失败，返回默认值
		return ConfigData{
			ApiKeys:  []ApiKeyRecord{},
			Sessions: []SessionRecord{},
		}
	}

	return config
}

// saveConfig 保存配置
func saveConfig(data ConfigData) {
	configPath := getConfigPath()
	
	// 确保目录存在
	dir := filepath.Dir(configPath)
	os.MkdirAll(dir, 0755)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("[CONFIG] Failed to marshal config: %v", err)
		return
	}

	if err := os.WriteFile(configPath, jsonData, 0644); err != nil {
		log.Printf("[CONFIG] Failed to write config file: %v", err)
	}
}
