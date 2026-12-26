package proto

import "encoding/binary"

import "strconv"

// 帧头：12 字节，长度/目的/源/发送/同步均为小端。
type FrameHeader struct {
	Length  uint16 // 帧长度（小端）
	Res     uint16 // 目的 ID（小端）
	RecID   uint16 // 源 ID（小端）
	SendID  uint16 // 发送 ID（小端）
	Syn     uint16 // 同步（小端）
	Mode    byte   // 帧类型
	Reserve byte   // 保留/计数
}

func ParseHeader(b []byte) FrameHeader {
	return FrameHeader{
		Length:  binary.LittleEndian.Uint16(b[0:2]),
		Res:     binary.LittleEndian.Uint16(b[2:4]),
		RecID:   binary.LittleEndian.Uint16(b[4:6]),
		SendID:  binary.LittleEndian.Uint16(b[6:8]),
		Syn:     binary.LittleEndian.Uint16(b[8:10]),
		Mode:    b[10],
		Reserve: b[11],
	}
}

// 帧类型
const (
	ModeVersion  = 0x10 // 版本上报
	ModeWorkMode = 0x20 // 工作模式查询返回
	ModeSNR      = 0x50 // 信噪比上报
)

// 帧长度
const (
	ACKFrameLength        = 13
	VersionFrameLength    = 18
	SNRFrameLength        = 17
	WorkModeFrameLength   = 224
	WorkModePayloadOffset = 12
	WorkModePayloadLength = 211
)

// ACK 帧尾标志
const (
	FrameEndACK  = 0x30 // 设置成功
	FrameEndNACK = 0x40 // 设置失败
)

// Checksum 校验和：mode XOR payload 各字节（与 Java calculateChecksum 一致）。
func Checksum(mode byte, payload []byte) byte {
	c := mode
	for _, b := range payload {
		c ^= b
	}
	return c
}

// BuildCommandFrame 对应 Java 各 handler 的 sendFrame：构建 12 字节头 + 载荷 + 1 字节校验和的指令帧。
// 帧头（小端）：length、res=0x0000、rec=0x0B00、send=0x0C00、syn=0xFFF5、type、cnt=0x00。
func BuildCommandFrame(frameType byte, payload []byte) []byte {
	totalLength := 13 + len(payload)
	checksum := Checksum(frameType, payload)
	frame := make([]byte, totalLength)
	binary.LittleEndian.PutUint16(frame[0:2], uint16(totalLength))
	binary.LittleEndian.PutUint16(frame[2:4], 0x0000)
	binary.LittleEndian.PutUint16(frame[4:6], 0x0B00)
	binary.LittleEndian.PutUint16(frame[6:8], 0x0C00)
	binary.LittleEndian.PutUint16(frame[8:10], 0xFFF5)
	frame[10] = frameType
	frame[11] = 0x00
	copy(frame[12:], payload)
	frame[totalLength-1] = checksum
	return frame
}

// UnsignedByte 对应 ValueCode.unsignedByte：byte 转 0~255。
func UnsignedByte(b byte) int {
	return int(b) & 0xFF
}

// EncodeBcd 对应 ValueCode.encodeBcdValue：十进制值编码为 byteCount 字节的 BCD。
func EncodeBcd(value, byteCount int) []byte {
	digits := strconv.Itoa(value)
	expected := byteCount * 2
	for len(digits) < expected {
		digits = "0" + digits
	}
	result := make([]byte, byteCount)
	for i := 0; i < byteCount; i++ {
		high := int(digits[i*2] - '0')
		low := int(digits[i*2+1] - '0')
		result[i] = byte((high << 4) | low)
	}
	return result
}
