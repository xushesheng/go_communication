package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// LastSentFreqTableStore 非自适应跳频「最后下发频表」持久化（Java LastSentFreqTableStore）。
// 存一个标量 lastSentTableId，缺省 1。
type LastSentFreqTableStore struct {
	mu              sync.Mutex
	path            string
	lastSentTableId int
}

func NewLastSentFreqTableStore(dataDir string) *LastSentFreqTableStore {
	s := &LastSentFreqTableStore{path: filepath.Join(dataDir, "lastSentFreqTable.json"), lastSentTableId: 1}
	s.init()
	return s
}

func (s *LastSentFreqTableStore) init() {
	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		s.write()
		return
	}
	s.reload()
}

func (s *LastSentFreqTableStore) LastSentTableId() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSentTableId
}

func (s *LastSentFreqTableStore) SetLastSentTableId(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id < 0 || id > 99 {
		id = 1
	}
	s.lastSentTableId = id
	s.write()
}

func (s *LastSentFreqTableStore) write() {
	b, _ := json.MarshalIndent(map[string]int{"lastSentTableId": s.lastSentTableId}, "", "  ")
	os.WriteFile(s.path, b, 0o644)
}

func (s *LastSentFreqTableStore) reload() {
	var data map[string]int
	if b, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(b, &data)
	}
	id := data["lastSentTableId"]
	if id < 0 || id > 99 {
		id = 1
	}
	s.lastSentTableId = id
}
