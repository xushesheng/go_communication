package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func testAckDefaults() map[string]float64 {
	return map[string]float64{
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
	}
}

func writeTestWorkParamFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("写入测试文件失败: %v", err)
	}
}

func loadTestWorkParamList(t *testing.T, store *WorkParamStore) []map[string]interface{} {
	t.Helper()
	list, err := store.LoadAll()
	if err != nil {
		t.Fatalf("读取 workparam.json 失败: %v", err)
	}
	return list
}

func TestSaveReportPreservingSettingsPreservesAckFields(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkParamStore(dir)
	oldFirst := map[string]interface{}{
		"siteAttribute":   float64(2),
		"bandwidthSet":    float64(2),
		"powerSet":        float64(1),
		"encryption":      float64(1),
		"workMode":        float64(3),
		"fixedFrequency":  float64(1234),
		"adaHopMinFre":    float64(1200),
		"adaHopMaxFre":    float64(1300),
		"allSlient":       float64(2),
		"minFreThreshold": float64(1200),
		"maxFreThreshold": float64(1300),
		"notAdaHopFre":    float64(3),
		"comNetName":      float64(18),
		"customSetting":   "keep-me",
	}
	oldSecond := map[string]interface{}{
		"siteAttribute": float64(2),
		"nodeType":      float64(2),
		"customSetting": "keep-second",
	}
	seed, err := json.Marshal([]map[string]interface{}{oldFirst, oldSecond})
	if err != nil {
		t.Fatalf("生成测试数据失败: %v", err)
	}
	writeTestWorkParamFile(t, store.path, string(seed))

	report := map[string]interface{}{
		"siteAttribute":   float64(1),
		"bandwidthSet":    float64(0),
		"powerSet":        float64(3),
		"encryption":      float64(0),
		"workMode":        float64(0),
		"fixedFrequency":  float64(1136),
		"adaHopMinFre":    float64(1136),
		"adaHopMaxFre":    float64(1392),
		"allSlient":       float64(1),
		"minFreThreshold": float64(1136),
		"maxFreThreshold": float64(1944),
		"notAdaHopFre":    float64(7),
		"comNetName":      float64(35),
		"nodeType":        float64(1),
		"hopRate":         float64(8192),
		"rfinfo":          float64(-2),
		"nodeConnect128":  float64(1),
	}
	if err := store.SaveReportPreservingSettings(report); err != nil {
		t.Fatalf("保存工作上报失败: %v", err)
	}

	list := loadTestWorkParamList(t, store)
	if len(list) != 2 {
		t.Fatalf("工作上报不应改变记录数量: got %d, want 2", len(list))
	}
	for key, want := range oldFirst {
		if got := list[0][key]; !reflect.DeepEqual(got, want) {
			t.Errorf("首条记录 %s 应保留旧值 %v，实际为 %v", key, want, got)
		}
	}
	for _, key := range []string{"nodeType", "hopRate", "rfinfo", "nodeConnect128"} {
		if got, want := list[0][key], report[key]; !reflect.DeepEqual(got, want) {
			t.Errorf("普通上报字段 %s 应为 %v，实际为 %v", key, want, got)
		}
	}
	if !reflect.DeepEqual(list[1], oldSecond) {
		t.Errorf("其他设备记录不应被修改: got %v, want %v", list[1], oldSecond)
	}
}

