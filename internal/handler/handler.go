package handler

import (
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"com.xsq.goproto/internal/i18n"
	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
	"com.xsq.goproto/internal/udp"
	"com.xsq.goproto/internal/viewmap"
	"com.xsq.goproto/internal/web"
)

// Handler 对应 Java 的 12 个业务 handler：注册路由 + 组帧下发控制指令 + 返回快照。
type Handler struct {
	client           *udp.Client
	workparam        *store.WorkParamStore
	cache            *udp.Cache
	freqtable        *store.FreqTableStore
	sessions         *web.SessionManager
	templates        *template.Template
	thresholds       *store.ThresholdConfigStore
	snrStore         *store.SnrReportStore
	businessPort     *store.BusinessPortStore
	powerCalibration *store.PowerCalibrationStore
	lastSent         *store.LastSentFreqTableStore
	pending          *store.WorkParamPendingSetting
	log              *store.OperationLogService
}

func New(client *udp.Client, workparam *store.WorkParamStore, cache *udp.Cache, freqtable *store.FreqTableStore, sessions *web.SessionManager, tmpl *template.Template, thresholds *store.ThresholdConfigStore, snrStore *store.SnrReportStore, businessPort *store.BusinessPortStore, powerCalibration *store.PowerCalibrationStore, lastSent *store.LastSentFreqTableStore, pending *store.WorkParamPendingSetting, log *store.OperationLogService) *Handler {
	return &Handler{client: client, workparam: workparam, cache: cache, freqtable: freqtable, sessions: sessions, templates: tmpl, thresholds: thresholds, snrStore: snrStore, businessPort: businessPort, powerCalibration: powerCalibration, lastSent: lastSent, pending: pending, log: log}
}

// Register 注册 12 个业务 handler 的全部路由（登录/登出在 web 包）。
func (h *Handler) Register(mux *http.ServeMux) {
	// DevMessageHandler
	h.r(mux, "/devMessage", h.page("devMessage.html"))
	h.r(mux, "/userDevMessage", h.page("userDevMessage.html"))
	h.r(mux, "/devMessage/snapshot", h.jsonSnapshot)
	h.r(mux, "/userDevMessage/snapshot", h.jsonSnapshot)
	h.r(mux, "/devMessage/siteRole", h.updateSiteRole)
	h.r(mux, "/devMessage/snr", h.querySnr)

	// SystemConfigHandler
	h.r(mux, "/systemconfig", h.page("systemconfig.html"))
	h.r(mux, "/systemconfig/snapshot", h.jsonSnapshot)
	h.r(mux, "/systemconfig/networkName", h.updateNetworkName)
	h.r(mux, "/systemconfig/bandwidth", h.updateCode(0x03, "code", 0, 2, "bandwidthSet", "带宽", true))
	h.r(mux, "/systemconfig/power", h.updateCode(0x04, "code", 1, 3, "powerSet", "功放", true))
	h.r(mux, "/systemconfig/workMode", h.updateCode(0x06, "code", 0, 3, "workMode", "工作模式", true))
	h.r(mux, "/systemconfig/frequency/fixed", h.updateFixedFrequency)
	h.r(mux, "/systemconfig/frequency/adaptiveHop", h.updateAdaptiveHop)
	h.r(mux, "/systemconfig/frequency/nonAdaptiveHop", h.updateNonAdaptiveHop)
	h.r(mux, "/systemconfig/encryption", h.updateEncryption)
	h.r(mux, "/systemconfig/globalSilent", h.updateGlobalSilent)
	h.r(mux, "/systemconfig/factoryReset", h.factoryReset)
	h.r(mux, "/systemconfig/businessPort", h.updateBusinessPort)

	// UserSettingHandler
	h.r(mux, "/userSettings/bandwidth", h.updateCode(0x03, "code", 0, 2, "bandwidthSet", "带宽", true))
	h.r(mux, "/userSettings/power", h.updateCode(0x04, "code", 1, 3, "powerSet", "功放", true))
	h.r(mux, "/userSettings/encryption", h.updateEncryption)
	h.r(mux, "/userSettings/workMode", h.updateCode(0x06, "code", 0, 3, "workMode", "工作模式", true))
	h.r(mux, "/userSettings/frequency/fixed", h.updateFixedFrequency)
	h.r(mux, "/userSettings/frequency/adaptiveHop", h.updateAdaptiveHop)
	h.r(mux, "/userSettings/frequency/nonAdaptiveHop", h.updateNonAdaptiveHop)
	h.r(mux, "/userSettings/globalSilent", h.updateGlobalSilent)
	h.r(mux, "/userSettings/factoryReset", h.factoryReset)

	// WangLuoHandler
	h.r(mux, "/wangluo", h.page("wangluo.html"))
	h.r(mux, "/wangluo/snapshot", h.jsonSnapshot)
	h.r(mux, "/wangluo_setting", h.updateNetworkSetting)

	// WangLuoTuoPuHandler
	h.r(mux, "/tuopu", h.page("wangluotuopu.html"))
	h.r(mux, "/tuopu/snapshot", h.jsonSnapshot)
	h.r(mux, "/tuopu/snr", h.querySnr)

	// EquipmentManageHandler
	h.r(mux, "/equipmanage", h.page("equipmanage.html"))
	h.r(mux, "/equipmanage/snapshot", h.jsonSnapshot)
	h.r(mux, "/equipmanage/query", h.equipQuery)
	h.r(mux, "/equipmanage/threshold", h.updateThreshold)
	h.r(mux, "/equipmanage/hop-rate", h.updateHopRate)
	h.r(mux, "/equipmanage/power-calibration", h.updatePowerCalibration)
	h.r(mux, "/equipmanage/power-calibration/data", h.powerCalibrationData)

	// CommunicationDataHandler
	h.r(mux, "/communication", h.page("communiinfo.html"))
	h.r(mux, "/communication/snapshot", h.jsonSnapshot)
	h.r(mux, "/communication/clear", h.clearCommunication)

	// AckStatusHandler
	h.r(mux, "/ackStatus", h.ackStatus)
	h.r(mux, "/versionStatus", h.versionStatus)

	// FreqTableHandler
	h.r(mux, "/systemconfig/freqtable/list", h.freqTableList)
	h.r(mux, "/userSettings/freqtable/list", h.freqTableList)
	h.r(mux, "/systemconfig/freqtable/save", h.freqTableSave)
	h.r(mux, "/userSettings/freqtable/save", h.freqTableSave)
	h.r(mux, "/systemconfig/freqtable/delete", h.freqTableDelete)
	h.r(mux, "/userSettings/freqtable/delete", h.freqTableDelete)

	// I18nHandler
	mux.HandleFunc("/i18n/messages.js", h.messagesJs)

	// SpectrumScanHandler
	h.r(mux, "/spectrumscan", h.page("spectrumscan.html"))

	// DebugTestHandler
	h.r(mux, "/debugtest", h.page("debugtest.html"))
	h.r(mux, "/debugtest/modulation", h.updateCode(0x11, "code", 0, 6, "", "调制方式", true))
	h.r(mux, "/debugtest/testSignal", h.updateCode(0x13, "code", 1, 2, "", "测试信号", false))
	h.r(mux, "/debugtest/networkTest", h.updateCode(0x14, "code", 1, 2, "", "网络测试", false))
	h.r(mux, "/debugtest/loopback", h.updateCode(0x15, "code", 1, 2, "", "环回", false))
	h.r(mux, "/debugtest/attenuation", h.updateAttenuation)
}

