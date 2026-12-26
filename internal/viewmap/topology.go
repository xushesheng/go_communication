package viewmap

import (
	"strconv"

	"com.xsq.goproto/internal/i18n"
	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
)

// TopologyLinkView 拓扑链路视图（Java TopologyLinkView）。
type TopologyLinkView struct {
	FromNodeId      int    `json:"fromNodeId"`
	ToNodeId        int    `json:"toNodeId"`
	FromLabel       string `json:"fromLabel"`
	ToLabel         string `json:"toLabel"`
	RelationLabel   string `json:"relationLabel"`
	SnrForward      *int   `json:"snrForward"`
	SnrReverse      *int   `json:"snrReverse"`
	SnrForwardLabel string `json:"snrForwardLabel"`
	SnrReverseLabel string `json:"snrReverseLabel"`
	SnrQuality      string `json:"snrQuality"`
}

// TopologyNodeView 拓扑节点视图（Java TopologyNodeView）。
type TopologyNodeView struct {
	NodeID  int    `json:"nodeId"`
	Label   string `json:"label"`
	Current bool   `json:"current"`
	Linked  bool   `json:"linked"`
}

// 信噪比格式化常量（Java SnrFormat）。
const snrFailed = -128
const snrGoodDb = 20
const snrWarnDb = 10

func snrIsFailed(db *int) bool {
	return db == nil || *db <= snrFailed
}

func snrLabel(db *int) string {
	if snrIsFailed(db) {
		return "--"
	}
	return strconv.Itoa(*db) + " dB"
}

func snrQuality(forward, reverse *int, threshold *store.SnrThreshold) string {
	var min *int
	if !snrIsFailed(forward) {
		min = forward
	}
	if !snrIsFailed(reverse) {
		if min == nil || *reverse < *min {
			min = reverse
		}
	}
	if min == nil {
		return "unknown"
	}
	goodDb, warnDb := snrGoodDb, snrWarnDb
	if threshold != nil {
		goodDb = threshold.ResolveGoodDb()
		warnDb = threshold.ResolveWarnDb()
	}
	if *min >= goodDb {
		return "good"
	}
	if *min >= warnDb {
		return "warn"
	}
	return "bad"
}

// applySnr 把一条上报记录按本链路方向填入（Java TopologyLinkView.applySnr）。
func (l *TopologyLinkView) applySnr(report *store.SnrReport, threshold *store.SnrThreshold) {
	if report == nil {
		l.SnrForward = nil
		l.SnrReverse = nil
		l.SnrForwardLabel = snrLabel(nil)
		l.SnrReverseLabel = snrLabel(nil)
		l.SnrQuality = snrQuality(nil, nil, threshold)
		return
	}
	forwardIsAB := report.NodeA == l.FromNodeId
	var fwd, rev int
	if forwardIsAB {
		fwd, rev = report.SnrAB, report.SnrBA
	} else {
		fwd, rev = report.SnrBA, report.SnrAB
	}
	l.SnrForward = &fwd
	l.SnrReverse = &rev
	l.SnrForwardLabel = snrLabel(&fwd)
	l.SnrReverseLabel = snrLabel(&rev)
	l.SnrQuality = snrQuality(&fwd, &rev, threshold)
}

// BuildTopology 从松散 map 解码 32×32 连接矩阵并构建拓扑模型（Java TopologyModelBuilder）。
func BuildTopology(d map[string]interface{}, snrMap map[string]store.SnrReport, threshold *store.SnrThreshold) map[string]interface{} {
	// 协议取消节点ID字段后，当前节点编号改由节点名（BCD 解码后的 0～31）确定。
	currentNodeId := normalizeNodeId(byte(proto.DecodeBcdByte(byteField(d, "nodeName"))))
	links := decodeTopologyLinks(d)
	nodes := buildTopologyNodes(links, currentNodeId)
	applySnrToLinks(links, snrMap, threshold)
	onlineNodeCount := resolveOnlineNodeCount(d, len(nodes))
	return map[string]interface{}{
		"currentNodeId":      currentNodeId,
		"onlineNodeCount":    onlineNodeCount,
		"displayedNodeCount": len(nodes),
		"connectionCount":    len(links),
		"topologyNodes":      nodes,
		"topologyLinks":      links,
	}
}

