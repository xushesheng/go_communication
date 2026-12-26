package viewmap

import (
	"fmt"
	"strconv"
	"strings"

	"com.xsq.goproto/internal/i18n"
	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
)

// 显示格式化：对应 Java 的 ViewMap + ValueCode（中文标签先硬编码，i18n 阶段7 接入）。

func FormatIpv4(b1, b2, b3, b4 byte) string {
	return fmt.Sprintf("%d.%d.%d.%d", proto.UnsignedByte(b1), proto.UnsignedByte(b2), proto.UnsignedByte(b3), proto.UnsignedByte(b4))
}

func FormatNodeName(b byte) string {
	return strconv.Itoa(proto.DecodeBcdByte(b))
}

func DescribeNodeType(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return i18n.T("central_node")
	case 0x02:
		return i18n.T("non_central_node")
	default:
		return i18n.T("not_reported")
	}
}

// NormalizeNodeTypeCode 返回节点类型的有效代码；未知值返回 0，避免误选中心节点。
func NormalizeNodeTypeCode(b byte) int {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return 1
	case 0x02:
		return 2
	default:
		return 0
	}
}

func FormatNodeId(b byte) string {
	return fmt.Sprintf("%02X", proto.UnsignedByte(b))
}

func IsMainStation(siteAttribute byte) bool {
	return proto.UnsignedByte(siteAttribute) == 0x01
}

func DescribeSiteAttribute(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return i18n.T("master_station")
	case 0x02:
		return i18n.T("slave_station")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeSyncSignal(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x00:
		return i18n.T("not_synchronized")
	case 0x01:
		return i18n.T("synchronizing")
	case 0x02:
		return i18n.T("synchronization_registering")
	case 0x03:
		return i18n.T("device_onboarded_data_transfer_available")
	case 0x04:
		return i18n.T("synchronization_lost")
	case 0x05:
		return i18n.T("resynchronizing")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeLinkQuality(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return i18n.T("excellent_link_quality")
	case 0x02:
		return i18n.T("good_link_quality")
	case 0x03:
		return i18n.T("average_link_quality")
	case 0x04:
		return i18n.T("relatively_poor_link_quality")
	case 0x05:
		return i18n.T("poor_link_quality")
	case 0x06:
		return i18n.T("no_link")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeFaultSignal(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return i18n.T("normal")
	case 0x02:
		return i18n.T("fault")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeSilent(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return i18n.T("radiation")
	case 0x02:
		return i18n.T("silent")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeBandwidth(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x00:
		return "20M"
	case 0x01:
		return "10M"
	case 0x02:
		return "5M"
	default:
		return i18n.T("not_reported")
	}
}

func DescribePowerSetting(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return i18n.T("high")
	case 0x02:
		return i18n.T("medium")
	case 0x03:
		return i18n.T("low")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeEncryption(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x00:
		return i18n.T("no_encryption")
	case 0x01:
		return "DES"
	default:
		return i18n.T("not_reported")
	}
}

func DescribeWorkMode(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x00:
		return i18n.T("fixed_frequency")
	case 0x01:
		return i18n.T("adaptive_frequency_selection")
	case 0x02:
		return i18n.T("adaptive_frequency_hopping")
	case 0x03:
		return i18n.T("non_adaptive_frequency_hopping")
	default:
		return i18n.T("not_reported")
	}
}

func DescribeModuleStatus(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x00:
		return i18n.T("not_running")
	case 0x01:
		return i18n.T("normal")
	case 0x02:
		return i18n.T("fault_overtemperature")
	default:
		return i18n.T("not_reported")
	}
}

func FormatFrequency(raw int32) string {
	if raw == 0 {
		return "--"
	}
	return fmt.Sprintf("%d MHz", proto.DecodeBcdInt(uint32(raw), 4))
}

func FormatFrequencyValue(raw int32) string {
	if raw == 0 {
		return ""
	}
	return strconv.Itoa(proto.DecodeBcdInt(uint32(raw), 4))
}

func ResolveMinThreshold(raw int32) int {
	v := proto.DecodeBcdInt(uint32(raw), 4)
	if v > 0 {
		return v
	}
	return 470
}

func ResolveMaxThreshold(raw int32) int {
	v := proto.DecodeBcdInt(uint32(raw), 4)
	if v > 0 {
		return v
	}
	return 798
}

// FormatTemperature 温度：4 位 BCD，最高位为符号（0=正，非0=负）。
func FormatTemperature(raw uint16) string {
	if raw == 0 {
		return "--"
	}
	sign := (raw >> 12) & 0x0F
	d1 := (raw >> 8) & 0x0F
	d2 := (raw >> 4) & 0x0F
	d3 := raw & 0x0F
	if d1 > 9 || d2 > 9 || d3 > 9 {
		return fmt.Sprintf("0x%04X", raw)
	}
	digits := fmt.Sprintf("%d%d%d", d1, d2, d3)
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		digits = "0"
	}
	prefix := ""
	if sign != 0 {
		prefix = "-"
	}
	return prefix + digits + " ℃"
}

func FormatMetric(b byte, unit string) string {
	u := proto.UnsignedByte(b)
	if u == 0 {
		return "--"
	}
	return fmt.Sprintf("%d %s", proto.DecodeBcdByte(b), unit)
}

// 颜色（对应 ViewMap 的 describeXxxColor）。
func DescribeSyncSignalColor(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x00:
		return "off"
	case 0x01:
		return "blue"
	case 0x02, 0x03:
		return "green"
	case 0x04:
		return "red"
	case 0x05:
		return "yellow"
	default:
		return "white"
	}
}

