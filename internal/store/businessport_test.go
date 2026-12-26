package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestBusinessPortStoreDefaultsTo3408(t *testing.T) {
	dir := t.TempDir()
	store := NewBusinessPortStore(dir)
	if got := store.StartPort(); got != 3408 {
		t.Errorf("默认起始端口应为 3408，实际为 %d", got)
	}
	if got := store.EndPort(); got != 3408 {
		t.Errorf("默认结尾端口应为 3408，实际为 %d", got)
	}
	b, err := os.ReadFile(filepath.Join(dir, "businessport.json"))
	if err != nil {
		t.Fatalf("读取默认 businessport.json 失败: %v", err)
	}
	var got map[string]int
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("解析 businessport.json 失败: %v", err)
	}
	if got["start"] != 3408 || got["end"] != 3408 {
		t.Errorf("默认文件内容应为 start=3408,end=3408，实际为 %v", got)
	}
}

func TestBusinessPortStoreSaveAndReload(t *testing.T) {
	dir := t.TempDir()
	store := NewBusinessPortStore(dir)
	store.Save(3380, 3480)

	reloaded := NewBusinessPortStore(dir)
	if got := reloaded.StartPort(); got != 3380 {
		t.Errorf("重读后起始端口应为 3380，实际为 %d", got)
	}
	if got := reloaded.EndPort(); got != 3480 {
		t.Errorf("重读后结尾端口应为 3480，实际为 %d", got)
	}
}
