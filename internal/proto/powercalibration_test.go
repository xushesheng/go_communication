package proto

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestEncodePowerCalibrationAttenuationUsesSignMagnitude(t *testing.T) {
	for _, tc := range []struct {
		value int
		want  byte
	}{
		{value: -64, want: 0xC0},
		{value: -63, want: 0xBF},
		{value: -1, want: 0x81},
		{value: 0, want: 0x00},
		{value: 1, want: 0x01},
		{value: 63, want: 0x3F},
		{value: 64, want: 0x40},
	} {
		got, err := EncodePowerCalibrationAttenuation(tc.value)
		if err != nil {
			t.Errorf("衰减系数 %d 应可编码，实际错误: %v", tc.value, err)
			continue
		}
		if got != tc.want {
			t.Errorf("衰减系数 %d 编码应为 0x%02X，实际为 0x%02X", tc.value, tc.want, got)
		}
	}
	for _, value := range []int{-65, 65} {
		if _, err := EncodePowerCalibrationAttenuation(value); err == nil {
			t.Errorf("衰减系数 %d 超出 -64~64，应拒绝编码", value)
		}
	}
}

func TestEncodePowerCalibrationPayloadPairsFrequencyValuesInOrder(t *testing.T) {
	power1 := make([]int, PowerCalibrationPointCount)
	power2 := make([]int, PowerCalibrationPointCount)
	for i := 0; i < PowerCalibrationPointCount; i++ {
		power1[i] = i - 8
		power2[i] = 16 - i
	}
	payload, err := EncodePowerCalibrationPayload(power1, power2)
	if err != nil {
		t.Fatalf("合法 17 个频点衰减系数应可编码: %v", err)
	}
	want := []byte{
		0x88, 0x10, // 470MHz：功放1=-8、功放2=16
		0x87, 0x0F, // 490MHz：功放1=-7、功放2=15
		0x86, 0x0E, // 510MHz：功放1=-6、功放2=14
		0x85, 0x0D, // 530MHz：功放1=-5、功放2=13
		0x84, 0x0C, // 550MHz：功放1=-4、功放2=12
		0x83, 0x0B, // 570MHz：功放1=-3、功放2=11
		0x82, 0x0A, // 590MHz：功放1=-2、功放2=10
		0x81, 0x09, // 610MHz：功放1=-1、功放2=9
		0x00, 0x08, // 630MHz：功放1=0、功放2=8
		0x01, 0x07, // 650MHz：功放1=1、功放2=7
		0x02, 0x06, // 670MHz：功放1=2、功放2=6
		0x03, 0x05, // 690MHz：功放1=3、功放2=5
		0x04, 0x04, // 710MHz：功放1=4、功放2=4
		0x05, 0x03, // 730MHz：功放1=5、功放2=3
		0x06, 0x02, // 750MHz：功放1=6、功放2=2
		0x07, 0x01, // 770MHz：功放1=7、功放2=1
		0x08, 0x00, // 790MHz：功放1=8、功放2=0
	}
	if !bytes.Equal(payload, want) {
		t.Fatalf("34 字节数据域顺序不符:\n got=% X\nwant=% X", payload, want)
	}

	frame := BuildCommandFrame(0x0F, payload)
	if len(frame) != 47 {
		t.Fatalf("功放校准整帧长度应为 47 字节，实际为 %d", len(frame))
	}
	if got := binary.LittleEndian.Uint16(frame[0:2]); got != 47 {
		t.Errorf("帧长度字段应为 47（0x002F），实际为 %d", got)
	}
	if frame[10] != 0x0F || frame[11] != 0x00 {
		t.Errorf("类型/保留字节应为 0F 00，实际为 %02X %02X", frame[10], frame[11])
	}
	if !bytes.Equal(frame[12:46], want) {
		t.Errorf("整帧中的 34 字节数据域不符: got=% X", frame[12:46])
	}
	if frame[46] != Checksum(0x0F, want) {
		t.Errorf("校验和应为 0x%02X，实际为 0x%02X", Checksum(0x0F, want), frame[46])
	}
}

func TestEncodePowerCalibrationPayloadRejectsInvalidLengthOrValue(t *testing.T) {
	valid := make([]int, PowerCalibrationPointCount)
	if _, err := EncodePowerCalibrationPayload(valid[:16], valid); err == nil {
		t.Error("功放1仅 16 个频点时应拒绝组帧")
	}
	if _, err := EncodePowerCalibrationPayload(valid, valid[:16]); err == nil {
		t.Error("功放2仅 16 个频点时应拒绝组帧")
	}
	valid[16] = -65
	if _, err := EncodePowerCalibrationPayload(valid, make([]int, PowerCalibrationPointCount)); err == nil {
		t.Error("任一频点衰减越界时应拒绝组帧")
	}
}