func TestSaveReportPreservingSettingsInitializesDefaults(t *testing.T) {
	cases := []struct {
		name    string
		content string
		write   bool
	}{
		{name: "文件不存在"},
		{name: "空数组", content: "[]", write: true},
		{name: "空记录", content: "[null]", write: true},
		{name: "空JSON", content: "null", write: true},
	}

	report := map[string]interface{}{
		"siteAttribute":   float64(2),
		"bandwidthSet":    float64(2),
		"powerSet":        float64(1),
		"encryption":      float64(1),
		"workMode":        float64(3),
		"fixedFrequency":  float64(1944),
		"adaHopMinFre":    float64(1944),
		"adaHopMaxFre":    float64(1944),
		"allSlient":       float64(2),
		"minFreThreshold": float64(1944),
		"maxFreThreshold": float64(1136),
		"notAdaHopFre":    float64(3),
		"comNetName":      float64(0x12),
		"nodeType":        float64(1),
		"hopRate":         float64(8192),
		"nodeConnect1":    float64(1),
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store := NewWorkParamStore(filepath.Join(dir, "nested"))
			if tc.write {
				if err := os.MkdirAll(filepath.Dir(store.path), 0o755); err != nil {
					t.Fatalf("创建测试目录失败: %v", err)
				}
				writeTestWorkParamFile(t, store.path, tc.content)
			}

			if err := store.SaveReportPreservingSettings(report); err != nil {
				t.Fatalf("保存工作上报失败: %v", err)
			}
			list := loadTestWorkParamList(t, store)
			if len(list) != 1 {
				t.Fatalf("应初始化一条记录: got %d, want 1", len(list))
			}
			for key, want := range testAckDefaults() {
				got, exists := list[0][key]
				if !exists {
					t.Errorf("缺少默认字段 %s", key)
					continue
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("%s 应使用默认值 %v，实际为 %v（不得采用上报值）", key, want, got)
				}
			}
			for _, key := range []string{"nodeType", "hopRate", "nodeConnect1"} {
				if got, want := list[0][key], report[key]; !reflect.DeepEqual(got, want) {
					t.Errorf("普通上报字段 %s 应为 %v，实际为 %v", key, want, got)
				}
			}
		})
	}
}

func TestSaveReportPreservingSettingsDefaultsOnlyForMissingKeys(t *testing.T) {
	dir := t.TempDir()
	store := NewWorkParamStore(dir)
	writeTestWorkParamFile(t, store.path, `[
		{"siteAttribute": 2, "powerSet": 1, "nodeType": 1, "customSetting": "keep-me"}
	]`)

	report := map[string]interface{}{
		"siteAttribute":   float64(1),
		"bandwidthSet":    float64(2),
		"powerSet":        float64(3),
		"encryption":      float64(1),
		"workMode":        float64(3),
		"fixedFrequency":  float64(1944),
		"adaHopMinFre":    float64(1944),
		"adaHopMaxFre":    float64(1944),
		"allSlient":       float64(2),
		"minFreThreshold": float64(1944),
		"maxFreThreshold": float64(1136),
		"notAdaHopFre":    float64(2),
		"comNetName":      float64(0x12),
		"nodeType":        float64(2),
		"channelInfo":     float64(1),
	}
	if err := store.SaveReportPreservingSettings(report); err != nil {
		t.Fatalf("保存工作上报失败: %v", err)
	}

	list := loadTestWorkParamList(t, store)
	if len(list) != 1 {
		t.Fatalf("应保留一条记录: got %d, want 1", len(list))
	}
	expected := testAckDefaults()
	expected["siteAttribute"] = 2
	expected["powerSet"] = 1
	for key, want := range expected {
		if got := list[0][key]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s 应为 %v，实际为 %v", key, want, got)
		}
	}
	if got := list[0]["nodeType"]; !reflect.DeepEqual(got, float64(2)) {
		t.Errorf("nodeType 应更新为上报值 2，实际为 %v", got)
	}
	if got := list[0]["channelInfo"]; !reflect.DeepEqual(got, float64(1)) {
		t.Errorf("channelInfo 应更新为上报值 1，实际为 %v", got)
	}
	if got := list[0]["customSetting"]; !reflect.DeepEqual(got, "keep-me") {
		t.Errorf("旧的非上报字段应保留，实际为 %v", got)
	}
}

func TestApplyAckSettingOverridesDefaults(t *testing.T) {
	store := NewWorkParamStore(t.TempDir())
	report := map[string]interface{}{
		"siteAttribute": float64(2),
		"powerSet":      float64(1),
		"nodeType":      float64(2),
	}
	if err := store.SaveReportPreservingSettings(report); err != nil {
		t.Fatalf("保存工作上报失败: %v", err)
	}

	store.ApplyAckSetting(func(d map[string]interface{}) {
		d["siteAttribute"] = float64(2)
		d["powerSet"] = float64(1)
	})

	list := loadTestWorkParamList(t, store)
	if got := list[0]["siteAttribute"]; !reflect.DeepEqual(got, float64(2)) {
		t.Errorf("ACK 后 siteAttribute 应为 2，实际为 %v", got)
	}
	if got := list[0]["powerSet"]; !reflect.DeepEqual(got, float64(1)) {
		t.Errorf("ACK 后 powerSet 应为 1，实际为 %v", got)
	}
	if got := list[0]["fixedFrequency"]; !reflect.DeepEqual(got, float64(1136)) {
		t.Errorf("未被 ACK 修改的 fixedFrequency 应保持默认值 1136，实际为 %v", got)
	}
	if got := list[0]["nodeType"]; !reflect.DeepEqual(got, float64(2)) {
		t.Errorf("ACK 不应影响普通上报字段 nodeType，实际为 %v", got)
	}
}

