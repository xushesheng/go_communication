package handler

import (
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
)

func TestBusinessPortPayload(t *testing.T) {
	tests := []struct {
		name    string
		start   int
		end     int
		wantHex string
	}{
		{name: "3380到3480", start: 3380, end: 3480, wantHex: "003380003480"},
		{name: "范围边界", start: 1024, end: 65535, wantHex: "001024065535"},
		{name: "起止相同", start: 3408, end: 3408, wantHex: "003408003408"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := hex.EncodeToString(businessPortPayload(tc.start, tc.end))
			if got != tc.wantHex {
				t.Errorf("业务端口数据域不符: got=%s, want=%s", got, tc.wantHex)
			}
		})
	}

	frame := proto.BuildCommandFrame(0x22, businessPortPayload(3380, 3480))
	const wantFrame = "13000000000B000CF5FF220000338000348025"
	if got := strings.ToUpper(hex.EncodeToString(frame)); got != wantFrame {
		t.Errorf("0x22 完整帧不符\n got=%s\nwant=%s", got, wantFrame)
	}
}

func TestUpdateBusinessPortPersistsAndRegistersAckLog(t *testing.T) {
	dir := t.TempDir()
	portStore := store.NewBusinessPortStore(dir)
	pending := store.NewWorkParamPendingSetting()
	h := &Handler{pending: pending, client: &udp.Client{}, businessPort: portStore}

	form := url.Values{"startPort": {"3380"}, "endPort": {"3480"}}
	req := httptest.NewRequest(http.MethodPost, "/systemconfig/businessPort", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	h.updateBusinessPort(rec, req)

	var resp struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应失败: %v; body=%s", err, rec.Body.String())
	}
	if !resp.Success {
		t.Fatalf("业务端口设置应返回 success:true，实际响应=%v", resp)
	}
	if got, want := portStore.StartPort(), 3380; got != want {
		t.Errorf("起始端口未保存: got=%d, want=%d", got, want)
	}
	if got, want := portStore.EndPort(), 3480; got != want {
		t.Errorf("结尾端口未保存: got=%d, want=%d", got, want)
	}

	reloaded := store.NewBusinessPortStore(dir)
	if got, want := reloaded.StartPort(), 3380; got != want {
		t.Errorf("重读后起始端口不符: got=%d, want=%d", got, want)
	}
	if got, want := reloaded.EndPort(), 3480; got != want {
		t.Errorf("重读后结尾端口不符: got=%d, want=%d", got, want)
	}

	task := pending.Consume()
	if task == nil {
		t.Fatal("业务端口设置应登记待 ACK 任务以记录操作日志")
	}
	if task.WritesFile || task.Applier != nil {
		t.Errorf("业务端口只写 businessport.json，不应写 workparam.json: WritesFile=%v Applier=%v", task.WritesFile, task.Applier != nil)
	}
	if task.Operation == "" {
		t.Error("业务端口设置应带操作日志描述")
	}
}

func TestUpdateBusinessPortRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		form url.Values
	}{
		{name: "缺少两个端口", form: url.Values{}},
		{name: "缺少起始端口", form: url.Values{"endPort": {"3480"}}},
		{name: "缺少结尾端口", form: url.Values{"startPort": {"3380"}}},
		{name: "起始端口非整数", form: url.Values{"startPort": {"3380x"}, "endPort": {"3480"}}},
		{name: "结尾端口非整数", form: url.Values{"startPort": {"3380"}, "endPort": {"3480.5"}}},
		{name: "起始端口过小", form: url.Values{"startPort": {"1023"}, "endPort": {"3480"}}},
		{name: "结尾端口过大", form: url.Values{"startPort": {"3380"}, "endPort": {"65536"}}},
		{name: "起始端口大于结尾端口", form: url.Values{"startPort": {"3480"}, "endPort": {"3380"}}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			portStore := store.NewBusinessPortStore(t.TempDir())
			pending := store.NewWorkParamPendingSetting()
			h := &Handler{pending: pending, client: &udp.Client{}, businessPort: portStore}

			req := httptest.NewRequest(http.MethodPost, "/systemconfig/businessPort", strings.NewReader(tc.form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			h.updateBusinessPort(rec, req)

			var resp struct {
				Success bool   `json:"success"`
				Message string `json:"message"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("解析响应失败: %v; body=%s", err, rec.Body.String())
			}
			if resp.Success {
				t.Errorf("非法输入应返回 success:false，实际响应=%v", resp)
			}
			if portStore.StartPort() != 3408 || portStore.EndPort() != 3408 {
				t.Errorf("非法输入不应修改已保存端口: got=%d~%d", portStore.StartPort(), portStore.EndPort())
			}
			if task := pending.Consume(); task != nil {
				t.Errorf("非法输入不应登记待 ACK 任务: %+v", task)
			}
		})
	}
}
