package proto

import (
	"encoding/binary"
	"strconv"
)

// JobDevice 对应 Java 的 dto_udp.JobDevice：工作模式查询返回帧(0x20)的 211 字节载荷。
// 字节偏移与 Java 的 gongzuoModeBackData 解析逐一对应：
//
//	1 字节字段直接取；2 字节字段(跳频速率/各模块温度)与 4 字节字段(频率/阈值)为大端。
type JobDevice struct {
	SiteAttribute          byte
	NodeName               byte
	NodeType               byte
	IPB1, IPB2, IPB3, IPB4 byte
	YMB1, YMB2, YMB3, YMB4 byte
	WGB1, WGB2, WGB3, WGB4 byte
	HopRate                uint16
	SynSignal              byte
	LinkQuality            byte
	FaultSignal            byte
	Silent                 byte
	AllSlient              byte
	ChannelInfo            byte
	ChannelTemp            uint16
	ChannelVolt            byte
	ChannelElect           byte
	RFInfo                 byte
	RFTemp                 uint16
	RFVolt                 byte
	RFElect                byte
	BasedInfo              byte
	BasedTemp              uint16
	BasedVolt              byte
	BasedElect             byte
	Power1Info             byte
	Power1Temp             uint16
	Power1Volt             byte
	Power1Elect            byte
	Power2Info             byte
	Power2Temp             uint16
	Power2Volt             byte
	Power2Elect            byte
	PowerModuleInfo        byte
	PowerModuleTemp        uint16
	PowerModuleVolt        byte
	PowerModuleElect       byte
	BandwidthSet           byte
	PowerSet               byte
	Encryption             byte
	WorkMode               byte
	FixedFrequency         uint32
	AdaHopMinFre           uint32
	AdaHopMaxFre           uint32
	NotAdaHopFre           byte
	ComNetName             byte
	MinFreThreshold        uint32
	MaxFreThreshold        uint32
	Modulation             byte
	OnlineNodeSum          byte
	ComDataSum             byte
	ComDataBER             byte
	ComDataPLP             byte
	NodeConnect            [128]byte
}

// ParseJobDevice 按字节偏移解析 211 字节载荷（与 Java 的 ByteBuffer.wrap(systemJobDevice, off, n).get() 一致）。
func ParseJobDevice(p []byte) JobDevice {
	var d JobDevice
	d.SiteAttribute = p[0]
	d.NodeName = p[1]
	d.NodeType = p[2]
	d.IPB1, d.IPB2, d.IPB3, d.IPB4 = p[3], p[4], p[5], p[6]
	d.YMB1, d.YMB2, d.YMB3, d.YMB4 = p[7], p[8], p[9], p[10]
	d.WGB1, d.WGB2, d.WGB3, d.WGB4 = p[11], p[12], p[13], p[14]
	d.HopRate = binary.BigEndian.Uint16(p[15:17])
	d.SynSignal = p[17]
	d.LinkQuality = p[18]
	d.FaultSignal = p[19]
	d.Silent = p[20]
	d.AllSlient = p[21]
	d.ChannelInfo = p[22]
	d.ChannelTemp = binary.BigEndian.Uint16(p[23:25])
	d.ChannelVolt = p[25]
	d.ChannelElect = p[26]
	d.RFInfo = p[27]
	d.RFTemp = binary.BigEndian.Uint16(p[28:30])
	d.RFVolt = p[30]
	d.RFElect = p[31]
	d.BasedInfo = p[32]
	d.BasedTemp = binary.BigEndian.Uint16(p[33:35])
	d.BasedVolt = p[35]
	d.BasedElect = p[36]
	d.Power1Info = p[37]
	d.Power1Temp = binary.BigEndian.Uint16(p[38:40])
	d.Power1Volt = p[40]
	d.Power1Elect = p[41]
	d.Power2Info = p[42]
	d.Power2Temp = binary.BigEndian.Uint16(p[43:45])
	d.Power2Volt = p[45]
	d.Power2Elect = p[46]
	d.PowerModuleInfo = p[47]
	d.PowerModuleTemp = binary.BigEndian.Uint16(p[48:50])
	d.PowerModuleVolt = p[50]
	d.PowerModuleElect = p[51]
	d.BandwidthSet = p[52]
	d.PowerSet = p[53]
	d.Encryption = p[54]
	d.WorkMode = p[55]
	d.FixedFrequency = binary.BigEndian.Uint32(p[56:60])
	d.AdaHopMinFre = binary.BigEndian.Uint32(p[60:64])
	d.AdaHopMaxFre = binary.BigEndian.Uint32(p[64:68])
	d.NotAdaHopFre = p[68]
	d.ComNetName = p[69]
	d.MinFreThreshold = binary.BigEndian.Uint32(p[70:74])
	d.MaxFreThreshold = binary.BigEndian.Uint32(p[74:78])
	d.Modulation = p[78]
	d.OnlineNodeSum = p[79]
	d.ComDataSum = p[80]
	d.ComDataBER = p[81]
	d.ComDataPLP = p[82]
	copy(d.NodeConnect[:], p[83:211])
	return d
}