// sendFrame 组帧并下发（对应各 handler 的 sendFrame）。
func (h *Handler) sendFrame(frameType byte, payload []byte) {
	frame := proto.BuildCommandFrame(frameType, payload)
	h.client.SendMessage(frame)
	fmt.Printf("控制指令 type=0x%02X frame=%X\n", frameType, frame)
}

// sendSetting 登记待确认设置后下发（对应 Java WorkParamPendingSetting.set + sendFrame）。
func (h *Handler) sendSetting(r *http.Request, frameType byte, payload []byte, writesFile bool, operation string, applier func(map[string]interface{})) {
	user, role := h.sessionUserRole(r)
	h.pending.Set(applier, writesFile, user, role, operation)
	h.sendFrame(frameType, payload)
}

// sendSettingWithAck 登记 ACK 后独立落盘的任务并下发设置。
func (h *Handler) sendSettingWithAck(r *http.Request, frameType byte, payload []byte, operation string, onAck func() error) {
	user, role := h.sessionUserRole(r)
	h.pending.SetAck(onAck, user, role, operation)
	h.sendFrame(frameType, payload)
}

func (h *Handler) sessionUserRole(r *http.Request) (string, string) {
	user, role := "", ""
	if c, err := r.Cookie("sid"); err == nil {
		if sess := h.sessions.Get(c.Value); sess != nil {
			user = sess["loginUser"]
			role = sess["loginRole"]
		}
	}
	return user, role
}

// r 注册一个需要登录的路由（对应 Java 的 LoginInterceptor）。
func (h *Handler) r(mux *http.ServeMux, path string, f http.HandlerFunc) {
	mux.HandleFunc(path, h.requireAuth(f))
}

func (h *Handler) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("sid"); err == nil && h.sessions.Get(c.Value) != nil {
			next(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	}
}

func (h *Handler) page(tmpl string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h.templates.ExecuteTemplate(w, tmpl, h.snapshot()); err != nil {
			fmt.Printf("页面渲染失败 %s: %v\n", tmpl, err)
		}
	}
}

// jsonSnapshot 返回格式化后的工作参数快照（对应 Java buildHomeSnapshot，供前端轮询）。
func (h *Handler) jsonSnapshot(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(h.snapshot())
}

