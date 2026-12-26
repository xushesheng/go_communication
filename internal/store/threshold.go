package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"
)

// ThresholdConfig 对应 data/threshold.json 整体结构（Java ThresholdConfig）。
type ThresholdConfig struct {
	Version int               `json:"version"`
	Modules []ModuleThreshold `json:"modules"`
	Snr     *SnrThreshold     `json:"snr"`
}

// FindByKey 按模块 key 取阈值，不存在返回 nil。
func (c *ThresholdConfig) FindByKey(key string) *ModuleThreshold {
	for i := range c.Modules {
		if c.Modules[i].Key == key {
			return &c.Modules[i]
		}
	}
	return nil
}

// ModuleThreshold 单个模块的温/压/流上下限（Java ModuleThreshold）。
type ModuleThreshold struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Temperature Range  `json:"temperature"`
	Voltage     Range  `json:"voltage"`
	Current     Range  `json:"current"`
}

// Range 单个指标的上下限区间，min/max 可为空表示不限（Java ModuleThreshold.Range）。
type Range struct {
	Enabled bool     `json:"enabled"`
	Min     *float64 `json:"min"`
	Max     *float64 `json:"max"`
	Unit    string   `json:"unit"`
}

// IsOutOfRange 判定数值是否越限；未启用或数值为空（页面显示 "--"）时不告警。
func (r Range) IsOutOfRange(value *float64) bool {
	if !r.Enabled || value == nil {
		return false
	}
	if r.Min != nil && *value < *r.Min {
		return true
	}
	return r.Max != nil && *value > *r.Max
}

// Describe 区间描述，用于单元格 title 提示，形如「-20 ~ 70 ℃」。
func (r Range) Describe() string {
	if !r.Enabled {
		return "未启用"
	}
	lower := "不限"
	if r.Min != nil {
		lower = formatNumber(*r.Min)
	}
	upper := "不限"
	if r.Max != nil {
		upper = formatNumber(*r.Max)
	}
	suffix := ""
	if r.Unit != "" {
		suffix = " " + r.Unit
	}
	return lower + " ~ " + upper + suffix
}

func formatNumber(v float64) string {
	if v == float64(int64(v)) {
		return strconv.FormatInt(int64(v), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// SnrThreshold 链路质量（信噪比）阈值（Java SnrThreshold）。
type SnrThreshold struct {
	GoodDb *int   `json:"goodDb"`
	WarnDb *int   `json:"warnDb"`
	Unit   string `json:"unit"`
}

// ResolveGoodDb 良好下限，未配置回落到内置 20dB。
func (s *SnrThreshold) ResolveGoodDb() int {
	if s == nil || s.GoodDb == nil {
		return 20
	}
	return *s.GoodDb
}

// ResolveWarnDb 一般下限，未配置回落到 10dB；配得比 goodDb 还高会被压到 goodDb。
func (s *SnrThreshold) ResolveWarnDb() int {
	if s == nil || s.WarnDb == nil {
		return 10
	}
	if *s.WarnDb > s.ResolveGoodDb() {
		return s.ResolveGoodDb()
	}
	return *s.WarnDb
}

// ThresholdConfigStore 对应 Java ThresholdConfigStore：data/threshold.json 的持久化与读取。
type ThresholdConfigStore struct {
	mu     sync.Mutex
	path   string
	config ThresholdConfig
}

func NewThresholdConfigStore(dataDir string) *ThresholdConfigStore {
	s := &ThresholdConfigStore{path: filepath.Join(dataDir, "threshold.json")}
	s.init()
	return s
}

func (s *ThresholdConfigStore) init() {
	if _, err := os.Stat(s.path); os.IsNotExist(err) {
		os.MkdirAll(filepath.Dir(s.path), 0o755)
		s.write(defaultThresholdConfig())
		return
	}
	s.reload()
}

func (s *ThresholdConfigStore) reload() {
	var c ThresholdConfig
	if b, err := os.ReadFile(s.path); err == nil {
		json.Unmarshal(b, &c)
	}
	// 老配置缺 snr 段，内存补齐；损坏或空模块时回退默认，避免页面渲染失败
	if c.Snr == nil {
		snr := defaultSnrThreshold()
		c.Snr = &snr
	}
	if len(c.Modules) == 0 {
		c = defaultThresholdConfig()
	}
	s.config = c
}

// Config 当前生效的阈值配置（读文件热重载）。
func (s *ThresholdConfigStore) Config() ThresholdConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reload()
	return s.config
}

// Module 按模块 key 取阈值，未配置返回 nil。
func (s *ThresholdConfigStore) Module(key string) *ModuleThreshold {
	cfg := s.Config()
	return cfg.FindByKey(key)
}

// Snr 取当前链路质量阈值，缺失回退默认段。
func (s *ThresholdConfigStore) Snr() SnrThreshold {
	cfg := s.Config()
	if cfg.Snr == nil {
		return defaultSnrThreshold()
	}
	return *cfg.Snr
}

func (s *ThresholdConfigStore) write(c ThresholdConfig) {
	b, _ := json.MarshalIndent(c, "", "  ")
	os.WriteFile(s.path, b, 0o644)
	s.config = c
}

func defaultThresholdConfig() ThresholdConfig {
	snr := defaultSnrThreshold()
	return ThresholdConfig{
		Version: 1,
		Modules: []ModuleThreshold{
			defaultModuleThreshold("channel", "信道模块"),
			defaultModuleThreshold("rf", "射频模块"),
			defaultModuleThreshold("based", "基带模块"),
			defaultModuleThreshold("power1", "功放1"),
			defaultModuleThreshold("power2", "功放2"),
			defaultModuleThreshold("powerModule", "电源模块"),
		},
		Snr: &snr,
	}
}

func defaultModuleThreshold(key, name string) ModuleThreshold {
	return ModuleThreshold{
		Key:  key,
		Name: name,
		Temperature: Range{Enabled: true, Min: floatPtr(-20), Max: floatPtr(70), Unit: "℃"},
		Voltage:     Range{Enabled: true, Min: floatPtr(10), Max: floatPtr(30), Unit: "V"},
		Current:     Range{Enabled: true, Min: floatPtr(5), Max: floatPtr(150), Unit: "mA"},
	}
}

func defaultSnrThreshold() SnrThreshold {
	g, w := 20, 10
	return SnrThreshold{GoodDb: &g, WarnDb: &w, Unit: "dB"}
}

func floatPtr(v float64) *float64 { return &v }
