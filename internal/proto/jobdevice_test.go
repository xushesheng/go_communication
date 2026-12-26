package proto

import "testing"

func TestParseJobDeviceNodeNameAndType(t *testing.T) {
	for _, nodeType := range []byte{0x01, 0x02} {
		payload := make([]byte, 211)
		payload[0] = 0x01
		payload[1] = 0x12
		payload[2] = nodeType

		device := ParseJobDevice(payload)
		if device.NodeName != 0x12 {
			t.Errorf("ParseJobDevice().NodeName = 0x%02X, want 0x12", device.NodeName)
		}
		if device.NodeType != nodeType {
			t.Errorf("ParseJobDevice().NodeType = 0x%02X, want 0x%02X", device.NodeType, nodeType)
		}
		data := device.ToMap()
		if got := data["nodeName"]; got != int8(0x12) {
			t.Errorf("ToMap()[nodeName] = %#v, want %#v", got, int8(0x12))
		}
		if got := data["nodeType"]; got != int8(nodeType) {
			t.Errorf("ToMap()[nodeType] = %#v, want %#v", got, int8(nodeType))
		}
		if _, exists := data["nodeID"]; exists {
			t.Error("ToMap() 不应再写入已取消的节点ID字段")
		}
	}
}
