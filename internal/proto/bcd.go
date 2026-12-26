package proto

import (
	"strconv"
	"strings"
)

// DecodeBcdByte 对应 ValueCode.decodeBcdByte：单字节 BCD 解码，非 BCD 时返回原始无符号值。
func DecodeBcdByte(b byte) int {
	u := UnsignedByte(b)
	high := (u >> 4) & 0x0F
	low := u & 0x0F
	if high > 9 || low > 9 {
		return u
	}
	return high*10 + low
}

// EncodeBcdInt 把十进制值编码为 BCD 后组合成有符号 int32（用于写回 workparam.json 的 BCD 字段）。
func EncodeBcdInt(value, byteCount int) int32 {
	b := EncodeBcd(value, byteCount)
	var v uint32
	for _, x := range b {
		v = v<<8 | uint32(x)
	}
	return int32(v)
}

// DecodeBcdInt 对应 ValueCode.decodeBcdIntValue：多字节 BCD 解码（hex 表示即 BCD 数字串）。
func DecodeBcdInt(raw uint32, byteCount int) int {
	hexStr := strings.ToUpper(strconv.FormatUint(uint64(raw), 16))
	expected := byteCount * 2
	for len(hexStr) < expected {
		hexStr = "0" + hexStr
	}
	for _, c := range hexStr {
		if c > '9' {
			return int(int32(raw)) // 有符号，与 Java (int) unsignedValue 一致（0xFFFFFFFF → -1）
		}
	}
	trimmed := strings.TrimLeft(hexStr, "0")
	if trimmed == "" {
		return 0
	}
	v, _ := strconv.Atoi(trimmed)
	return v
}
