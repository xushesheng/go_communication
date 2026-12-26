package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

// ackSettingDefaults 保存 ACK 专属工作参数字段及其缺失时的默认值。
// 工作查询上报不得覆盖这些字段；键集合同时也是上报写入时的保护名单。
// 网络参数（0x0D）也由 ACK 写入，但允许工作查询上报覆盖，因此不在保护名单中。
var ackSettingDefaults = map[string]float64{
	"siteAttribute":   1,
	"bandwidthSet":    0,
	"powerSet":        3,
	"encryption":      0,
	"workMode":        0,
	"fixedFrequency":  1136,
	"adaHopMinFre":    1136,
	"adaHopMaxFre":    1392,
	"allSlient":       1,
	"minFreThreshold": 1136,
	"maxFreThreshold": 1944,
	"notAdaHopFre":    0,
	"comNetName":      0,
	"modulation":      0,
}

// newAckSettingValues 返回只含 ACK 专属工作参数默认值的新记录。
func newAckSettingValues() map[string]interface{} {
	values := make(map[string]interface{}, len(ackSettingDefaults))
	for key, defaultValue := range ackSettingDefaults {
		values[key] = defaultValue
	}
	return values
}

// WorkParamStore 对应 Java 的 WorkParamStore：读/写 workparam.json（JobDevice 列表）。
// 当前用松散 map 读取，保留所有 JSON 字段（含 nodeConnect1..128）；后续阶段再固化为带 JSON tag 的结构体。
type WorkParamStore struct {
	mu   sync.Mutex
	path string
}

func NewWorkParamStore(dataDir string) *WorkParamStore {
	return &WorkParamStore{path: filepath.Join(dataDir, "workparam.json")}
}

// LoadAll 读取全部工作参数（松散 JSON）。
func (s *WorkParamStore) LoadAll() ([]map[string]interface{}, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadAllLocked()
}

// loadAllLocked 在已持有 s.mu 时读取全部工作参数。
func (s *WorkParamStore) loadAllLocked() ([]map[string]interface{}, error) {
	b, err := os.ReadFile(s.path)
	if err != nil {
		return nil, err
	}
	var list []map[string]interface{}
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// Save 覆盖写（松散 JSON）。
func (s *WorkParamStore) Save(list []map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked(list)
}

// saveLocked 在已持有 s.mu 时覆盖写（松散 JSON）。
func (s *WorkParamStore) saveLocked(list []map[string]interface{}) error {
	os.MkdirAll(filepath.Dir(s.path), 0o755)
	b, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}

// EnsureExists 在应用启动时确保工作参数文件存在。
// 文件不存在或没有记录时创建一条仅含 ACK 专属字段默认值的记录；
// 已有有效记录不修改，非法 JSON 或其他读写错误不覆盖原文件。
func (s *WorkParamStore) EnsureExists() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.loadAllLocked()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err == nil && len(list) > 0 {
		return nil
	}
	return s.saveLocked([]map[string]interface{}{newAckSettingValues()})
}

// SaveReportPreservingSettings 保存工作查询上报。
// 非 ACK 专属字段用上报值更新首条记录；ACK 专属字段只保留旧值，缺失时补默认值，
// 绝不采用上报值。同时保留首条记录的其他字段和其他设备记录。
// 文件不存在、列表为空或没有记录时初始化一条记录；其他读取或解析错误不覆盖原文件。
func (s *WorkParamStore) SaveReportPreservingSettings(report map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	list, err := s.loadAllLocked()
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if len(list) == 0 {
		list = []map[string]interface{}{newAckSettingValues()}
	}
	if list[0] == nil {
		list[0] = newAckSettingValues()
	}
	target := list[0]

	for key, defaultValue := range ackSettingDefaults {
		if _, exists := target[key]; !exists {
			target[key] = defaultValue
		}
	}
	for key, value := range report {
		if _, protected := ackSettingDefaults[key]; protected {
			continue
		}
		target[key] = value
	}
	return s.saveLocked(list)
}

// ApplyAckSetting 把 ACK 确认的设置动作应用到首条设备并写回 workparam.json（Java applyAckSetting）。
func (s *WorkParamStore) ApplyAckSetting(applier func(d map[string]interface{})) {
	list, err := s.LoadAll()
	if err != nil || len(list) == 0 {
		return
	}
	applier(list[0])
	s.Save(list)
}
