package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

const (
	// PowerCalibrationPointCount 对应协议 5.17 的 17 个功放校准频点。
	PowerCalibrationPointCount = 17
	// MinPowerCalibrationAttenuation、MaxPowerCalibrationAttenuation 对应协议的 ±64 调节范围。
	MinPowerCalibrationAttenuation = -64
	MaxPowerCalibrationAttenuation = 64
)

// powerCalibrationFrequencies 是协议 5.17 规定的功放校准频率顺序。
var powerCalibrationFrequencies = [...]int{
	470, 490, 510, 530, 550, 570, 590,
	610, 630, 650, 670, 690, 710, 730, 750, 770, 790,
}

// PowerCalibrationPoint 是功放校准 JSON 中的一条频点记录。
type PowerCalibrationPoint struct {
	Frequency         int `json:"frequency"`
	Power1Attenuation int `json:"power1Attenuation"`
	Power2Attenuation int `json:"power2Attenuation"`
}

// PowerCalibrationStore 持久化 data/powercalibration.json，并在内存中保存最近一次 ACK 的值。
type PowerCalibrationStore struct {
	mu     sync.Mutex
	path   string
	points []PowerCalibrationPoint
}

// DefaultPowerCalibrationPoints 返回 17 个频点的默认记录，两路衰减系数均为 0。
func DefaultPowerCalibrationPoints() []PowerCalibrationPoint {
	points := make([]PowerCalibrationPoint, 0, len(powerCalibrationFrequencies))
	for _, frequency := range powerCalibrationFrequencies {
		points = append(points, PowerCalibrationPoint{
			Frequency:         frequency,
			Power1Attenuation: 0,
			Power2Attenuation: 0,
		})
	}
	return points
}

// NormalizePowerCalibrationPoints 校验 17 个协议频点及衰减范围，并按协议规定的频率顺序返回副本。
func NormalizePowerCalibrationPoints(points []PowerCalibrationPoint) ([]PowerCalibrationPoint, error) {
	if len(points) != PowerCalibrationPointCount {
		return nil, fmt.Errorf("功放校准必须包含%d个频点", PowerCalibrationPointCount)
	}
	indexByFrequency := make(map[int]int, len(powerCalibrationFrequencies))
	for i, frequency := range powerCalibrationFrequencies {
		indexByFrequency[frequency] = i
	}
	normalized := make([]PowerCalibrationPoint, PowerCalibrationPointCount)
	seen := make([]bool, PowerCalibrationPointCount)
	for _, point := range points {
		index, exists := indexByFrequency[point.Frequency]
		if !exists {
			return nil, fmt.Errorf("功放校准包含非法频点%d MHz", point.Frequency)
		}
		if seen[index] {
			return nil, fmt.Errorf("功放校准频点%d MHz重复", point.Frequency)
		}
		if point.Power1Attenuation < MinPowerCalibrationAttenuation || point.Power1Attenuation > MaxPowerCalibrationAttenuation {
			return nil, fmt.Errorf("频点%d MHz的功放1衰减系数必须在%d~%d之间",
				point.Frequency, MinPowerCalibrationAttenuation, MaxPowerCalibrationAttenuation)
		}
		if point.Power2Attenuation < MinPowerCalibrationAttenuation || point.Power2Attenuation > MaxPowerCalibrationAttenuation {
			return nil, fmt.Errorf("频点%d MHz的功放2衰减系数必须在%d~%d之间",
				point.Frequency, MinPowerCalibrationAttenuation, MaxPowerCalibrationAttenuation)
		}
		seen[index] = true
		normalized[index] = point
	}
	for i, exists := range seen {
		if !exists {
			return nil, fmt.Errorf("功放校准缺少频点%d MHz", powerCalibrationFrequencies[i])
		}
	}
	return normalized, nil
}

func NewPowerCalibrationStore(dataDir string) *PowerCalibrationStore {
	s := &PowerCalibrationStore{
		path:   filepath.Join(dataDir, "powercalibration.json"),
		points: DefaultPowerCalibrationPoints(),
	}
	s.init()
	return s
}

func (s *PowerCalibrationStore) init() {
	b, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		if err := s.writeLocked(s.points); err != nil {
			fmt.Printf("生成 powercalibration.json 失败: %v\n", err)
		}
		return
	}
	if err != nil {
		fmt.Printf("读取 powercalibration.json 失败，暂用默认值: %v\n", err)
		return
	}
	var points []PowerCalibrationPoint
	if err := json.Unmarshal(b, &points); err != nil {
		fmt.Printf("解析 powercalibration.json 失败，暂用默认值: %v\n", err)
		return
	}
	normalized, err := NormalizePowerCalibrationPoints(points)
	if err != nil {
		fmt.Printf("校验 powercalibration.json 失败，暂用默认值: %v\n", err)
		return
	}
	s.points = normalized
}

// All 返回当前已确认的 17 条功放校准记录副本。
func (s *PowerCalibrationStore) All() []PowerCalibrationPoint {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]PowerCalibrationPoint{}, s.points...)
}

// Save 校验并覆盖写 powercalibration.json；只有写盘成功后才更新内存中的当前值。
func (s *PowerCalibrationStore) Save(points []PowerCalibrationPoint) error {
	normalized, err := NormalizePowerCalibrationPoints(points)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.writeLocked(normalized); err != nil {
		return err
	}
	s.points = normalized
	return nil
}

func (s *PowerCalibrationStore) writeLocked(points []PowerCalibrationPoint) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(points, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}