// snapshot 把 workparam.json 首条记录 + 缓存数据格式化为页面字段。
func (h *Handler) snapshot() map[string]interface{} {
	devices, _ := h.workparam.LoadAll()
	if len(devices) == 0 {
		return map[string]interface{}{}
	}
	d := devices[0]
	s := map[string]interface{}{}
	s["siteRoleLabel"] = viewmap.DescribeSiteAttribute(byteField(d, "siteAttribute"))
	s["selectedSiteRoleCode"] = normalizeSiteRoleCode(byteField(d, "siteAttribute"))
	s["isMainStation"] = viewmap.IsMainStation(byteField(d, "siteAttribute"))
	nodeName := byteField(d, "nodeName")
	s["nodeNameLabel"] = viewmap.FormatNodeName(nodeName)
	nodeType := byteField(d, "nodeType")
	s["nodeTypeLabel"] = viewmap.DescribeNodeType(nodeType)
	s["deviceIp"] = viewmap.FormatIpv4(byteField(d, "ip_B1"), byteField(d, "ip_B2"), byteField(d, "ip_B3"), byteField(d, "ip_B4"))
	s["ipAddress"] = viewmap.FormatIpv4(byteField(d, "ip_B1"), byteField(d, "ip_B2"), byteField(d, "ip_B3"), byteField(d, "ip_B4"))
	s["maskAddress"] = viewmap.FormatIpv4(byteField(d, "ym_B1"), byteField(d, "ym_B2"), byteField(d, "ym_B3"), byteField(d, "ym_B4"))
	s["gatewayAddress"] = viewmap.FormatIpv4(byteField(d, "wg_B1"), byteField(d, "wg_B2"), byteField(d, "wg_B3"), byteField(d, "wg_B4"))
	s["nodeNameValue"] = viewmap.FormatNodeName(nodeName)
	s["nodeTypeValue"] = viewmap.NormalizeNodeTypeCode(nodeType)
	s["IPB1"], s["IPB2"], s["IPB3"], s["IPB4"] = proto.UnsignedByte(byteField(d, "ip_B1")), proto.UnsignedByte(byteField(d, "ip_B2")), proto.UnsignedByte(byteField(d, "ip_B3")), proto.UnsignedByte(byteField(d, "ip_B4"))
	s["YMB1"], s["YMB2"], s["YMB3"], s["YMB4"] = proto.UnsignedByte(byteField(d, "ym_B1")), proto.UnsignedByte(byteField(d, "ym_B2")), proto.UnsignedByte(byteField(d, "ym_B3")), proto.UnsignedByte(byteField(d, "ym_B4"))
	s["WGB1"], s["WGB2"], s["WGB3"], s["WGB4"] = proto.UnsignedByte(byteField(d, "wg_B1")), proto.UnsignedByte(byteField(d, "wg_B2")), proto.UnsignedByte(byteField(d, "wg_B3")), proto.UnsignedByte(byteField(d, "wg_B4"))
	s["syncSignalLabel"] = viewmap.DescribeSyncSignal(byteField(d, "synSignal"))
	s["syncSignalColor"] = viewmap.DescribeSyncSignalColor(byteField(d, "synSignal"))
	s["syncSignalAnimation"] = viewmap.DescribeSyncSignalAnimation(byteField(d, "synSignal"))
	s["linkQualityLabel"] = viewmap.DescribeLinkQuality(byteField(d, "linkQuality"))
	s["linkQualityColor"] = viewmap.DescribeLinkQualityColor(byteField(d, "linkQuality"))
	s["faultSignalLabel"] = viewmap.DescribeFaultSignal(byteField(d, "faultSignal"))
	s["faultSignalColor"] = viewmap.DescribeFaultSignalColor(byteField(d, "faultSignal"))
	s["silentLabel"] = viewmap.DescribeSilent(byteField(d, "silent"))
	s["silentColor"] = viewmap.DescribeSilentColor(byteField(d, "silent"))
	s["globalSilentLabel"] = viewmap.DescribeSilent(byteField(d, "allSlient"))
	s["globalSilentColor"] = viewmap.DescribeSilentColor(byteField(d, "allSlient"))
	s["bandwidthLabel"] = viewmap.DescribeBandwidth(byteField(d, "bandwidthSet"))
	s["selectedBandwidthCode"] = normalizeRange(byteField(d, "bandwidthSet"), 0, 2)
	s["powerLabel"] = viewmap.DescribePowerSetting(byteField(d, "powerSet"))
	s["selectedPowerCode"] = normalizeRange(byteField(d, "powerSet"), 1, 3)
	s["encryptionLabel"] = viewmap.DescribeEncryption(byteField(d, "encryption"))
	s["selectedEncryptionCode"] = normalizeEncryptionCode(byteField(d, "encryption"))
	s["encryptionPasswordValue"] = ""
	s["factoryResetLabel"] = i18n.T("restore_factory_settings")
	s["workModeLabel"] = viewmap.DescribeWorkMode(byteField(d, "workMode"))
	s["selectedWorkModeCode"] = normalizeRange(byteField(d, "workMode"), 0, 3)
	s["selectedGlobalSilentCode"] = normalizeGlobalSilentCode(byteField(d, "allSlient"))
	s["fixedFrequencyValue"] = viewmap.FormatFrequencyValue(int32Field(d, "fixedFrequency"))
	s["adaHopMinValue"] = viewmap.FormatFrequencyValue(int32Field(d, "adaHopMinFre"))
	s["adaHopMaxValue"] = viewmap.FormatFrequencyValue(int32Field(d, "adaHopMaxFre"))
	s["minThresholdValue"] = viewmap.ResolveMinThreshold(int32Field(d, "minFreThreshold"))
	s["maxThresholdValue"] = viewmap.ResolveMaxThreshold(int32Field(d, "maxFreThreshold"))
	s["frequencySummaryLabel"] = viewmap.DescribeCurrentFrequency(byteField(d, "workMode"), int32Field(d, "fixedFrequency"), int32Field(d, "adaHopMinFre"), int32Field(d, "adaHopMaxFre"), int32Field(d, "notAdaHopFre"))
	s["thresholdRangeLabel"] = viewmap.DescribeThresholdRange(int32Field(d, "minFreThreshold"), int32Field(d, "maxFreThreshold"))
	s["hopRateLabel"] = proto.DecodeBcdInt(uint32(int16Field(d, "hopRate")), 2)
	s["hopRateValue"] = proto.DecodeBcdInt(uint32(int16Field(d, "hopRate")), 2)
	s["notAdaHopValue"] = proto.DecodeBcdByte(byteField(d, "notAdaHopFre"))
	s["networkNameSuffixValue"] = proto.DecodeBcdByte(byteField(d, "comNetName"))
	s["onlineNodeSumLabel"] = proto.UnsignedByte(byteField(d, "onlineNodeSum"))
	s["communicationCount"] = proto.UnsignedByte(byteField(d, "comDataSum"))
	s["berValue"] = proto.UnsignedByte(byteField(d, "comDataBER"))
	s["packetLossValue"] = proto.UnsignedByte(byteField(d, "comDataPLP"))
	s["channelTempLabel"] = viewmap.FormatTemperature(uint16(int16Field(d, "channelTemp")))
	s["channelVoltLabel"] = viewmap.FormatMetric(byteField(d, "channelVolt"), "V")
	s["channelElectLabel"] = viewmap.FormatMetric(byteField(d, "channelElect"), "mA")
	cfg := h.thresholds.Config()
	s["moduleMetrics"] = toMapSlice(viewmap.BuildModuleMetrics(d, &cfg))
	s["webVersion"] = formatVersion(h.cache.GetVersionData().WEBVersiondata)
	s["mcVersion"] = formatVersion(h.cache.GetVersionData().MCVersiondata)
	s["netVersion"] = formatVersion(h.cache.GetVersionData().NETVersiondata)
	s["rfVersion"] = formatVersion(h.cache.GetVersionData().SPCLVersiondata)
	s["basebandVersion"] = formatVersion(h.cache.GetVersionData().JDCLVersiondata)
	s["defaultStartFrequency"] = 470
	s["defaultEndFrequency"] = 798
	s["defaultScanStep"] = 1
	s["head"] = h.cache.GetWeiZhiData().FrameHead
	s["mode"] = h.cache.GetHuiYingData().FrameMode
	snrThr := h.thresholds.Snr()
	topo := viewmap.BuildTopology(d, h.snrStore.Snapshot(), &snrThr)
	s["currentNodeId"] = topo["currentNodeId"]
	s["onlineNodeCount"] = topo["onlineNodeCount"]
	s["connectionCount"] = topo["connectionCount"]
	s["topologyNodes"] = topo["topologyNodes"]
	s["topologyLinks"] = topo["topologyLinks"]
	s["adjacencyRows"] = toMapSlice(topo["topologyLinks"])
	s["topologyHint"] = ""
	s["businessPortStart"] = h.businessPort.StartPort()
	s["businessPortEnd"] = h.businessPort.EndPort()
	return s
}

