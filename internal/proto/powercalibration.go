package proto

import "fmt"

const (
	PowerCalibrationPointCount = 17

	MinPowerCalibrationAttenuation = -64
	MaxPowerCalibrationAttenuation = 64
)

// EncodePowerCalibrationAttenuation 将衰减系数编码为协议 5.17 的单字节字符号位：
// bit7 为符号位（0 正、1 负），低 7 位为绝对值；0 固定编码为 0x00。
func EncodePowerCalibrationAttenuation(value int) (byte, error) {
	if value < MinPowerCalibrationAttenuation || value > MaxPowerCalibrationAttenuation {
		return 0, fmt.Errorf("功放衰减系数必须在%d~%d之间",
			MinPowerCalibrationAttenuation, MaxPowerCalibrationAttenuation)
	}
	if value < 0 {
		return byte(0x80 | -value), nil
	}
	return byte(value), nil
}

// EncodePowerCalibrationPayload 按协议顺序生成 34 字节数据域：
// 470MHz功放1、470MHz功放2、490MHz功放1、490MHz功放2，……，790MHz功放1、790MHz功放2。
func EncodePowerCalibrationPayload(power1, power2 []int) ([]byte, error) {
	if len(power1) != PowerCalibrationPointCount || len(power2) != PowerCalibrationPointCount {
		return nil, fmt.Errorf("功放1和功放2均必须提供%d个频点的衰减系数", PowerCalibrationPointCount)
	}
	payload := make([]byte, 0, PowerCalibrationPointCount*2)
	for i := 0; i < PowerCalibrationPointCount; i++ {
		attenuation1, err := EncodePowerCalibrationAttenuation(power1[i])
		if err != nil {
			return nil, err
		}
		attenuation2, err := EncodePowerCalibrationAttenuation(power2[i])
		if err != nil {
			return nil, err
		}
		payload = append(payload, attenuation1, attenuation2)
	}
	return payload, nil
}
