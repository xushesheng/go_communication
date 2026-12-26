package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// BusinessPortStore 业务数据接收端口区间（主控侧 0x22）的回声持久化（Java BusinessPortStore）。
// 存储格式 { "start": 3408, "end": 3408 }，兼容旧版裸 int 单端口格式。
type BusinessPortStore struct {
	mu        sync.Mutex
	path      string
	startPort int
	endPort   int
}

func NewBusinessPortStore(dataDir string) *BusinessPortStore {
	s := &BusinessPortStore{path: filepath.Join(dataDir, "businessport.json"), startPort: 3408, endPort: 3408}
	s.init()
	return s
}

func (s *BusinessPortStore) init() {
	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		s.save(3408, 3408)
		return
	}
	s.reload()
}

func (s *BusinessPortStore) StartPort() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.startPort
}

func (s *BusinessPortStore) EndPort() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.endPort
}

func (s *BusinessPortStore) Save(start, end int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.save(start, end)
}

func (s *BusinessPortStore) save(start, end int) {
	b, _ := json.MarshalIndent(map[string]int{"start": start, "end": end}, "", "  ")
	os.WriteFile(s.path, b, 0o644)
	s.startPort = start
	s.endPort = end
}

func (s *BusinessPortStore) reload() {
	b, err := os.ReadFile(s.path)
	if err != nil {
		s.startPort, s.endPort = 3408, 3408
		return
	}
	var data map[string]int
	if err := json.Unmarshal(b, &data); err == nil {
		if start, ok := data["start"]; ok {
			if end, ok2 := data["end"]; ok2 {
				s.startPort, s.endPort = start, end
				return
			}
		}
	}
	var legacy int
	if err := json.Unmarshal(b, &legacy); err == nil {
		s.save(legacy, legacy)
		return
	}
	s.startPort, s.endPort = 3408, 3408
}