func formatVersion(b byte) string {
	u := proto.UnsignedByte(b)
	if u == 0 {
		return "--"
	}
	if d := proto.DecodeBcdByte(b); d <= 99 {
		return fmt.Sprintf("%02d", d)
	}
	return fmt.Sprintf("0x%02X", u)
}

func normalizeSiteRoleCode(b byte) int {
	raw := proto.UnsignedByte(b)
	if raw == 1 || raw == 2 {
		return raw
	}
	return 1
}

func normalizeRange(b byte, min, max int) int {
	raw := proto.UnsignedByte(b)
	if raw >= min && raw <= max {
		return raw
	}
	return min
}

func normalizeEncryptionCode(b byte) int {
	if proto.UnsignedByte(b) == 1 {
		return 1
	}
	return 0
}

func normalizeGlobalSilentCode(b byte) int {
	if proto.UnsignedByte(b) == 2 {
		return 2
	}
	return 1
}

func byteField(m map[string]interface{}, key string) byte {
	if v, ok := m[key].(float64); ok {
		return byte(int8(v))
	}
	return 0
}

func int16Field(m map[string]interface{}, key string) int16 {
	if v, ok := m[key].(float64); ok {
		return int16(v)
	}
	return 0
}

func int32Field(m map[string]interface{}, key string) int32 {
	if v, ok := m[key].(float64); ok {
		return int32(v)
	}
	return 0
}

// currentWorkParam 返回 workparam.json 首条工作参数记录。
func (h *Handler) currentWorkParam() (map[string]interface{}, bool) {
	if h.workparam == nil {
		return nil, false
	}
	devices, err := h.workparam.LoadAll()
	if err != nil || len(devices) == 0 || devices[0] == nil {
		return nil, false
	}
	return devices[0], true
}

// frequencyThresholds 返回当前生效的频率阈值，未配置或无效时回退到默认 470~798 MHz。
func (h *Handler) frequencyThresholds() (int, int) {
	if d, ok := h.currentWorkParam(); ok {
		return viewmap.ResolveMinThreshold(int32Field(d, "minFreThreshold")),
			viewmap.ResolveMaxThreshold(int32Field(d, "maxFreThreshold"))
	}
	return 470, 798
}

// updateSiteRole 站点属性（0x0A），code 仅支持 1/2。
func (h *Handler) updateSiteRole(w http.ResponseWriter, r *http.Request) {
	code := atoi(r.FormValue("code"))
	if code != 1 && code != 2 {
		jsonResp(w, false, "站点属性编码只支持1或2")
		return
	}
	h.sendSetting(r, 0x0A, []byte{byte(code)}, true, "站点属性="+strconv.Itoa(code), func(d map[string]interface{}) {
		d["siteAttribute"] = float64(code)
	})
	jsonResp(w, true, "主从站设置指令已发送")
}

// updateGlobalSilent 全局静默（0x0B），仅当前设备为主站时允许下发。
func (h *Handler) updateGlobalSilent(w http.ResponseWriter, r *http.Request) {
	d, ok := h.currentWorkParam()
	if !ok || !viewmap.IsMainStation(byteField(d, "siteAttribute")) {
		jsonResp(w, false, "当前设备不是主站，不能设置全局静默")
		return
	}
	h.updateCode(0x0B, "code", 1, 2, "allSlient", "全局静默", true)(w, r)
}