// DescribeSyncSignalAnimation 返回同步灯动效：正在同步和重新同步为闪烁，同步注册中为呼吸灯。
func DescribeSyncSignalAnimation(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01, 0x05:
		return "blinking"
	case 0x02:
		return "breathing"
	default:
		return ""
	}
}

func DescribeLinkQualityColor(b byte) string {
	switch proto.UnsignedByte(b) {
	case 0x01:
		return "green"
	case 0x02:
		return "cyan"
	case 0x03:
		return "blue"
	case 0x04:
		return "yellow"
	case 0x05:
		return "red"
	case 0x06:
		return "off"
	default:
		return "white"
	}
}

func DescribeFaultSignalColor(b byte) string {
	if proto.UnsignedByte(b) == 0x01 {
		return "green"
	}
	if proto.UnsignedByte(b) == 0x02 {
		return "red"
	}
	return "white"
}

func DescribeSilentColor(b byte) string {
	if proto.UnsignedByte(b) == 0x02 {
		return "red"
	}
	return "off"
}

func DescribeModuleStatusColor(b byte) string {
	if proto.UnsignedByte(b) == 0x01 {
		return "green"
	}
	if proto.UnsignedByte(b) == 0x02 {
		return "red"
	}
	return "off"
}

func DescribeCurrentFrequency(workMode byte, fixed, adaMin, adaMax, notAdaHop int32) string {
	switch proto.UnsignedByte(workMode) {
	case 0x00:
		return i18n.T("fixed_frequency_2") + FormatFrequency(fixed)
	case 0x01:
		return i18n.T("adaptive_frequency_selection_operating_acc")
	case 0x02:
		return i18n.T("adaptive_frequency_hopping_2") + FormatFrequency(adaMin) + " ~ " + FormatFrequency(adaMax)
	case 0x03:
		return i18n.T("non_adaptive_frequency_hopping_2") + "频表" + strconv.Itoa(proto.DecodeBcdByte(byte(notAdaHop)))
	default:
		return i18n.T("not_reported")
	}
}

func DescribeThresholdRange(minRaw, maxRaw int32) string {
	return fmt.Sprintf("%d MHz ~ %d MHz", ResolveMinThreshold(minRaw), ResolveMaxThreshold(maxRaw))
}

func FormatNetworkName(b byte) string {
	return "wnet" + strconv.Itoa(proto.DecodeBcdByte(b))
}

