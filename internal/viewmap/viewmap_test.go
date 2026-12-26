package viewmap

import (
	"os"
	"strconv"
	"testing"

	"com.xsq.goproto/internal/i18n"
)

func TestDescribeSyncSignal(t *testing.T) {
	i18n.Load(os.DirFS("../../i18n"))
	defer i18n.SetLang("zh")

	type syncSignalTestCase struct {
		name      string
		code      byte
		zhLabel   string
		enLabel   string
		color     string
		animation string
	}
	tests := []syncSignalTestCase{
		{name: "未同步", code: 0x00, zhLabel: "未同步", enLabel: "Not synchronized", color: "off"},
		{name: "正在同步", code: 0x01, zhLabel: "正在同步", enLabel: "Synchronizing", color: "blue", animation: "blinking"},
		{name: "同步注册中", code: 0x02, zhLabel: "同步注册中", enLabel: "Registering for synchronization", color: "green", animation: "breathing"},
		{name: "入网成功可传输", code: 0x03, zhLabel: "设备入网成功可数据传输", enLabel: "Device onboarded; data transfer available", color: "green"},
		{name: "同步丢失", code: 0x04, zhLabel: "同步丢失", enLabel: "Synchronization lost", color: "red"},
		{name: "重新同步", code: 0x05, zhLabel: "重新同步", enLabel: "Resynchronizing", color: "yellow", animation: "blinking"},
		{name: "未知数据码", code: 0x06, zhLabel: "未上报", enLabel: "Not reported", color: "white"},
	}

	for _, lang := range []struct {
		code string
		want func(syncSignalTestCase) string
	}{
		{code: "zh", want: func(tc syncSignalTestCase) string {
			return tc.zhLabel
		}},
		{code: "en", want: func(tc syncSignalTestCase) string {
			return tc.enLabel
		}},
	} {
		i18n.SetLang(lang.code)
		for _, tc := range tests {
			t.Run(lang.code+"/"+tc.name, func(t *testing.T) {
				if got := DescribeSyncSignal(tc.code); got != lang.want(tc) {
					t.Errorf("DescribeSyncSignal(0x%02X) = %q, want %q", tc.code, got, lang.want(tc))
				}
				if got := DescribeSyncSignalColor(tc.code); got != tc.color {
					t.Errorf("DescribeSyncSignalColor(0x%02X) = %q, want %q", tc.code, got, tc.color)
				}
				if got := DescribeSyncSignalAnimation(tc.code); got != tc.animation {
					t.Errorf("DescribeSyncSignalAnimation(0x%02X) = %q, want %q", tc.code, got, tc.animation)
				}
			})
		}
	}
}

func TestDescribeNodeTypeAndNormalizeCode(t *testing.T) {
	i18n.Load(os.DirFS("../../i18n"))
	defer i18n.SetLang("zh")

	tests := []struct {
		code       byte
		zhLabel    string
		enLabel    string
		normalized int
	}{
		{code: 0x00, zhLabel: "未上报", enLabel: "Not reported", normalized: 0},
		{code: 0x01, zhLabel: "中心节点", enLabel: "Central node", normalized: 1},
		{code: 0x02, zhLabel: "非中心节点", enLabel: "Non-central node", normalized: 2},
		{code: 0x03, zhLabel: "未上报", enLabel: "Not reported", normalized: 0},
		{code: 0x12, zhLabel: "未上报", enLabel: "Not reported", normalized: 0},
		{code: 0xFF, zhLabel: "未上报", enLabel: "Not reported", normalized: 0},
	}

	for _, code := range []struct {
		lang string
	}{
		{lang: "zh"},
		{lang: "en"},
	} {
		i18n.SetLang(code.lang)
		for _, tc := range tests {
			wantLabel := tc.zhLabel
			if code.lang == "en" {
				wantLabel = tc.enLabel
			}
			t.Run(code.lang+"/0x"+strconv.FormatUint(uint64(tc.code), 16), func(t *testing.T) {
				if got := DescribeNodeType(tc.code); got != wantLabel {
					t.Errorf("DescribeNodeType(0x%02X) = %q, want %q", tc.code, got, wantLabel)
				}
				if got := NormalizeNodeTypeCode(tc.code); got != tc.normalized {
					t.Errorf("NormalizeNodeTypeCode(0x%02X) = %d, want %d", tc.code, got, tc.normalized)
				}
			})
		}
	}
}

func TestFormatNodeNameKeepsBcdDecoding(t *testing.T) {
	for _, tc := range []struct {
		raw  byte
		want string
	}{
		{raw: 0x00, want: "0"},
		{raw: 0x09, want: "9"},
		{raw: 0x12, want: "12"},
		{raw: 0x31, want: "31"},
	} {
		if got := FormatNodeName(tc.raw); got != tc.want {
			t.Errorf("FormatNodeName(0x%02X) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestBuildTopologyUsesNodeNameAsCurrentNode(t *testing.T) {
	data := map[string]interface{}{
		"nodeName": float64(0x12),
		"nodeID":   float64(9),
	}
	result := BuildTopology(data, nil, nil)
	if got := result["currentNodeId"]; got != 12 {
		t.Errorf("currentNodeId = %v, want 12（节点名 0x12 按 BCD 解码）", got)
	}
	nodes, ok := result["topologyNodes"].([]TopologyNodeView)
	if !ok || len(nodes) != 1 {
		t.Fatalf("topologyNodes = %#v, want one current node", result["topologyNodes"])
	}
	if nodes[0].NodeID != 12 || !nodes[0].Current {
		t.Errorf("当前节点 = %#v, want NodeID=12 Current=true", nodes[0])
	}
}