// querySnr 信噪比查询（0x01，数据域 0x03 + 源节点 + 目的节点）。
func (h *Handler) querySnr(w http.ResponseWriter, r *http.Request) {
	fromNodeId := atoi(r.FormValue("fromNodeId"))
	toNodeId := atoi(r.FormValue("toNodeId"))
	if fromNodeId < 0 || fromNodeId > 31 || toNodeId < 0 || toNodeId > 31 {
		jsonResp(w, false, "节点ID必须在0~31之间")
		return
	}
	if fromNodeId == toNodeId {
		jsonResp(w, false, "信噪比查询需要两个不同的节点ID")
		return
	}
	fromCode := proto.EncodeBcd(fromNodeId, 1)
	toCode := proto.EncodeBcd(toNodeId, 1)
	h.sendFrame(0x01, []byte{0x03, fromCode[0], toCode[0]})
	jsonResp(w, true, "信噪比查询指令已发送")
}

// updateNetworkName 网络名称后缀（0x0C，1 字节 BCD），ACK 后写回 comNetName。
func (h *Handler) updateNetworkName(w http.ResponseWriter, r *http.Request) {
	suffix, err := strconv.Atoi(r.FormValue("suffix"))
	if err != nil {
		jsonResp(w, false, "网络名称后缀必须为整数")
		return
	}
	if suffix < 0 || suffix > 99 {
		jsonResp(w, false, "网络名称后缀必须在0~99之间")
		return
	}
	payload := proto.EncodeBcd(suffix, 1)
	h.sendSetting(r, 0x0C, payload, true, "通信网络名称="+strconv.Itoa(suffix), func(d map[string]interface{}) {
		d["comNetName"] = float64(int8(payload[0]))
	})
	jsonResp(w, true, "网络名称设置指令已发送")
}

// updateFixedFrequency 定频频率（0x07，4 字节 BCD）。
func (h *Handler) updateFixedFrequency(w http.ResponseWriter, r *http.Request) {
	freq, err := strconv.Atoi(r.FormValue("frequency"))
	if err != nil {
		jsonResp(w, false, "定频频率必须为整数")
		return
	}
	minThreshold, maxThreshold := h.frequencyThresholds()
	if freq < minThreshold || freq > maxThreshold {
		jsonResp(w, false, fmt.Sprintf("定频频率必须在%d~%dMHz之间", minThreshold, maxThreshold))
		return
	}
	h.sendSetting(r, 0x07, proto.EncodeBcd(freq, 4), true, "定频频率="+strconv.Itoa(freq)+"MHz", func(d map[string]interface{}) {
		d["fixedFrequency"] = float64(proto.EncodeBcdInt(freq, 4))
	})
	jsonResp(w, true, "定频频率设置指令已发送")
}

// updateAdaptiveHop 自适应跳频区间（0x08，起止各 4 字节 BCD）。
func (h *Handler) updateAdaptiveHop(w http.ResponseWriter, r *http.Request) {
	minF, errStart := strconv.Atoi(r.FormValue("start"))
	maxF, errEnd := strconv.Atoi(r.FormValue("end"))
	if errStart != nil || errEnd != nil {
		jsonResp(w, false, "起始频率和结束频率必须为整数")
		return
	}
	minThreshold, maxThreshold := h.frequencyThresholds()
	if minF < minThreshold || minF > maxThreshold || maxF < minThreshold || maxF > maxThreshold {
		jsonResp(w, false, fmt.Sprintf("自适应跳频起止频率必须在%d~%dMHz之间", minThreshold, maxThreshold))
		return
	}
	if minF >= maxF {
		jsonResp(w, false, "起始频率必须小于结束频率")
		return
	}
	payload := append(proto.EncodeBcd(minF, 4), proto.EncodeBcd(maxF, 4)...)
	h.sendSetting(r, 0x08, payload, true, "自适应跳频="+strconv.Itoa(minF)+"~"+strconv.Itoa(maxF)+"MHz", func(d map[string]interface{}) {
		d["adaHopMinFre"] = float64(proto.EncodeBcdInt(minF, 4))
		d["adaHopMaxFre"] = float64(proto.EncodeBcdInt(maxF, 4))
	})
	jsonResp(w, true, "自适应跳频设置指令已发送")
}

// updateNonAdaptiveHop 非自适应跳频频表（0x09）：频表ID(1B BCD)+频点总数(2B BCD)+N×(编号2B+频率2B)。
func (h *Handler) updateNonAdaptiveHop(w http.ResponseWriter, r *http.Request) {
	tableId := atoi(r.FormValue("tableId"))
	if tableId < 0 || tableId > 99 {
		jsonResp(w, false, "频表号必须在0~99之间")
		return
	}
	table := h.freqtable.GetByTableId(tableId)
	if table == nil {
		jsonResp(w, false, "频表号不存在")
		return
	}
	if len(table.Points) == 0 {
		jsonResp(w, false, "频表无频点")
		return
	}
	points := make([]freqPoint, 0, len(table.Points))
	for _, p := range table.Points {
		points = append(points, freqPoint{pointId: p.PointID, frequency: p.Frequency})
	}
	payload := buildFreqTablePayload(tableId, points)
	h.sendSetting(r, 0x09, payload, true, "非自适应跳频频表="+strconv.Itoa(tableId), func(d map[string]interface{}) {
		d["notAdaHopFre"] = float64(int8(payload[0]))
	})
	h.lastSent.SetLastSentTableId(tableId)
	jsonResp(w, true, "非自适应跳频频表设置指令已发送")
}

