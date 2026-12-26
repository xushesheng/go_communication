package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
)

type protocolTestResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func runProtocolPost(t *testing.T, fn http.HandlerFunc, path string, form url.Values) protocolTestResponse {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	fn(rec, req)
	var resp protocolTestResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应失败: %v; body=%s", err, rec.Body.String())
	}
	return resp
}

func newProtocolTestHandler(t *testing.T, overrides map[string]float64) (*Handler, *store.WorkParamStore, *store.WorkParamPendingSetting) {
	t.Helper()
	dir := t.TempDir()
	workparam := store.NewWorkParamStore(dir)
	if err := workparam.EnsureExists(); err != nil {
		t.Fatalf("初始化 workparam.json 失败: %v", err)
	}
	if len(overrides) > 0 {
		workparam.ApplyAckSetting(func(d map[string]interface{}) {
			for key, value := range overrides {
				d[key] = value
			}
		})
	}
	pending := store.NewWorkParamPendingSetting()
	h := &Handler{
		workparam:        workparam,
		pending:          pending,
		client:           &udp.Client{},
		powerCalibration: store.NewPowerCalibrationStore(dir),
	}
	return h, workparam, pending
}

func loadProtocolWorkParamList(t *testing.T, workparam *store.WorkParamStore) []map[string]interface{} {
	t.Helper()
	list, err := workparam.LoadAll()
	if err != nil {
		t.Fatalf("读取 workparam.json 失败: %v", err)
	}
	return list
}

func validProtocolNetworkForm() url.Values {
	return url.Values{
		"nodeName": {"12"},
		"nodeType": {"1"},
		"ip1":      {"192"}, "ip2": {"168"}, "ip3": {"1"}, "ip4": {"50"},
		"ym1": {"255"}, "ym2": {"255"}, "ym3": {"255"}, "ym4": {"0"},
		"wg1": {"192"}, "wg2": {"168"}, "wg3": {"1"}, "wg4": {"1"},
	}
}

