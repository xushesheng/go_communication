package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPowerCalibrationStoreCreatesDefaultFileAtStartup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "powercalibration.json")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("测试前不应存在功放校准文件: %v", err)
	}

	s := NewPowerCalibrationStore(dir)

	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("启动时文件不存在应生成 powercalibration.json: %v", err)
	}
	var points []PowerCalibrationPoint
	if err := json.Unmarshal(b, &points); err != nil {
		t.Fatalf("生成的 powercalibration.json 不是合法 JSON: %v", err)
	}
	want := DefaultPowerCalibrationPoints()
	if !reflect.DeepEqual(points, want) {
		t.Fatalf("新文件的默认记录不符:\n got=%+v\nwant=%+v", points, want)
	}
	if len(points) != PowerCalibrationPointCount {
		t.Fatalf("应包含 17 个频点，实际为 %d", len(points))
	}
	for i, point := range points {
		if point.Frequency != 470+20*i {
			t.Errorf("第 %d 个频点应为 %d MHz，实际为 %d", i, 470+20*i, point.Frequency)
		}
		if point.Power1Attenuation != 0 || point.Power2Attenuation != 0 {
			t.Errorf("新文件频点 %d MHz 的两路衰减应为 0，实际为 %d/%d",
				point.Frequency, point.Power1Attenuation, point.Power2Attenuation)
		}
	}
	if got := s.All(); !reflect.DeepEqual(got, want) {
		t.Errorf("内存默认值不符: got=%+v want=%+v", got, want)
	}
}

func TestPowerCalibrationStoreLoadsExistingFileAndNormalizesFrequencyOrder(t *testing.T) {
	dir := t.TempDir()
	expected := DefaultPowerCalibrationPoints()
	for i := range expected {
		expected[i].Power1Attenuation = i - 8
		expected[i].Power2Attenuation = 16 - i
	}
	unsorted := append([]PowerCalibrationPoint{}, expected...)
	for left, right := 0, len(unsorted)-1; left < right; left, right = left+1, right-1 {
		unsorted[left], unsorted[right] = unsorted[right], unsorted[left]
	}
	b, err := json.MarshalIndent(unsorted, "", "  ")
	if err != nil {
		t.Fatalf("序列化测试数据失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "powercalibration.json"), b, 0o644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}

	s := NewPowerCalibrationStore(dir)

	if got := s.All(); !reflect.DeepEqual(got, expected) {
		t.Fatalf("启动应从已有文件读取并按协议频率顺序返回:\n got=%+v\nwant=%+v", got, expected)
	}
}

func TestPowerCalibrationStoreSavePersistsAndReloads(t *testing.T) {
	dir := t.TempDir()
	s := NewPowerCalibrationStore(dir)
	points := s.All()
	for i := range points {
		points[i].Power1Attenuation = i%3 - 1
		points[i].Power2Attenuation = 64 - i
	}
	if err := s.Save(points); err != nil {
		t.Fatalf("保存合法功放校准值失败: %v", err)
	}
	if got := s.All(); !reflect.DeepEqual(got, points) {
		t.Fatalf("保存成功后内存中的值应更新:\n got=%+v\nwant=%+v", got, points)
	}
	reloaded := NewPowerCalibrationStore(dir)
	if got := reloaded.All(); !reflect.DeepEqual(got, points) {
		t.Fatalf("重新从 JSON 加载的值应与保存值一致:\n got=%+v\nwant=%+v", got, points)
	}
}

func TestPowerCalibrationStoreRejectsInvalidSaveWithoutChangingFileOrMemory(t *testing.T) {
	dir := t.TempDir()
	s := NewPowerCalibrationStore(dir)
	path := filepath.Join(dir, "powercalibration.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取初始文件失败: %v", err)
	}

	invalid := s.All()
	invalid[16].Power2Attenuation = 65
	if err := s.Save(invalid); err == nil {
		t.Fatal("衰减系数 65 超出范围，保存应失败")
	}
	if got := s.All(); !reflect.DeepEqual(got, DefaultPowerCalibrationPoints()) {
		t.Errorf("保存失败不应更新内存中的当前值: got=%+v", got)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取失败后的文件失败: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("保存失败不应覆盖原文件:\n got=%s\nwant=%s", after, before)
	}
}

func TestPowerCalibrationStoreDoesNotOverwriteInvalidExistingFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "powercalibration.json")
	const invalid = "{invalid-json"
	if err := os.WriteFile(path, []byte(invalid), 0o644); err != nil {
		t.Fatalf("写入非法测试文件失败: %v", err)
	}

	s := NewPowerCalibrationStore(dir)

	if got := s.All(); !reflect.DeepEqual(got, DefaultPowerCalibrationPoints()) {
		t.Errorf("非法文件存在时内存应暂用全 0 默认值: got=%+v", got)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读取原文件失败: %v", err)
	}
	if string(got) != invalid {
		t.Errorf("已存在但非法的文件不应在启动时被覆盖: got=%q want=%q", got, invalid)
	}
}

func TestNormalizePowerCalibrationPointsValidatesFixedFrequencySet(t *testing.T) {
	valid := DefaultPowerCalibrationPoints()
	if _, err := NormalizePowerCalibrationPoints(valid); err != nil {
		t.Fatalf("默认 17 个频点应通过校验: %v", err)
	}
	tests := []struct {
		name   string
		mutate func([]PowerCalibrationPoint) []PowerCalibrationPoint
	}{
		{name: "数量不足", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint { return p[:16] }},
		{name: "数量过多", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			return append(p, PowerCalibrationPoint{Frequency: 810})
		}},
		{name: "重复频点", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[16].Frequency = p[0].Frequency
			return p
		}},
		{name: "未知频点", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[0].Frequency = 480
			return p
		}},
		{name: "缺少一个中间频点", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[5].Frequency = 580
			return p
		}},
		{name: "功放1低于下限", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[0].Power1Attenuation = -65
			return p
		}},
		{name: "功放1高于上限", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[16].Power1Attenuation = 65
			return p
		}},
		{name: "功放2低于下限", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[0].Power2Attenuation = -65
			return p
		}},
		{name: "功放2高于上限", mutate: func(p []PowerCalibrationPoint) []PowerCalibrationPoint {
			p[16].Power2Attenuation = 65
			return p
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			points := DefaultPowerCalibrationPoints()
			if _, err := NormalizePowerCalibrationPoints(tc.mutate(points)); err == nil {
				t.Error("非法频点集合或衰减值应被拒绝")
			}
		})
	}
}