// updateEncryption 加密方式（0x05）：mode(1B) + 密码(8B，16 位十六进制)。
func (h *Handler) updateEncryption(w http.ResponseWriter, r *http.Request) {
	mode := atoi(r.FormValue("mode"))
	password := r.FormValue("password")
	if mode < 0 || mode > 1 {
		jsonResp(w, false, "加密方式必须在0~1之间")
		return
	}
	payload := make([]byte, 9)
	payload[0] = byte(mode)
	if mode == 1 {
		p := strings.ToUpper(strings.TrimSpace(password))
		if len(p) != 16 || !isHex(p) {
			jsonResp(w, false, "加密密码必须为16位十六进制")
			return
		}
		b, err := hex.DecodeString(p)
		if err != nil {
			jsonResp(w, false, "加密密码解析失败")
			return
		}
		copy(payload[1:], b)
	}
	h.sendSetting(r, 0x05, payload, true, "加密方式="+strconv.Itoa(mode), func(d map[string]interface{}) {
		d["encryption"] = float64(mode)
	})
	jsonResp(w, true, "加密方式设置指令已发送")
}

// factoryReset 恢复出厂设置（0x02，数据域 0x01）。
func (h *Handler) factoryReset(w http.ResponseWriter, r *http.Request) {
	h.sendFrame(0x02, []byte{0x01})
	jsonResp(w, true, "恢复出厂设置指令已发送")
}

// businessPortPayload 组业务端口数据域：起始端口（3 字节 BCD）+ 结尾端口（3 字节 BCD）。
func businessPortPayload(startPort, endPort int) []byte {
	return append(proto.EncodeBcd(startPort, 3), proto.EncodeBcd(endPort, 3)...)
}

// updateBusinessPort 业务端口（0x22，起始、结尾端口各 3 字节 BCD）。
func (h *Handler) updateBusinessPort(w http.ResponseWriter, r *http.Request) {
	startPort, errStart := strconv.Atoi(r.FormValue("startPort"))
	endPort, errEnd := strconv.Atoi(r.FormValue("endPort"))
	if errStart != nil || errEnd != nil {
		jsonResp(w, false, "起始端口号和结尾端口号必须为整数")
		return
	}
	if startPort < 1024 || startPort > 65535 || endPort < 1024 || endPort > 65535 {
		jsonResp(w, false, "起始端口号和结尾端口号必须在1024~65535之间")
		return
	}
	if startPort > endPort {
		jsonResp(w, false, "起始端口不能大于结尾端口")
		return
	}
	payload := businessPortPayload(startPort, endPort)
	h.sendSetting(r, 0x22, payload, false, "业务端口="+strconv.Itoa(startPort)+"~"+strconv.Itoa(endPort), nil)
	h.businessPort.Save(startPort, endPort)
	jsonResp(w, true, "业务端口设置指令已发送")
}

// updateNetworkSetting 网络参数（0x0D）：节点名(BCD 1B)+节点类型(1B)+IP4+掩码4+网关4 = 14 字节。
func (h *Handler) updateNetworkSetting(w http.ResponseWriter, r *http.Request) {
	var nodeName, nodeType int
	var ip1, ip2, ip3, ip4 int
	var ym1, ym2, ym3, ym4 int
	var wg1, wg2, wg3, wg4 int
	fields := []struct {
		name   string
		target *int
	}{
		{"nodeName", &nodeName}, {"nodeType", &nodeType},
		{"ip1", &ip1}, {"ip2", &ip2}, {"ip3", &ip3}, {"ip4", &ip4},
		{"ym1", &ym1}, {"ym2", &ym2}, {"ym3", &ym3}, {"ym4", &ym4},
		{"wg1", &wg1}, {"wg2", &wg2}, {"wg3", &wg3}, {"wg4", &wg4},
	}
	for _, field := range fields {
		value, err := strconv.Atoi(r.FormValue(field.name))
		if err != nil {
			jsonResp(w, false, "网络参数必须全部为整数")
			return
		}
		*field.target = value
	}
	if nodeName < 0 || nodeName > 31 {
		jsonResp(w, false, "节点名必须在0~31之间")
		return
	}
	if nodeType != 1 && nodeType != 2 {
		jsonResp(w, false, "节点类型只支持1（中心节点）或2（非中心节点）")
		return
	}
	for _, octet := range []int{ip1, ip2, ip3, ip4, ym1, ym2, ym3, ym4, wg1, wg2, wg3, wg4} {
		if octet < 0 || octet > 255 {
			jsonResp(w, false, "IP地址、子网掩码和网关的每一位必须在0~255之间")
			return
		}
	}
	payload := []byte{
		proto.EncodeBcd(nodeName, 1)[0], byte(nodeType),
		byte(ip1), byte(ip2), byte(ip3), byte(ip4),
		byte(ym1), byte(ym2), byte(ym3), byte(ym4),
		byte(wg1), byte(wg2), byte(wg3), byte(wg4),
	}
	h.sendSetting(r, 0x0D, payload, true, "网络参数配置", func(d map[string]interface{}) {
		applyNetworkSettingToWorkParam(d, payload)
	})
	jsonResp(w, true, "网络参数配置指令已发送")
}