func TestUpdateFixedFrequencyValidatesIntegerAndThresholdRange(t *testing.T) {
	for _, tc := range []struct {
		name string
		form url.Values
	}{
		{name: "缺少参数", form: url.Values{}},
		{name: "非整数", form: url.Values{"frequency": {"470x"}}},
		{name: "小数", form: url.Values{"frequency": {"470.5"}}},
		{name: "低于默认下限", form: url.Values{"frequency": {"469"}}},
		{name: "高于默认上限", form: url.Values{"frequency": {"799"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _, pending := newProtocolTestHandler(t, nil)
			if resp := runProtocolPost(t, h.updateFixedFrequency, "/systemconfig/frequency/fixed", tc.form); resp.Success {
				t.Errorf("非法定频输入应被拒绝，实际响应=%+v", resp)
			}
			if task := pending.Consume(); task != nil {
				t.Errorf("非法定频输入不应登记待确认任务: %+v", task)
			}
		})
	}

	for _, tc := range []struct {
		frequency int
		encoded   int
	}{
		{frequency: 470, encoded: 1136},
		{frequency: 798, encoded: 1944},
	} {
		t.Run("合法边界", func(t *testing.T) {
			h, _, pending := newProtocolTestHandler(t, nil)
			form := url.Values{"frequency": {strconv.Itoa(tc.frequency)}}
			if resp := runProtocolPost(t, h.updateFixedFrequency, "/systemconfig/frequency/fixed", form); !resp.Success {
				t.Fatalf("合法定频 %d 应通过，实际响应=%+v", tc.frequency, resp)
			}
			task := pending.Consume()
			if task == nil || !task.WritesFile || task.Applier == nil {
				t.Fatalf("合法定频应登记写盘任务: %+v", task)
			}
			got := map[string]interface{}{}
			task.Applier(got)
			if got["fixedFrequency"] != float64(tc.encoded) {
				t.Errorf("定频 ACK 编码应为 %d，实际为 %v", tc.encoded, got["fixedFrequency"])
			}
		})
	}
}

func TestUpdateFixedFrequencyUsesCurrentThresholds(t *testing.T) {
	h, _, pending := newProtocolTestHandler(t, map[string]float64{
		"minFreThreshold": float64(proto.EncodeBcdInt(500, 4)),
		"maxFreThreshold": float64(proto.EncodeBcdInt(600, 4)),
	})
	if resp := runProtocolPost(t, h.updateFixedFrequency, "/systemconfig/frequency/fixed", url.Values{"frequency": {"499"}}); resp.Success {
		t.Errorf("低于当前阈值 500 时应拒绝，实际响应=%+v", resp)
	}
	if task := pending.Consume(); task != nil {
		t.Errorf("拒绝的定频请求不应登记任务: %+v", task)
	}
	if resp := runProtocolPost(t, h.updateFixedFrequency, "/systemconfig/frequency/fixed", url.Values{"frequency": {"500"}}); !resp.Success {
		t.Errorf("等于当前阈值 500 时应通过，实际响应=%+v", resp)
	}
	if task := pending.Consume(); task == nil {
		t.Error("当前阈值边界应登记待确认任务")
	}
}

func TestUpdateAdaptiveHopValidatesIntegerRangeAndOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		form url.Values
	}{
		{name: "缺少两个参数", form: url.Values{}},
		{name: "缺少结束频率", form: url.Values{"start": {"500"}}},
		{name: "缺少起始频率", form: url.Values{"end": {"600"}}},
		{name: "起始非整数", form: url.Values{"start": {"abc"}, "end": {"600"}}},
		{name: "结束为小数", form: url.Values{"start": {"500"}, "end": {"600.5"}}},
		{name: "起始低于默认下限", form: url.Values{"start": {"469"}, "end": {"600"}}},
		{name: "结束高于默认上限", form: url.Values{"start": {"500"}, "end": {"799"}}},
		{name: "起止相等", form: url.Values{"start": {"600"}, "end": {"600"}}},
		{name: "起始大于结束", form: url.Values{"start": {"600"}, "end": {"500"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, _, pending := newProtocolTestHandler(t, nil)
			if resp := runProtocolPost(t, h.updateAdaptiveHop, "/systemconfig/frequency/adaptiveHop", tc.form); resp.Success {
				t.Errorf("非法自适应跳频输入应被拒绝，实际响应=%+v", resp)
			}
			if task := pending.Consume(); task != nil {
				t.Errorf("非法自适应跳频输入不应登记任务: %+v", task)
			}
		})
	}

	h, _, pending := newProtocolTestHandler(t, nil)
	form := url.Values{"start": {"470"}, "end": {"798"}}
	if resp := runProtocolPost(t, h.updateAdaptiveHop, "/systemconfig/frequency/adaptiveHop", form); !resp.Success {
		t.Fatalf("合法自适应跳频区间应通过，实际响应=%+v", resp)
	}
	task := pending.Consume()
	if task == nil || !task.WritesFile || task.Applier == nil {
		t.Fatalf("合法自适应跳频应登记写盘任务: %+v", task)
	}
	got := map[string]interface{}{}
	task.Applier(got)
	if got["adaHopMinFre"] != float64(1136) || got["adaHopMaxFre"] != float64(1944) {
		t.Errorf("自适应跳频 ACK 编码不符: %#v", got)
	}
}

func TestUpdateAdaptiveHopUsesCurrentThresholds(t *testing.T) {
	h, _, pending := newProtocolTestHandler(t, map[string]float64{
		"minFreThreshold": float64(proto.EncodeBcdInt(500, 4)),
		"maxFreThreshold": float64(proto.EncodeBcdInt(600, 4)),
	})
	if resp := runProtocolPost(t, h.updateAdaptiveHop, "/systemconfig/frequency/adaptiveHop", url.Values{"start": {"499"}, "end": {"550"}}); resp.Success {
		t.Errorf("起始频率低于当前阈值 500 时应拒绝，实际响应=%+v", resp)
	}
	if task := pending.Consume(); task != nil {
		t.Errorf("拒绝的自适应跳频请求不应登记任务: %+v", task)
	}
	if resp := runProtocolPost(t, h.updateAdaptiveHop, "/systemconfig/frequency/adaptiveHop", url.Values{"start": {"500"}, "end": {"600"}}); !resp.Success {
		t.Errorf("起止频率等于当前阈值边界时应通过，实际响应=%+v", resp)
	}
	if task := pending.Consume(); task == nil {
		t.Error("当前阈值边界应登记待确认任务")
	}
}