func decodeTopologyLinks(d map[string]interface{}) []TopologyLinkView {
	matrix := extractNodeConnectBytes(d)
	links := make([]TopologyLinkView, 0)
	for from := 0; from < 32; from++ {
		for to := from + 1; to < 32; to++ {
			if isConnectionBitSet(matrix, from, to) {
				links = append(links, TopologyLinkView{
					FromNodeId:    from,
					ToNodeId:      to,
					FromLabel:     i18n.T("node") + strconv.Itoa(from),
					ToLabel:       i18n.T("node") + strconv.Itoa(to),
					RelationLabel: i18n.T("node") + strconv.Itoa(from) + " ↔ 节点" + strconv.Itoa(to),
					SnrQuality:    "unknown",
				})
			}
		}
	}
	return links
}

func buildTopologyNodes(links []TopologyLinkView, currentNodeId int) []TopologyNodeView {
	seen := map[int]bool{}
	if currentNodeId >= 0 {
		seen[currentNodeId] = true
	}
	for _, l := range links {
		seen[l.FromNodeId] = true
		seen[l.ToNodeId] = true
	}
	var ids []int
	for i := 0; i < 32; i++ {
		if seen[i] {
			ids = append(ids, i)
		}
	}
	var nodes []TopologyNodeView
	for _, id := range ids {
		linked := id == currentNodeId
		for _, l := range links {
			if l.FromNodeId == id || l.ToNodeId == id {
				linked = true
				break
			}
		}
		nodes = append(nodes, TopologyNodeView{NodeID: id, Label: i18n.T("node") + strconv.Itoa(id), Current: id == currentNodeId, Linked: linked})
	}
	return nodes
}

func applySnrToLinks(links []TopologyLinkView, snrMap map[string]store.SnrReport, threshold *store.SnrThreshold) {
	for i := range links {
		l := &links[i]
		report, ok := snrMap[snrKey(l.FromNodeId, l.ToNodeId)]
		if !ok {
			l.applySnr(nil, threshold)
		} else {
			l.applySnr(&report, threshold)
		}
	}
}

func snrKey(nodeA, nodeB int) string {
	if nodeA < nodeB {
		return strconv.Itoa(nodeA) + "-" + strconv.Itoa(nodeB)
	}
	return strconv.Itoa(nodeB) + "-" + strconv.Itoa(nodeA)
}

func resolveOnlineNodeCount(d map[string]interface{}, displayedNodeCount int) int {
	decoded := proto.DecodeBcdByte(byteField(d, "onlineNodeSum"))
	if decoded > 0 && decoded <= 32 {
		return decoded
	}
	raw := proto.UnsignedByte(byteField(d, "onlineNodeSum"))
	if raw > 0 && raw <= 32 {
		return raw
	}
	if displayedNodeCount >= 1 {
		return displayedNodeCount
	}
	return 1
}

func extractNodeConnectBytes(d map[string]interface{}) [128]byte {
	var matrix [128]byte
	for i := 0; i < 128; i++ {
		key := "nodeConnect" + strconv.Itoa(i+1)
		if v, ok := d[key].(float64); ok {
			matrix[i] = byte(int8(v))
		}
	}
	return matrix
}

func isConnectionBitSet(matrix [128]byte, from, to int) bool {
	if from < 0 || from >= 32 || to < 0 || to >= 32 {
		return false
	}
	absoluteBit := from*32 + to
	byteIndex := absoluteBit / 8
	if byteIndex >= len(matrix) {
		return false
	}
	bitOffset := absoluteBit % 8
	mask := byte(1 << (7 - bitOffset))
	return (matrix[byteIndex] & mask) != 0
}

func normalizeNodeId(raw byte) int {
	u := proto.UnsignedByte(raw)
	if u <= 31 {
		return u
	}
	return -1
}
