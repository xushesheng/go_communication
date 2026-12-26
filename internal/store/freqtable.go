package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// FreqPoint 对应 Java 的 dto_udp.FreqPoint：频点编号 + 频率(MHz)。
type FreqPoint struct {
	PointID   int `json:"pointId"`
	Frequency int `json:"frequency"`
}

// FreqTable 对应 Java 的 dto_udp.FreqTable：频表台账。
type FreqTable struct {
	TableID    int         `json:"tableId"`
	PointCount int         `json:"pointCount"`
	Points     []FreqPoint `json:"points"`
}

// FreqTableStore 对应 Java 的 FreqTableStore：data/freqtable.json 的增删查。
type FreqTableStore struct {
	mu     sync.Mutex
	path   string
	tables []FreqTable
}

func NewFreqTableStore(dataDir string) *FreqTableStore {
	s := &FreqTableStore{path: filepath.Join(dataDir, "freqtable.json")}
	s.init()
	return s
}

func (s *FreqTableStore) init() {
	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		os.MkdirAll(filepath.Dir(s.path), 0o755)
		s.write([]FreqTable{})
		return
	}
	s.reload()
}

func (s *FreqTableStore) reload() {
	var tables []FreqTable
	if b, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(b, &tables)
	}
	if tables == nil {
		tables = []FreqTable{}
	}
	s.tables = tables
}

func (s *FreqTableStore) List() []FreqTable {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reload()
	return append([]FreqTable{}, s.tables...)
}

func (s *FreqTableStore) GetByTableId(tableId int) *FreqTable {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reload()
	for i := range s.tables {
		if s.tables[i].TableID == tableId {
			return &s.tables[i]
		}
	}
	return nil
}

func (s *FreqTableStore) Contains(tableId int) bool {
	return s.GetByTableId(tableId) != nil
}

func (s *FreqTableStore) Save(table FreqTable) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reload()
	copyT := append([]FreqTable{}, s.tables...)
	found := false
	for i := range copyT {
		if copyT[i].TableID == table.TableID {
			copyT[i] = table
			found = true
			break
		}
	}
	if !found {
		copyT = append(copyT, table)
	}
	for i := range copyT {
		copyT[i].PointCount = len(copyT[i].Points)
	}
	s.write(copyT)
}

func (s *FreqTableStore) Delete(tableId int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reload()
	var remaining []FreqTable
	for _, t := range s.tables {
		if t.TableID != tableId {
			remaining = append(remaining, t)
		}
	}
	sort.Slice(remaining, func(i, j int) bool { return remaining[i].TableID < remaining[j].TableID })
	for i := range remaining {
		remaining[i].TableID = i + 1
	}
	s.write(remaining)
}

func (s *FreqTableStore) write(tables []FreqTable) {
	b, _ := json.MarshalIndent(tables, "", "  ")
	os.WriteFile(s.path, b, 0o644)
	s.tables = tables
}
