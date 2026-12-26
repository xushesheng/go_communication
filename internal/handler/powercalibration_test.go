package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"

	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
)

func testPowerCalibrationPoints() []store.PowerCalibrationPoint {
	points := store.DefaultPowerCalibrationPoints()
	for i := range points {
		points[i].Power1Attenuation = i - 8
		points[i].Power2Attenuation = 16 - i
	}
	points[0].Power1Attenuation = -64
	points[0].Power2Attenuation = 64
	points[16].Power1Attenuation = 64
	points[16].Power2Attenuation = -64
	return points
}

func powerCalibrationForm(t *testing.T, points []store.PowerCalibrationPoint) url.Values {
	t.Helper()
	b, err := json.Marshal(points)
	if err != nil {
		t.Fatalf("序列化功放校准参数失败: %v", err)
	}
	return url.Values{"points": {string(b)}}
}

func TestUpdatePowerCalibrationSendsSeventeenPointsAndPersistsOnlyAfterAck(t *testing.T) {
	dir := t.TempDir()
	workparam := store.NewWorkParamStore(dir)
	if err := workparam.EnsureExists(); err != nil {
		t.Fatalf("初始化 workparam.json 失败: %v", err)
	}
	powerCalibration := store.NewPowerCalibrationStore(dir)
	pending := store.NewWorkParamPendingSetting()
	h := &Handler{
		workparam:        workparam,
		pending:          pending,
		client:           &udp.Client{},
		powerCalibration: powerCalibration,
	}
	points := testPowerCalibrationPoints()

	resp := runProtocolPost(t, h.updatePowerCalibration, "/equipmanage/power-calibration", powerCalibrationForm(t, points))
	if !resp.Success {
		t.Fatalf("定频模式完整 17 频点功放校准应成功，实际响应=%+v", resp)
	}

	if got := store.NewPowerCalibrationStore(dir).All(); !reflect.DeepEqual(got, store.DefaultPowerCalibrationPoints()) {
		t.Fatalf("仅有 HTTP 下发而尚未收到 ACK 时不应改写 JSON: got=%+v", got)
	}
	task := pending.Consume()
	if task == nil {
		t.Fatal("功放校准应登记待 ACK 任务")
	}
	if task.WritesFile || task.Applier != nil {
		t.Errorf("功放校准不应写 workparam.json: WritesFile=%v Applier=%v", task.WritesFile, task.Applier != nil)
	}
	if task.OnAck == nil {
		t.Fatal("功放校准应登记 ACK 后改写 powercalibration.json 的回调")
	}
	if task.Operation == "" || !strings.Contains(task.Operation, "17频点") {
		t.Errorf("功放校准应带包含 17 频点的操作日志描述，实际=%q", task.Operation)
	}

	if err := task.OnAck(); err != nil {
		t.Fatalf("ACK 回调保存功放校准 JSON 失败: %v", err)
	}
	if got := store.NewPowerCalibrationStore(dir).All(); !reflect.DeepEqual(got, points) {
		t.Fatalf("ACK 回调后 JSON 应保存本次下发的 17 组衰减系数:\n got=%+v\nwant=%+v", got, points)
	}
}