func TestUpdateNetworkSettingRejectsMissingNonIntegerAndOutOfRangeFields(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(url.Values)
	}{
		{name: "缺少IP字节", mutate: func(v url.Values) { v.Del("ip2") }},
		{name: "缺少节点名", mutate: func(v url.Values) { v.Del("nodeName") }},
		{name: "节点名非整数", mutate: func(v url.Values) { v.Set("nodeName", "x") }},
		{name: "节点名为负数", mutate: func(v url.Values) { v.Set("nodeName", "-1") }},
		{name: "节点名过大", mutate: func(v url.Values) { v.Set("nodeName", "32") }},
		{name: "缺少节点类型", mutate: func(v url.Values) { v.Del("nodeType") }},
		{name: "节点类型非整数", mutate: func(v url.Values) { v.Set("nodeType", "x") }},
		{name: "节点类型为0", mutate: func(v url.Values) { v.Set("nodeType", "0") }},
		{name: "节点类型为3", mutate: func(v url.Values) { v.Set("nodeType", "3") }},
		{name: "节点类型为非法12", mutate: func(v url.Values) { v.Set("nodeType", "12") }},
		{name: "节点类型为非法31", mutate: func(v url.Values) { v.Set("nodeType", "31") }},
		{name: "IP字节非整数", mutate: func(v url.Values) { v.Set("ip1", "abc") }},
		{name: "掩码字节为负", mutate: func(v url.Values) { v.Set("ym2", "-1") }},
		{name: "网关字节过大", mutate: func(v url.Values) { v.Set("wg4", "256") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pending := store.NewWorkParamPendingSetting()
			h := &Handler{pending: pending, client: &udp.Client{}}
			form := validProtocolNetworkForm()
			tc.mutate(form)
			if resp := runProtocolPost(t, h.updateNetworkSetting, "/wangluo_setting", form); resp.Success {
				t.Errorf("非法网络参数应被拒绝，实际响应=%+v", resp)
			}
			if task := pending.Consume(); task != nil {
				t.Errorf("非法网络参数不应登记任务: %+v", task)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		values map[string]string
	}{
		{name: "IP字节大于255", values: map[string]string{"ip1": "256"}},
		{name: "掩码字节大于255", values: map[string]string{"ym3": "300"}},
		{name: "网关字节大于255", values: map[string]string{"wg2": "999"}},
		{name: "IP字节为负", values: map[string]string{"ip4": "-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pending := store.NewWorkParamPendingSetting()
			h := &Handler{pending: pending, client: &udp.Client{}}
			form := validProtocolNetworkForm()
			for key, value := range tc.values {
				form.Set(key, value)
			}
			if resp := runProtocolPost(t, h.updateNetworkSetting, "/wangluo_setting", form); resp.Success {
				t.Errorf("非法网络字节应被拒绝，实际响应=%+v", resp)
			}
			if task := pending.Consume(); task != nil {
				t.Errorf("非法网络字节不应登记任务: %+v", task)
			}
		})
	}
}

func TestUpdateGlobalSilentRequiresMasterStation(t *testing.T) {
	h, _, pending := newProtocolTestHandler(t, nil)
	if resp := runProtocolPost(t, h.updateGlobalSilent, "/systemconfig/globalSilent", url.Values{"code": {"2"}}); !resp.Success {
		t.Fatalf("主站设置全局静默应成功，实际响应=%+v", resp)
	}
	task := pending.Consume()
	if task == nil || !task.WritesFile || task.Applier == nil {
		t.Fatalf("主站全局静默应登记写盘任务: %+v", task)
	}
	got := map[string]interface{}{}
	task.Applier(got)
	if got["allSlient"] != float64(2) {
		t.Errorf("全局静默 ACK 应写 allSlient=2，实际为 %v", got["allSlient"])
	}

	nonMaster, _, pending := newProtocolTestHandler(t, map[string]float64{"siteAttribute": 2})
	if resp := runProtocolPost(t, nonMaster.updateGlobalSilent, "/systemconfig/globalSilent", url.Values{"code": {"2"}}); resp.Success {
		t.Errorf("从站不应允许设置全局静默，实际响应=%+v", resp)
	}
	if task := pending.Consume(); task != nil {
		t.Errorf("从站全局静默请求不应登记任务: %+v", task)
	}
}

func TestNetworkNamePersistsRawBcdOnAckAndRejectsReportOverwrite(t *testing.T) {
	h, workparam, pending := newProtocolTestHandler(t, nil)
	if resp := runProtocolPost(t, h.updateNetworkName, "/systemconfig/networkName", url.Values{"suffix": {"12"}}); !resp.Success {
		t.Fatalf("合法网络名称后缀应成功，实际响应=%+v", resp)
	}
	task := pending.Consume()
	if task == nil || !task.WritesFile || task.Applier == nil {
		t.Fatalf("网络名称设置应登记 ACK 写盘任务: %+v", task)
	}
	workparam.ApplyAckSetting(task.Applier)
	list := loadProtocolWorkParamList(t, workparam)
	if got := list[0]["comNetName"]; got != float64(0x12) {
		t.Errorf("ACK 后 comNetName 应保存原始 BCD 字节 0x12，实际为 %v", got)
	}

	if err := workparam.SaveReportPreservingSettings(map[string]interface{}{"comNetName": float64(0x34)}); err != nil {
		t.Fatalf("保存工作上报失败: %v", err)
	}
	list = loadProtocolWorkParamList(t, workparam)
	if got := list[0]["comNetName"]; got != float64(0x12) {
		t.Errorf("工作上报不得覆盖 ACK 写入的 comNetName，实际为 %v", got)
	}
}

func TestNonAdaptiveHopPersistsRawBcdTableIdOnAckAndRejectsReportOverwrite(t *testing.T) {
	dir := t.TempDir()
	workparam := store.NewWorkParamStore(dir)
	if err := workparam.EnsureExists(); err != nil {
		t.Fatalf("初始化 workparam.json 失败: %v", err)
	}
	freqtable := store.NewFreqTableStore(dir)
	freqtable.Save(store.FreqTable{
		TableID: 12,
		Points:  []store.FreqPoint{{PointID: 1, Frequency: 470}},
	})
	lastSent := store.NewLastSentFreqTableStore(dir)
	pending := store.NewWorkParamPendingSetting()
	h := &Handler{
		workparam: workparam,
		pending:   pending,
		client:    &udp.Client{},
		freqtable: freqtable,
		lastSent:  lastSent,
	}
	if resp := runProtocolPost(t, h.updateNonAdaptiveHop, "/systemconfig/frequency/nonAdaptiveHop", url.Values{"tableId": {"12"}}); !resp.Success {
		t.Fatalf("合法非自适应频表应成功，实际响应=%+v", resp)
	}
	task := pending.Consume()
	if task == nil || !task.WritesFile || task.Applier == nil {
		t.Fatalf("非自适应频表设置应登记 ACK 写盘任务: %+v", task)
	}
	workparam.ApplyAckSetting(task.Applier)
	list := loadProtocolWorkParamList(t, workparam)
	if got := list[0]["notAdaHopFre"]; got != float64(0x12) {
		t.Errorf("ACK 后 notAdaHopFre 应保存原始 BCD 字节 0x12，实际为 %v", got)
	}
	if got := lastSent.LastSentTableId(); got != 12 {
		t.Errorf("最后下发频表应为 12，实际为 %d", got)
	}

	if err := workparam.SaveReportPreservingSettings(map[string]interface{}{"notAdaHopFre": float64(3)}); err != nil {
		t.Fatalf("保存工作上报失败: %v", err)
	}
	list = loadProtocolWorkParamList(t, workparam)
	if got := list[0]["notAdaHopFre"]; got != float64(0x12) {
		t.Errorf("工作上报不得覆盖 ACK 写入的 notAdaHopFre，实际为 %v", got)
	}
}