// applyNetworkSettingToWorkParam 把 ACK 确认的 0x0D 网络参数应用到首条工作参数记录。
// 字段名和数值格式与 JobDevice.ToMap 保持一致：nodeName 是 BCD 编码后的字节，
// nodeType 是节点类型代码，IP/掩码/网关各字节按有符号 byte 的数值保存，确保上报与 ACK 写盘格式一致。
func applyNetworkSettingToWorkParam(d map[string]interface{}, payload []byte) {
	if len(payload) != 14 {
		return
	}
	d["nodeName"] = float64(int8(payload[0]))
	d["nodeType"] = float64(int8(payload[1]))
	for i, key := range []string{
		"ip_B1", "ip_B2", "ip_B3", "ip_B4",
		"ym_B1", "ym_B2", "ym_B3", "ym_B4",
		"wg_B1", "wg_B2", "wg_B3", "wg_B4",
	} {
		d[key] = float64(int8(payload[2+i]))
	}
}

// equipQuery 版本查询（0x01，数据域 0x01）。
func (h *Handler) equipQuery(w http.ResponseWriter, r *http.Request) {
	h.sendFrame(0x01, []byte{0x01})
	jsonResp(w, true, "版本查询指令已发送")
}

// updateThreshold 频率阈值（0x0E，起止各 4 字节 BCD）。
func (h *Handler) updateThreshold(w http.ResponseWriter, r *http.Request) {
	minF := atoi(r.FormValue("minFrequency"))
	maxF := atoi(r.FormValue("maxFrequency"))
	if minF < 0 || minF > 798 || maxF < 0 || maxF > 798 || minF >= maxF {
		jsonResp(w, false, "频率阈值非法（0~798且最小值小于最大值）")
		return
	}
	payload := append(proto.EncodeBcd(minF, 4), proto.EncodeBcd(maxF, 4)...)
	h.sendSetting(r, 0x0E, payload, true, "频率阈值="+strconv.Itoa(minF)+"~"+strconv.Itoa(maxF)+"MHz", func(d map[string]interface{}) {
		d["minFreThreshold"] = float64(proto.EncodeBcdInt(minF, 4))
		d["maxFreThreshold"] = float64(proto.EncodeBcdInt(maxF, 4))
	})
	jsonResp(w, true, "频率阈值设置指令已发送")
}

// updateHopRate 跳频速率（0x17，2 字节 BCD）。
func (h *Handler) updateHopRate(w http.ResponseWriter, r *http.Request) {
	rate := atoi(r.FormValue("hopRate"))
	if rate < 0 || rate > 2000 {
		jsonResp(w, false, "跳频速率必须在0~2000之间")
		return
	}
	h.sendSetting(r, 0x17, proto.EncodeBcd(rate, 2), false, "跳频速率="+strconv.Itoa(rate), nil)
	jsonResp(w, true, "跳频速率设置指令已发送")
}

// updatePowerCalibration 功放校准（0x0F，协议 5.17）：
// 按 470~790MHz（步进 20MHz）固定顺序，连续下发 17 个频点的功放1、功放2衰减系数，
// 每路 1 字节字符号位（bit7 为符号，低 7 位为绝对值），共 34 字节数据域。
func (h *Handler) updatePowerCalibration(w http.ResponseWriter, r *http.Request) {
	d, ok := h.currentWorkParam()
	if !ok {
		jsonResp(w, false, "当前没有有效工作参数，无法进行功放校准")
		return
	}
	rawWorkMode, exists := d["workMode"].(float64)
	if !exists || byte(int8(rawWorkMode)) != 0x00 {
		jsonResp(w, false, "功放校准只能在定频工作模式下进行")
		return
	}
	var points []store.PowerCalibrationPoint
	if err := json.Unmarshal([]byte(r.FormValue("points")), &points); err != nil {
		jsonResp(w, false, "功放校准数据解析失败")
		return
	}
	normalized, err := store.NormalizePowerCalibrationPoints(points)
	if err != nil {
		jsonResp(w, false, err.Error())
		return
	}
	power1 := make([]int, len(normalized))
	power2 := make([]int, len(normalized))
	power1Text := make([]string, len(normalized))
	power2Text := make([]string, len(normalized))
	for i, point := range normalized {
		power1[i] = point.Power1Attenuation
		power2[i] = point.Power2Attenuation
		power1Text[i] = strconv.Itoa(point.Power1Attenuation)
		power2Text[i] = strconv.Itoa(point.Power2Attenuation)
	}
	payload, err := proto.EncodePowerCalibrationPayload(power1, power2)
	if err != nil {
		jsonResp(w, false, err.Error())
		return
	}
	if h.powerCalibration == nil {
		jsonResp(w, false, "功放校准存储未初始化")
		return
	}
	toSave := normalized
	operation := "功放校准(470~790MHz,17频点),功放1衰减=[" + strings.Join(power1Text, ",") +
		"],功放2衰减=[" + strings.Join(power2Text, ",") + "]"
	h.sendSettingWithAck(r, 0x0F, payload, operation, func() error {
		return h.powerCalibration.Save(toSave)
	})
	jsonResp(w, true, "功放校准设置指令已发送")
}

