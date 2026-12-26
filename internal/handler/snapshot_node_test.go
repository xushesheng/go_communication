package handler

import (
	"os"
	"testing"

	"com.xsq.goproto/internal/i18n"
	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
)

func TestSnapshotUsesNodeNameAndNodeTypeNotLegacyNodeID(t *testing.T) {
	i18n.Load(os.DirFS("../../i18n"))
	defer i18n.SetLang("zh")

	dir := t.TempDir()
	workparam := store.NewWorkParamStore(dir)
	if err := workparam.EnsureExists(); err != nil {
		t.Fatalf("初始化 workparam.json 失败: %v", err)
	}
	if err := workparam.SaveReportPreservingSettings(map[string]interface{}{
		"nodeName": float64(0x12),
		"nodeType": float64(0x02),
		"nodeID":   float64(9),
	}); err != nil {
		t.Fatalf("保存工作查询上报失败: %v", err)
	}
	h := &Handler{
		workparam:    workparam,
		cache:        udp.NewCache(),
		thresholds:   store.NewThresholdConfigStore(dir),
		snrStore:     store.NewSnrReportStore(),
		businessPort: store.NewBusinessPortStore(dir),
	}

	snapshot := h.snapshot()
	if got := snapshot["nodeNameLabel"]; got != "12" {
		t.Errorf("nodeNameLabel = %v, want 12", got)
	}
	if got := snapshot["nodeNameValue"]; got != "12" {
		t.Errorf("nodeNameValue = %v, want 12", got)
	}
	if got := snapshot["nodeTypeLabel"]; got != "非中心节点" {
		t.Errorf("nodeTypeLabel = %v, want 非中心节点", got)
	}
	if got := snapshot["nodeTypeValue"]; got != 2 {
		t.Errorf("nodeTypeValue = %v, want 2", got)
	}
	for _, key := range []string{"nodeIdLabel", "nodeIdValue"} {
		if _, exists := snapshot[key]; exists {
			t.Errorf("快照不应再提供已取消的字段 %s", key)
		}
	}
	if got := snapshot["currentNodeId"]; got != 12 {
		t.Errorf("currentNodeId = %v, want 12（取节点名，不使用旧 nodeID=9）", got)
	}
}
