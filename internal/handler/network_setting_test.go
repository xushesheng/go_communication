package handler

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
)

func TestUpdateNetworkSettingRegistersAckWrite(t *testing.T) {
	for _, nodeType := range []int{1, 2} {
		t.Run(strconv.Itoa(nodeType), func(t *testing.T) {
			pending := store.NewWorkParamPendingSetting()
			h := &Handler{pending: pending, client: &udp.Client{}}

			form := url.Values{
				"nodeName": {"12"},
				"nodeType": {strconv.Itoa(nodeType)},
				"ip1":      {"192"}, "ip2": {"168"}, "ip3": {"1"}, "ip4": {"50"},
				"ym1": {"255"}, "ym2": {"255"}, "ym3": {"255"}, "ym4": {"0"},
				"wg1": {"192"}, "wg2": {"168"}, "wg3": {"1"}, "wg4": {"1"},
			}
			req := httptest.NewRequest("POST", "/wangluo_setting", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()
			h.updateNetworkSetting(rec, req)

			var resp map[string]interface{}
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("解析响应失败: %v; body=%s", err, rec.Body.String())
			}
			if ok, _ := resp["success"].(bool); !ok {
				t.Fatalf("网络参数配置应返回 success:true，实际响应=%v", resp)
			}

			task := pending.Consume()
			if task == nil {
				t.Fatal("网络参数配置应登记待 ACK 确认的写盘任务")
			}
			if !task.WritesFile || task.Applier == nil {
				t.Fatalf("待确认任务应 writesFile=true 且带 applier，实际 WritesFile=%v Applier=%v", task.WritesFile, task.Applier != nil)
			}

			got := map[string]interface{}{"unrelated": "keep-me"}
			task.Applier(got)
			want := map[string]interface{}{
				"unrelated": "keep-me",
				"nodeName":  float64(0x12),
				"nodeType":  float64(nodeType),
				"ip_B1":     float64(-64), "ip_B2": float64(-88), "ip_B3": float64(1), "ip_B4": float64(50),
				"ym_B1": float64(-1), "ym_B2": float64(-1), "ym_B3": float64(-1), "ym_B4": float64(0),
				"wg_B1": float64(-64), "wg_B2": float64(-88), "wg_B3": float64(1), "wg_B4": float64(1),
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("网络参数 ACK applier 写出的字段不符\n got=%#v\nwant=%#v", got, want)
			}
		})
	}
}
