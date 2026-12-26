package store

import (
	"strconv"
	"sync"
	"time"
)

// SnrReport 两节点间信噪比上报（0x50）的数据载体（Java dto_udp.SnrReport）。
type SnrReport struct {
	NodeA     int   `json:"nodeA"`
	NodeB     int   `json:"nodeB"`
	SnrAB     int   `json:"snrAB"`
	SnrBA     int   `json:"snrBA"`
	UpdatedAt int64 `json:"updatedAt"`
}

// SnrReportStore 信噪比上报缓存（Java SnrReportStore）。
// key 用 min-max 归一化，不落盘、不设过期，进程内内存，重启即空。
type SnrReportStore struct {
	mu    sync.Mutex
	store map[string]SnrReport
}

func NewSnrReportStore() *SnrReportStore {
	return &SnrReportStore{store: map[string]SnrReport{}}
}

func (s *SnrReportStore) Put(nodeA, nodeB, snrAB, snrBA int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store[snrKey(nodeA, nodeB)] = SnrReport{NodeA: nodeA, NodeB: nodeB, SnrAB: snrAB, SnrBA: snrBA, UpdatedAt: time.Now().UnixMilli()}
}

func (s *SnrReportStore) Get(nodeA, nodeB int) (SnrReport, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.store[snrKey(nodeA, nodeB)]
	return r, ok
}

func (s *SnrReportStore) Snapshot() map[string]SnrReport {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]SnrReport, len(s.store))
	for k, v := range s.store {
		out[k] = v
	}
	return out
}

func (s *SnrReportStore) Size() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.store)
}

func (s *SnrReportStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.store = map[string]SnrReport{}
}

func snrKey(nodeA, nodeB int) string {
	if nodeA < nodeB {
		return strconv.Itoa(nodeA) + "-" + strconv.Itoa(nodeB)
	}
	return strconv.Itoa(nodeB) + "-" + strconv.Itoa(nodeA)
}