// ModuleMetric 对应 ViewMap.ModuleMetricView：单个模块的温/压/流指标。
type ModuleMetric struct {
	Name             string `json:"name"`
	Status           string `json:"status"`
	StatusColor      string `json:"statusColor"`
	Temperature      string `json:"temperature"`
	Voltage          string `json:"voltage"`
	Current          string `json:"current"`
	TemperatureAlarm bool   `json:"temperatureAlarm"`
	VoltageAlarm     bool   `json:"voltageAlarm"`
	CurrentAlarm     bool   `json:"currentAlarm"`
	TemperatureRange string `json:"temperatureRange"`
	VoltageRange     string `json:"voltageRange"`
	CurrentRange     string `json:"currentRange"`
}

// BuildModuleMetrics 从松散 map 构建 6 个模块指标，并按阈值配置判定温/压/流越限。
func BuildModuleMetrics(d map[string]interface{}, cfg *store.ThresholdConfig) []ModuleMetric {
	one := func(key, name, infoKey, tempKey, voltKey, electKey string) ModuleMetric {
		info := byteField(d, infoKey)
		tempRaw := uint16(int16Field(d, tempKey))
		voltRaw := byteField(d, voltKey)
		electRaw := byteField(d, electKey)
		m := ModuleMetric{
			Name:        name,
			Status:      DescribeModuleStatus(info),
			StatusColor: DescribeModuleStatusColor(info),
			Temperature: FormatTemperature(tempRaw),
			Voltage:     FormatMetric(voltRaw, "V"),
			Current:     FormatMetric(electRaw, "mA"),
		}
		if cfg != nil {
			if mt := cfg.FindByKey(key); mt != nil {
				m.TemperatureRange = mt.Temperature.Describe()
				m.VoltageRange = mt.Voltage.Describe()
				m.CurrentRange = mt.Current.Describe()
				if tv, ok := temperatureValue(tempRaw); ok {
					pv := &tv
					m.TemperatureAlarm = mt.Temperature.IsOutOfRange(pv)
				}
				if vv, ok := metricValue(voltRaw); ok {
					pv := &vv
					m.VoltageAlarm = mt.Voltage.IsOutOfRange(pv)
				}
				if cv, ok := metricValue(electRaw); ok {
					pv := &cv
					m.CurrentAlarm = mt.Current.IsOutOfRange(pv)
				}
			}
		}
		return m
	}
	return []ModuleMetric{
		one("channel", i18n.T("channel_module"), "channelInfo", "channelTemp", "channelVolt", "channelElect"),
		one("rf", i18n.T("rf_module"), "rfinfo", "rftemp", "rfvolt", "rfelect"),
		one("based", i18n.T("baseband_module"), "basedInfo", "basedTemp", "basedVolt", "basedElect"),
		one("power1", i18n.T("power_amplifier_1"), "power1Info", "power1Temp", "power1Volt", "power1Elect"),
		one("power2", i18n.T("power_amplifier_2"), "power2Info", "power2Temp", "power2Volt", "power2Elect"),
		one("powerModule", i18n.T("power_module"), "powerModuleInfo", "powerModuleTemp", "powerModuleVolt", "powerModuleElect"),
	}
}

// temperatureValue 温度 BCD 数值解码（含符号位），返回 (数值, 是否有效)。
func temperatureValue(raw uint16) (float64, bool) {
	if raw == 0 {
		return 0, false
	}
	sign := (raw >> 12) & 0x0F
	d1 := (raw >> 8) & 0x0F
	d2 := (raw >> 4) & 0x0F
	d3 := raw & 0x0F
	if d1 > 9 || d2 > 9 || d3 > 9 {
		return 0, false
	}
	v := float64(d1*100 + d2*10 + d3)
	if sign != 0 {
		v = -v
	}
	return v, true
}

// metricValue 电压/电流 BCD 数值解码，返回 (数值, 是否有效)。
func metricValue(raw byte) (float64, bool) {
	if proto.UnsignedByte(raw) == 0 {
		return 0, false
	}
	return float64(proto.DecodeBcdByte(raw)), true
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