func TestSaveReportPreservingSettingsDoesNotOverwriteInvalidFile(t *testing.T) {
	store := NewWorkParamStore(t.TempDir())
	const invalid = "{invalid-json"
	writeTestWorkParamFile(t, store.path, invalid)

	if err := store.SaveReportPreservingSettings(map[string]interface{}{"nodeType": float64(2)}); err == nil {
		t.Fatal("原文件 JSON 非法时应返回错误")
	}
	got, err := os.ReadFile(store.path)
	if err != nil {
		t.Fatalf("读取原文件失败: %v", err)
	}
	if string(got) != invalid {
		t.Errorf("解析失败时不应覆盖原文件: got %q, want %q", got, invalid)
	}
}

func TestEnsureExistsCreatesDefaultsAtStartup(t *testing.T) {
	store := NewWorkParamStore(filepath.Join(t.TempDir(), "data"))
	if err := store.EnsureExists(); err != nil {
		t.Fatalf("启动初始化 workparam.json 失败: %v", err)
	}

	list := loadTestWorkParamList(t, store)
	if len(list) != 1 {
		t.Fatalf("启动初始化应生成一条记录: got %d, want 1", len(list))
	}
	defaults := testAckDefaults()
	if len(list[0]) != len(defaults) {
		t.Errorf("初始记录应只含 %d 个默认字段，实际有 %d 个字段", len(defaults), len(list[0]))
	}
	for key, want := range defaults {
		if got, exists := list[0][key]; !exists || !reflect.DeepEqual(got, want) {
			t.Errorf("%s 的初始值应为 %v，实际为 %v（存在=%v）", key, want, got, exists)
		}
	}

	// 启动初始化后无需等待工作上报，首次 ACK 即可落盘。
	store.ApplyAckSetting(func(d map[string]interface{}) {
		d["siteAttribute"] = float64(2)
		d["powerSet"] = float64(1)
	})
	if err := store.EnsureExists(); err != nil {
		t.Fatalf("已有记录时再次初始化失败: %v", err)
	}

	list = loadTestWorkParamList(t, store)
	if got := list[0]["siteAttribute"]; !reflect.DeepEqual(got, float64(2)) {
		t.Errorf("ACK 后 siteAttribute 应为 2，实际为 %v", got)
	}
	if got := list[0]["powerSet"]; !reflect.DeepEqual(got, float64(1)) {
		t.Errorf("ACK 后 powerSet 应为 1，实际为 %v", got)
	}
	if got := list[0]["fixedFrequency"]; !reflect.DeepEqual(got, float64(1136)) {
		t.Errorf("再次启动初始化不应重置已有记录，fixedFrequency 实际为 %v", got)
	}
}

