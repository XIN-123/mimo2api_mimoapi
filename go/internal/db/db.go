package db

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"mimo-proxy/internal/config"
)

var (
	DATA_DIR string
	LOGS_DIR string
)

// InitDb 初始化数据库（JSON 存储）
func InitDb() {
	execPath, _ := os.Executable()
	execDir := filepath.Dir(execPath)
	
	DATA_DIR = filepath.Join(execDir, "data")
	LOGS_DIR = filepath.Join(execDir, "logs")
	
	os.MkdirAll(DATA_DIR, 0755)
	os.MkdirAll(LOGS_DIR, 0755)
	
	log.Printf("[DB] JSON storage initialized at %s", DATA_DIR)
	
	// Reset all accounts active_requests to 0
	accountData := loadAccountData()
	for i := range accountData.Accounts {
		accountData.Accounts[i].ActiveRequests = 0
	}
	saveAccountData(accountData)
	log.Printf("[DB] Reset all accounts active_requests to 0")
}

// AccountData JSON 账户数据结构
type AccountData struct {
	Accounts []config.AccountRecord `json:"accounts"`
}

func getAccountPath() string {
	return filepath.Join(DATA_DIR, "account.json")
}

func loadAccountData() AccountData {
	data, err := os.ReadFile(getAccountPath())
	if err != nil {
		return AccountData{Accounts: []config.AccountRecord{}}
	}
	
	var accountData AccountData
	if err := json.Unmarshal(data, &accountData); err != nil {
		return AccountData{Accounts: []config.AccountRecord{}}
	}
	
	return accountData
}

func saveAccountData(data AccountData) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("[DB] Failed to marshal account data: %v", err)
		return
	}
	
	if err := os.WriteFile(getAccountPath(), jsonData, 0644); err != nil {
		log.Printf("[DB] Failed to write account file: %v", err)
	}
}

// CreateAccount 创建账户
func CreateAccount(alias *string, serviceToken, userID, phToken string) (string, string) {
	id := uuid.New().String()
	apiKey := "sk-" + uuid.New().String()[0:32]
	
	accountData := loadAccountData()
	newAccount := config.AccountRecord{
		ID:             id,
		Alias:          alias,
		ServiceToken:   serviceToken,
		UserID:         userID,
		PhToken:        phToken,
		ApiKey:         apiKey,
		IsActive:       1,
		ActiveRequests: 0,
		RequestCount:   0,
		CreatedAt:      time.Now().Format(time.RFC3339),
	}
	
	accountData.Accounts = append(accountData.Accounts, newAccount)
	saveAccountData(accountData)
	
	return id, apiKey
}

// ListAccounts 列出所有账户
func ListAccounts() []config.AccountRecord {
	accountData := loadAccountData()
	accounts := accountData.Accounts
	
	// 按创建时间倒序排序
	for i := 0; i < len(accounts)-1; i++ {
		for j := i + 1; j < len(accounts); j++ {
			if accounts[i].CreatedAt < accounts[j].CreatedAt {
				accounts[i], accounts[j] = accounts[j], accounts[i]
			}
		}
	}
	
	return accounts
}

// GetAccountByID 根据 ID 获取账户
func GetAccountByID(id string) *config.AccountRecord {
	accountData := loadAccountData()
	for _, acc := range accountData.Accounts {
		if acc.ID == id {
			return &acc
		}
	}
	return nil
}

// GetAccountByAPIKey 根据 API Key 获取账户
func GetAccountByAPIKey(apiKey string) *config.AccountRecord {
	accountData := loadAccountData()
	for _, acc := range accountData.Accounts {
		if acc.ApiKey == apiKey && acc.IsActive == 1 {
			return &acc
		}
	}
	return nil
}

// GetLeastBusyAccount 获取最空闲的账户
func GetLeastBusyAccount() *config.AccountRecord {
	accountData := loadAccountData()
	var leastBusy *config.AccountRecord
	
	for i := range accountData.Accounts {
		acc := &accountData.Accounts[i]
		if acc.IsActive == 1 {
			if leastBusy == nil || acc.ActiveRequests < leastBusy.ActiveRequests {
				leastBusy = acc
			}
		}
	}
	
	return leastBusy
}

// AcquireAccount 原子性获取账号并增加并发计数
func AcquireAccount(maxConcurrent int) *config.AccountRecord {
	accountData := loadAccountData()
	
	var best *config.AccountRecord
	bestIdx := -1
	
	for i := range accountData.Accounts {
		acc := &accountData.Accounts[i]
		if acc.IsActive == 1 && acc.ActiveRequests < maxConcurrent {
			if best == nil || acc.ActiveRequests < best.ActiveRequests || 
				(acc.ActiveRequests == best.ActiveRequests && acc.RequestCount < best.RequestCount) {
				best = acc
				bestIdx = i
			}
		}
	}
	
	if best == nil {
		return nil
	}
	
	accountData.Accounts[bestIdx].ActiveRequests++
	accountData.Accounts[bestIdx].RequestCount++
	saveAccountData(accountData)
	
	// 返回副本
	result := accountData.Accounts[bestIdx]
	return &result
}

// DecrementActive 减少活跃请求数
func DecrementActive(id string) {
	accountData := loadAccountData()
	for i := range accountData.Accounts {
		if accountData.Accounts[i].ID == id {
			if accountData.Accounts[i].ActiveRequests > 0 {
				accountData.Accounts[i].ActiveRequests--
			}
			saveAccountData(accountData)
			return
		}
	}
}

// UpdateAccount 更新账户信息
func UpdateAccount(id string, alias *string, isActive *int) {
	accountData := loadAccountData()
	for i := range accountData.Accounts {
		if accountData.Accounts[i].ID == id {
			if alias != nil {
				accountData.Accounts[i].Alias = alias
			}
			if isActive != nil {
				accountData.Accounts[i].IsActive = *isActive
			}
			saveAccountData(accountData)
			return
		}
	}
}

// DeleteAccount 删除账户
func DeleteAccount(id string) {
	accountData := loadAccountData()
	newAccounts := []config.AccountRecord{}
	for _, acc := range accountData.Accounts {
		if acc.ID != id {
			newAccounts = append(newAccounts, acc)
		}
	}
	accountData.Accounts = newAccounts
	saveAccountData(accountData)
}

// MarkAccountInactive 标记账户为不活跃
func MarkAccountInactive(id string) {
	accountData := loadAccountData()
	for i := range accountData.Accounts {
		if accountData.Accounts[i].ID == id {
			accountData.Accounts[i].IsActive = 0
			saveAccountData(accountData)
			return
		}
	}
}
