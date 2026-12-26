package proto

// HuiYingData 对应 Java 的应答帧（ACK/NACK，13 字节）。
type HuiYingData struct {
	FrameHead    uint16
	FrameRes     uint16
	FrameRecID   uint16
	FrameSendID  uint16
	FrameSyn     uint16
	FrameMode    byte
	FrameReserve byte
	FrameEnd     byte
}

// VersionreportData 对应 Java 的版本上报帧（0x10，18 字节）。
type VersionreportData struct {
	FrameHead      uint16
	FrameRes       uint16
	FrameRecID     uint16
	FrameSendID    uint16
	FrameSyn       uint16
	FrameMode      byte
	FrameReserve   byte
	WEBVersiondata byte
	MCVersiondata  byte
	NETVersiondata byte
	SPCLVersiondata byte
	JDCLVersiondata byte
	FrameEnd       byte
}

// WeiZhiData 对应 Java 的未知数据帧。
type WeiZhiData struct {
	FrameHead uint16
}

// GongZuoModeBackData 对应 Java 的工作模式查询返回（0x20，224 字节）。
type GongZuoModeBackData struct {
	FrameHead    uint16
	FrameRes     uint16
	FrameRecID   uint16
	FrameSendID  uint16
	FrameSyn     uint16
	FrameMode    byte
	FrameReserve byte
	FrameEnd     byte
	SystemJobDevices []JobDevice
}