func TestUpdatePowerCalibrationRejectsInvalidPointsWithoutPendingTask(t *testing.T) {
	valid := testPowerCalibrationPoints()
	tooMany := append(append([]store.PowerCalibrationPoint{}, valid...), store.PowerCalibrationPoint{Frequency: 810})
	unknown := append([]store.PowerCalibrationPoint{}, valid...)
	unknown[0].Frequency = 480
	duplicate := append([]store.PowerCalibrationPoint{}, valid...)
	duplicate[1].Frequency = duplicate[0].Frequency
	power1TooLow := append([]store.PowerCalibrationPoint{}, valid...)
	power1TooLow[0].Power1Attenuation = -65
	power1TooHigh := append([]store.PowerCalibrationPoint{}, valid...)
	power1TooHigh[16].Power1Attenuation = 65
	power2TooLow := append([]store.PowerCalibrationPoint{}, valid...)
	power2TooLow[0].Power2Attenuation = -65
	power2TooHigh := append([]store.PowerCalibrationPoint{}, valid...)
	power2TooHigh[16].Power2Attenuation = 65

	tests := []struct {
		name string
		form url.Values
	}{
		{name: "缺少参数", form: url.Values{}},
		{name: "空参数", form: url.Values{"points": {""}}},
		{name: "非数组JSON", form: url.Values{"points": {`{"frequency":470}`}}},
		{name: "数量不足", form: powerCalibrationForm(t, valid[:16])},
		{name: "数量过多", form: powerCalibrationForm(t, tooMany)},
		{name: "未知频点", form: powerCalibrationForm(t, unknown)},
		{name: "重复频点", form: powerCalibrationForm(t, duplicate)},
		{name: "功放1低于下限", form: powerCalibrationForm(t, power1TooLow)},
		{name: "功放1高于上限", form: powerCalibrationForm(t, power1TooHigh)},
		{name: "功放2低于下限", form: powerCalibrationForm(t, power2TooLow)},
		{name: "功放2高于上限", form: powerCalibrationForm(t, power2TooHigh)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, _, pending := newProtocolTestHandler(t, nil)
			if resp := runProtocolPost(t, h.updatePowerCalibration, "/equipmanage/power-calibration", tc.form); resp.Success {
				t.Errorf("非法功放校准输入应被拒绝，实际响应=%+v", resp)
			}
			if task := pending.Consume(); task != nil {
				t.Errorf("非法功放校准输入不应登记待 ACK 任务: %+v", task)
			}
			if got := h.powerCalibration.All(); !reflect.DeepEqual(got, store.DefaultPowerCalibrationPoints()) {
				t.Errorf("非法输入不应改写功放校准数据: got=%+v", got)
			}
		})
	}
}

func TestUpdatePowerCalibrationStillRequiresFixedMode(t *testing.T) {
	form := powerCalibrationForm(t, testPowerCalibrationPoints())
	for _, mode := range []float64{1, 2, 3} {
		nonFixed, _, pending := newProtocolTestHandler(t, map[string]float64{"workMode": mode})
		if resp := runProtocolPost(t, nonFixed.updatePowerCalibration, "/equipmanage/power-calibration", form); resp.Success {
			t.Errorf("workMode=%v 不是定频模式，应拒绝功放校准，实际响应=%+v", mode, resp)
		}
		if task := pending.Consume(); task != nil {
			t.Errorf("workMode=%v 的功放校准请求不应登记任务: %+v", mode, task)
		}
		if got := nonFixed.powerCalibration.All(); !reflect.DeepEqual(got, store.DefaultPowerCalibrationPoints()) {
			t.Errorf("workMode=%v 被拒绝后不应改写功放校准数据: got=%+v", mode, got)
		}
	}
}

func TestPowerCalibrationDataReturnsSavedPoints(t *testing.T) {
	h, _, _ := newProtocolTestHandler(t, nil)
	points := testPowerCalibrationPoints()
	if err := h.powerCalibration.Save(points); err != nil {
		t.Fatalf("保存测试功放校准值失败: %v", err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/equipmanage/power-calibration/data", nil)
	h.powerCalibrationData(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("读取功放校准数据 HTTP 状态应为 200，实际为 %d", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("功放校准数据响应应禁止缓存，实际 Cache-Control=%q", rec.Header().Get("Cache-Control"))
	}
	var got []store.PowerCalibrationPoint
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("功放校准数据响应不是合法 JSON: %v; body=%s", err, rec.Body.String())
	}
	if !reflect.DeepEqual(got, points) {
		t.Fatalf("读取的功放校准数据应为最近保存值:\n got=%+v\nwant=%+v", got, points)
	}
}