func TestEnsureExistsHandlesExistingFile(t *testing.T) {
	t.Run("已有有效记录不覆盖", func(t *testing.T) {
		store := NewWorkParamStore(t.TempDir())
		const existing = `[{"siteAttribute":2,"powerSet":1,"customSetting":"keep-me"}]`
		writeTestWorkParamFile(t, store.path, existing)

		if err := store.EnsureExists(); err != nil {
			t.Fatalf("已有记录时启动初始化失败: %v", err)
		}
		got, err := os.ReadFile(store.path)
		if err != nil {
			t.Fatalf("读取原文件失败: %v", err)
		}
		if string(got) != existing {
			t.Errorf("已有有效记录时不应改写原文件: got %q, want %q", got, existing)
		}
	})

	for _, tc := range []struct {
		name    string
		content string
	}{
		{name: "空数组", content: "[]"},
		{name: "空JSON", content: "null"},
	} {
		t.Run(tc.name+"初始化为默认记录", func(t *testing.T) {
			store := NewWorkParamStore(t.TempDir())
			writeTestWorkParamFile(t, store.path, tc.content)

			if err := store.EnsureExists(); err != nil {
				t.Fatalf("空记录初始化失败: %v", err)
			}
			list := loadTestWorkParamList(t, store)
			if len(list) != 1 {
				t.Fatalf("应初始化一条记录: got %d, want 1", len(list))
			}
			for key, want := range testAckDefaults() {
				if got := list[0][key]; !reflect.DeepEqual(got, want) {
					t.Errorf("%s 的初始值应为 %v，实际为 %v", key, want, got)
				}
			}
		})
	}

	t.Run("非法JSON不覆盖", func(t *testing.T) {
		store := NewWorkParamStore(t.TempDir())
		const invalid = "{invalid-json"
		writeTestWorkParamFile(t, store.path, invalid)

		if err := store.EnsureExists(); err == nil {
			t.Fatal("原文件 JSON 非法时应返回错误")
		}
		got, err := os.ReadFile(store.path)
		if err != nil {
			t.Fatalf("读取原文件失败: %v", err)
		}
		if string(got) != invalid {
			t.Errorf("解析失败时不应覆盖原文件: got %q, want %q", got, invalid)
		}
	})
}

func TestSaveReportOverridesAckWrittenNetworkSettings(t *testing.T) {
	store := NewWorkParamStore(t.TempDir())
	if err := store.EnsureExists(); err != nil {
		t.Fatalf("初始化 workparam.json 失败: %v", err)
	}

	// 模拟网络参数配置（0x0D）收到 ACK 后写入的 14 个字段。
	store.ApplyAckSetting(func(d map[string]interface{}) {
		d["nodeName"] = float64(0x12)
		d["nodeType"] = float64(1)
		for key, value := range map[string]float64{
			"ip_B1": -64, "ip_B2": -88, "ip_B3": 1, "ip_B4": 50,
			"ym_B1": -1, "ym_B2": -1, "ym_B3": -1, "ym_B4": 0,
			"wg_B1": -64, "wg_B2": -88, "wg_B3": 1, "wg_B4": 1,
		} {
			d[key] = value
		}
		d["siteAttribute"] = float64(2)
		d["powerSet"] = float64(1)
	})

	// 随后的工作查询上报应能覆盖全部网络参数，但不能覆盖 ACK 专属字段。
	report := map[string]interface{}{
		"nodeName":      float64(0x07),
		"nodeType":      float64(2),
		"siteAttribute": float64(1),
		"powerSet":      float64(3),
		"ip_B1":         float64(-1), "ip_B2": float64(-1), "ip_B3": float64(-1), "ip_B4": float64(-2),
		"ym_B1": float64(-1), "ym_B2": float64(-1), "ym_B3": float64(0), "ym_B4": float64(0),
		"wg_B1": float64(-1), "wg_B2": float64(-1), "wg_B3": float64(-1), "wg_B4": float64(-1),
	}
	if err := store.SaveReportPreservingSettings(report); err != nil {
		t.Fatalf("保存工作查询上报失败: %v", err)
	}

	list := loadTestWorkParamList(t, store)
	for _, key := range []string{
		"nodeName", "nodeType",
		"ip_B1", "ip_B2", "ip_B3", "ip_B4",
		"ym_B1", "ym_B2", "ym_B3", "ym_B4",
		"wg_B1", "wg_B2", "wg_B3", "wg_B4",
	} {
		if got := list[0][key]; !reflect.DeepEqual(got, report[key]) {
			t.Errorf("网络参数 %s 应被工作查询上报覆盖为 %v，实际为 %v", key, report[key], got)
		}
	}
	if _, exists := list[0]["nodeID"]; exists {
		t.Error("工作查询上报不应再写入已取消的节点ID字段")
	}
	if got := list[0]["siteAttribute"]; !reflect.DeepEqual(got, float64(2)) {
		t.Errorf("ACK 专属字段 siteAttribute 不应被上报覆盖，实际为 %v", got)
	}
	if got := list[0]["powerSet"]; !reflect.DeepEqual(got, float64(1)) {
		t.Errorf("ACK 专属字段 powerSet 不应被上报覆盖，实际为 %v", got)
	}
}
