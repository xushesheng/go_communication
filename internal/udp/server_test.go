package udp

import (
	"encoding/binary"
	"reflect"
	"testing"

	"com.xsq.goproto/internal/store"
)

func calibrationResponseFrame(mode byte) []byte {
	frame := make([]byte, 13)
	binary.LittleEndian.PutUint16(frame[0:2], 13)
	binary.LittleEndian.PutUint16(frame[8:10], 0xFFF5)
	frame[10] = mode
	frame[11] = 0x00
	frame[12] = mode
	return frame
}

func TestCalibrationPendingSettingPersistsOnACKOnly(t *testing.T) {
	dir := t.TempDir()
	workparam := store.NewWorkParamStore(dir)
	powerCalibration := store.NewPowerCalibrationStore(dir)
	pending := store.NewWorkParamPendingSetting()
	cache := NewCache()
	srv := NewServer(cache, nil, workparam, pending, &store.OperationLogService{})

	ackValues := store.DefaultPowerCalibrationPoints()
	ackValues[0].Power1Attenuation = -64
	ackValues[0].Power2Attenuation = 64
	ackValues[16].Power1Attenuation = 64
	ackValues[16].Power2Attenuation = -64
	pending.SetAck(func() error {
		return powerCalibration.Save(ackValues)
	}, "admin", "管理员", "功放校准")

	srv.handleFrame(calibrationResponseFrame(0x30))

	if got := powerCalibration.All(); !reflect.DeepEqual(got, ackValues) {
		t.Fatalf("收到 ACK 后应保存待确认的功放校准值:\n got=%+v\nwant=%+v", got, ackValues)
	}

	nackValues := store.DefaultPowerCalibrationPoints()
	nackValues[1].Power1Attenuation = 10
	nackValues[1].Power2Attenuation = -10
	pending.SetAck(func() error {
		return powerCalibration.Save(nackValues)
	}, "admin", "管理员", "功放校准")

	srv.handleFrame(calibrationResponseFrame(0x40))

	if got := powerCalibration.All(); !reflect.DeepEqual(got, ackValues) {
		t.Fatalf("收到 NACK 后不应改写已确认的功放校准值:\n got=%+v\nwant=%+v", got, ackValues)
	}
	if task := pending.Consume(); task != nil {
		t.Errorf("收到 NACK 后待确认任务应已丢弃，实际仍存在: %+v", task)
	}
}
