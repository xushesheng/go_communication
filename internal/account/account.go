package account

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

const (
	RoleAdmin = "ADMIN"
	RoleUser  = "USER"
)

type AccountData struct {
	Username     string `json:"username"`
	PasswordHash string `json:"passwordHash"`
}

type AccountsData struct {
	Admin AccountData `json:"admin"`
	User  AccountData `json:"user"`
}

// Store 对应 Java 的 AccountStoreService：读 accounts.json 并校验账号。
// 注意：生产用 jBCrypt（$2a$ 哈希）。当前因无法下载 golang.org/x/crypto/bcrypt，
// 先用 SHA-256 占位；迁移时需替换为 bcrypt 以兼容既有 accounts.json。
type Store struct {
	mu   sync.Mutex
	path string
}

func NewStore(path string) *Store {
	s := &Store{path: path}
	s.ensureFile()
	return s
}

// Authenticate 校验用户名密码，返回角色（ADMIN/USER）或空串。
func (s *Store) Authenticate(username, password string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.load()
	if data.Admin.Username == username && verify(password, data.Admin.PasswordHash) {
		return RoleAdmin
	}
	if data.User.Username == username && verify(password, data.User.PasswordHash) {
		return RoleUser
	}
	return ""
}

// ChangePassword 校验原密码并修改指定角色的密码（对应 Java AccountStoreService.changePassword）。
func (s *Store) ChangePassword(role, currentPassword, newPassword string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.load()
	acc := accountByRole(&data, role)
	if acc == nil {
		return false
	}
	if !verify(currentPassword, acc.PasswordHash) {
		return false
	}
	acc.PasswordHash = hash(newPassword)
	return s.save(data)
}

// GetUsernameByRole 返回角色的用户名。
func (s *Store) GetUsernameByRole(role string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	data := s.load()
	if acc := accountByRole(&data, role); acc != nil {
		return acc.Username
	}
	return ""
}

// GetRoleDisplayName 返回角色的显示名。
func (s *Store) GetRoleDisplayName(role string) string {
	if role == RoleAdmin {
		return "管理员"
	}
	return "普通用户"
}

func accountByRole(data *AccountsData, role string) *AccountData {
	if role == RoleAdmin {
		return &data.Admin
	}
	if role == RoleUser {
		return &data.User
	}
	return nil
}

func (s *Store) save(data AccountsData) bool {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return false
	}
	return os.WriteFile(s.path, b, 0o644) == nil
}

func (s *Store) ensureFile() {
	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		os.MkdirAll(filepath.Dir(s.path), 0o755)
		data := AccountsData{
			Admin: AccountData{Username: "administer", PasswordHash: hash("administer")},
			User:  AccountData{Username: "admin", PasswordHash: hash("admin")},
		}
		if b, err := json.MarshalIndent(data, "", "  "); err == nil {
			os.WriteFile(s.path, b, 0o644)
		}
	}
}

func (s *Store) load() AccountsData {
	var data AccountsData
	b, err := os.ReadFile(s.path)
	if err != nil {
		return data
	}
	json.Unmarshal(b, &data)
	return data
}

func hash(pw string) string {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	if err != nil {
		return ""
	}
	return string(b)
}

func verify(pw, hashStr string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashStr), []byte(pw)) == nil
}