// powerCalibrationData 返回当前已确认的 17 个频点功放校准系数，供弹窗回填。
func (h *Handler) powerCalibrationData(w http.ResponseWriter, r *http.Request) {
	points := store.DefaultPowerCalibrationPoints()
	if h.powerCalibration != nil {
		points = h.powerCalibration.All()
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(points)
}

// updateAttenuation 发射衰减系数（0x16，2 字节小端）。
func (h *Handler) updateAttenuation(w http.ResponseWriter, r *http.Request) {
	value := atoi(r.FormValue("value"))
	if value < 1 || value > 32767 {
		jsonResp(w, false, "发射衰减系数必须在1~32767之间")
		return
	}
	payload := make([]byte, 2)
	binary.LittleEndian.PutUint16(payload, uint16(value))
	h.sendSetting(r, 0x16, payload, false, "发射衰减系数="+strconv.Itoa(value), nil)
	jsonResp(w, true, "发射衰减系数设置指令已发送")
}

func (h *Handler) clearCommunication(w http.ResponseWriter, r *http.Request) {
	h.sendFrame(0x12, []byte{0x01})
	jsonResp(w, true, "通信统计清零指令已发送")
}

func (h *Handler) freqTableList(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(h.freqtable.List())
}

func (h *Handler) freqTableSave(w http.ResponseWriter, r *http.Request) {
	tableId := atoi(r.FormValue("tableId"))
	pointsJson := r.FormValue("pointsJson")
	var points []store.FreqPoint
	if err := json.Unmarshal([]byte(pointsJson), &points); err != nil {
		jsonResp(w, false, "频点数据解析失败")
		return
	}
	h.freqtable.Save(store.FreqTable{TableID: tableId, Points: points})
	jsonResp(w, true, "频表已保存")
}

func (h *Handler) freqTableDelete(w http.ResponseWriter, r *http.Request) {
	tableId := atoi(r.FormValue("tableId"))
	h.freqtable.Delete(tableId)
	jsonResp(w, true, "频表已删除")
}

// messagesJs 对应 Java 的 I18nHandler：返回前端 i18n 字典 window.I18N。
func (h *Handler) messagesJs(w http.ResponseWriter, r *http.Request) {
	dict := i18n.Dict(resolveLang(r))
	b, _ := json.Marshal(dict)
	js := "window.I18N={dict:" + string(b) + ",t:function(k,f,a){var v=this.dict[k];if(v==null||v==='')v=(f==null||f==='')?k:f;if(a&&a.length){for(var i=0;i<a.length;i++){v=v.split('{'+i+'}').join(a[i]);}}return v;}};"
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write([]byte(js))
}

// resolveLang 解析请求语言：lang 查询参数 > app_lang cookie > 默认中文。
func resolveLang(r *http.Request) string {
	if q := r.URL.Query().Get("lang"); q == "en" || q == "zh" {
		return q
	}
	if c, err := r.Cookie("app_lang"); err == nil && c.Value == "en" {
		return "en"
	}
	return "zh"
}

func (h *Handler) ackStatus(w http.ResponseWriter, r *http.Request) {
	hd := h.cache.GetHuiYingData()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"frameMode":  hd.FrameMode,
		"seq":        h.cache.GetHuiYingSeq(),
		"timeoutSeq": h.cache.GetTimeoutSeq(),
		"timeoutTip": h.cache.GetLastTimeout(),
	})
}

func (h *Handler) versionStatus(w http.ResponseWriter, r *http.Request) {
	vd := h.cache.GetVersionData()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"versionSeq":      h.cache.GetVersionSeq(),
		"webVersion":      formatVersion(vd.WEBVersiondata),
		"mcVersion":       formatVersion(vd.MCVersiondata),
		"netVersion":      formatVersion(vd.NETVersiondata),
		"rfVersion":       formatVersion(vd.SPCLVersiondata),
		"basebandVersion": formatVersion(vd.JDCLVersiondata),
	})
}

// updateCode 返回处理「单字节 code 载荷」指令的处理器（0x03/0x04/0x06/0x0B/0x11/0x13/0x14/0x15）。
func (h *Handler) updateCode(frameType byte, param string, min, max int, field string, opName string, writesFile bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := atoi(r.FormValue(param))
		if code < min || code > max {
			jsonResp(w, false, fmt.Sprintf("编码必须在%d~%d之间", min, max))
			return
		}
		var applier func(map[string]interface{})
		if writesFile && field != "" {
			applier = func(d map[string]interface{}) {
				d[field] = float64(code)
			}
		}
		h.sendSetting(r, frameType, []byte{byte(code)}, writesFile, opName+"="+strconv.Itoa(code), applier)
		jsonResp(w, true, opName+"设置指令已发送")
	}
}

// freqPoint 频点（对应 Java FreqPoint，阶段3 完整结构体实现后替换）。
type freqPoint struct {
	pointId   int
	frequency int
}

// buildFreqTablePayload 对应 FreqTableFrame.buildPayload。
func buildFreqTablePayload(tableId int, points []freqPoint) []byte {
	payload := []byte{}
	payload = append(payload, proto.EncodeBcd(tableId, 1)...)
	payload = append(payload, proto.EncodeBcd(len(points), 2)...)
	for _, p := range points {
		payload = append(payload, proto.EncodeBcd(p.pointId, 2)...)
		payload = append(payload, proto.EncodeBcd(p.frequency, 2)...)
	}
	return payload
}

func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func jsonResp(w http.ResponseWriter, success bool, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(map[string]interface{}{"success": success, "message": message})
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// toMapSlice 把结构体切片转成 []map[string]interface{}（键名用 json tag 的小写名），
// 供 html/template 用 {{.name}} 这类小写键访问（结构体字段是大写，模板取不到会导致渲染中断）。
func toMapSlice(v interface{}) []map[string]interface{} {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out []map[string]interface{}
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}