// ToMap 把 JobDevice 转换为 workparam.json 的松散 map。
// 字段名与 workparam.json 一致；字节/双字节/四字节字段按有符号值存储（与 Java 的 byte/short/int 一致）。
func (d JobDevice) ToMap() map[string]interface{} {
	m := map[string]interface{}{}
	m["siteAttribute"] = int8(d.SiteAttribute)
	m["nodeName"] = int8(d.NodeName)
	m["nodeType"] = int8(d.NodeType)
	m["ip_B1"], m["ip_B2"], m["ip_B3"], m["ip_B4"] = int8(d.IPB1), int8(d.IPB2), int8(d.IPB3), int8(d.IPB4)
	m["ym_B1"], m["ym_B2"], m["ym_B3"], m["ym_B4"] = int8(d.YMB1), int8(d.YMB2), int8(d.YMB3), int8(d.YMB4)
	m["wg_B1"], m["wg_B2"], m["wg_B3"], m["wg_B4"] = int8(d.WGB1), int8(d.WGB2), int8(d.WGB3), int8(d.WGB4)
	m["hopRate"] = int16(d.HopRate)
	m["synSignal"] = int8(d.SynSignal)
	m["linkQuality"] = int8(d.LinkQuality)
	m["faultSignal"] = int8(d.FaultSignal)
	m["silent"] = int8(d.Silent)
	m["allSlient"] = int8(d.AllSlient)
	m["channelInfo"] = int8(d.ChannelInfo)
	m["channelTemp"] = int16(d.ChannelTemp)
	m["channelVolt"] = int8(d.ChannelVolt)
	m["channelElect"] = int8(d.ChannelElect)
	m["rfinfo"] = int8(d.RFInfo)
	m["rftemp"] = int16(d.RFTemp)
	m["rfvolt"] = int8(d.RFVolt)
	m["rfelect"] = int8(d.RFElect)
	m["basedInfo"] = int8(d.BasedInfo)
	m["basedTemp"] = int16(d.BasedTemp)
	m["basedVolt"] = int8(d.BasedVolt)
	m["basedElect"] = int8(d.BasedElect)
	m["power1Info"] = int8(d.Power1Info)
	m["power1Temp"] = int16(d.Power1Temp)
	m["power1Volt"] = int8(d.Power1Volt)
	m["power1Elect"] = int8(d.Power1Elect)
	m["power2Info"] = int8(d.Power2Info)
	m["power2Temp"] = int16(d.Power2Temp)
	m["power2Volt"] = int8(d.Power2Volt)
	m["power2Elect"] = int8(d.Power2Elect)
	m["powerModuleInfo"] = int8(d.PowerModuleInfo)
	m["powerModuleTemp"] = int16(d.PowerModuleTemp)
	m["powerModuleVolt"] = int8(d.PowerModuleVolt)
	m["powerModuleElect"] = int8(d.PowerModuleElect)
	m["bandwidthSet"] = int8(d.BandwidthSet)
	m["powerSet"] = int8(d.PowerSet)
	m["encryption"] = int8(d.Encryption)
	m["workMode"] = int8(d.WorkMode)
	m["fixedFrequency"] = int32(d.FixedFrequency)
	m["adaHopMinFre"] = int32(d.AdaHopMinFre)
	m["adaHopMaxFre"] = int32(d.AdaHopMaxFre)
	m["notAdaHopFre"] = int8(d.NotAdaHopFre)
	m["comNetName"] = int8(d.ComNetName)
	m["minFreThreshold"] = int32(d.MinFreThreshold)
	m["maxFreThreshold"] = int32(d.MaxFreThreshold)
	m["modulation"] = int8(d.Modulation)
	m["onlineNodeSum"] = int8(d.OnlineNodeSum)
	m["comDataSum"] = int8(d.ComDataSum)
	m["comDataBER"] = int8(d.ComDataBER)
	m["comDataPLP"] = int8(d.ComDataPLP)
	for i := 0; i < 128; i++ {
		m["nodeConnect"+strconv.Itoa(i+1)] = int8(d.NodeConnect[i])
	}
	return m
}
