package udp

import (
	"fmt"
	"net"

	"com.xsq.goproto/internal/proto"
	"com.xsq.goproto/internal/store"
)

// Server 对应 Java 的 UdpServer：监听 3419，解析各类型回执帧。
type Server struct {
	cache     *Cache
	snrStore  *store.SnrReportStore
	workparam *store.WorkParamStore
	pending   *store.WorkParamPendingSetting
	log       *store.OperationLogService
	conn      *net.UDPConn
}

func NewServer(cache *Cache, snrStore *store.SnrReportStore, workparam *store.WorkParamStore, pending *store.WorkParamPendingSetting, log *store.OperationLogService) *Server {
	return &Server{cache: cache, snrStore: snrStore, workparam: workparam, pending: pending, log: log}
}

// Start 绑定 3419 端口并启动接收循环（对应 Java UdpServer.start()）。
func (s *Server) Start() error {
	addr, err := net.ResolveUDPAddr("udp", ":3419")
	if err != nil {
		return err
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	s.conn = conn
	go s.loop()
	return nil
}

func (s *Server) loop() {
	buf := make([]byte, 2048)
	for {
		n, _, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}
		frame := make([]byte, n)
		copy(frame, buf[:n])
		s.handleFrame(frame)
	}
}

// handleFrame 对应 Java UdpServer.analysis + gongzuoModeBackData 的分发逻辑。
func (s *Server) handleFrame(buf []byte) {
	if len(buf) < 12 {
		return
	}
	h := proto.ParseHeader(buf)
	fmt.Printf("帧头=0x%04X 同步=0x%04X 帧类型=0x%02X 帧长=%d字节\n", h.Length, h.Syn, h.Mode, len(buf))

	switch {
	case h.Length == proto.WorkModeFrameLength && len(buf) == proto.WorkModeFrameLength && h.Mode == proto.ModeWorkMode:
		s.handleWorkMode(buf, h)
	case h.Length == proto.ACKFrameLength && len(buf) == proto.ACKFrameLength && h.Reserve == 0x00:
		s.handleACK(buf, h)
	case h.Length == proto.VersionFrameLength && len(buf) == proto.VersionFrameLength && h.Mode == proto.ModeVersion:
		s.handleVersion(buf, h)
	case h.Length == proto.SNRFrameLength && len(buf) == proto.SNRFrameLength && h.Mode == proto.ModeSNR:
		s.handleSNR(buf, h)
	default:
		s.cache.mu.Lock()
		s.cache.WeiZhiData = proto.WeiZhiData{FrameHead: h.Length}
		s.cache.mu.Unlock()
		fmt.Println("回执指令为：未知数据")
	}
}

// handleWorkMode 解析 0x20 工作模式查询返回帧（224 字节）。
func (s *Server) handleWorkMode(buf []byte, h proto.FrameHeader) {
	payload := buf[proto.WorkModePayloadOffset : proto.WorkModePayloadOffset+proto.WorkModePayloadLength] // 211 字节
	end := buf[proto.WorkModeFrameLength-1]                                                               // 末字节校验和
	if proto.Checksum(h.Mode, payload) != end {
		fmt.Println("工作模式查询返回数据校验失败")
		return
	}
	d := proto.ParseJobDevice(payload)
	data := proto.GongZuoModeBackData{
		FrameHead:        h.Length,
		FrameRes:         h.Res,
		FrameRecID:       h.RecID,
		FrameSendID:      h.SendID,
		FrameSyn:         h.Syn,
		FrameMode:        h.Mode,
		FrameReserve:     h.Reserve,
		FrameEnd:         end,
		SystemJobDevices: []proto.JobDevice{d},
	}
	s.cache.mu.Lock()
	s.cache.GongZuoMode = data
	s.cache.mu.Unlock()
	// 写回 workparam.json（对应 Java workParamStore.saveReportPreservingSettings）
	if s.workparam != nil {
		if err := s.workparam.SaveReportPreservingSettings(d.ToMap()); err != nil {
			fmt.Printf("保存工作查询上报数据失败: %v\n", err)
		}
	}
	fmt.Printf("回执指令为：工作模式查询返回数据 nodeName=0x%02X nodeType=0x%02X hopRate=0x%04X\n", d.NodeName, d.NodeType, d.HopRate)
}

// handleACK 解析应答帧（13 字节，ACK/NACK），并消费待确认设置。
func (s *Server) handleACK(buf []byte, h proto.FrameHeader) {
	frameEnd := buf[12]
	if frameEnd == proto.FrameEndACK || frameEnd == proto.FrameEndNACK {
		d := proto.HuiYingData{
			FrameHead:    h.Length,
			FrameRes:     h.Res,
			FrameRecID:   h.RecID,
			FrameSendID:  h.SendID,
			FrameSyn:     h.Syn,
			FrameMode:    h.Mode,
			FrameReserve: h.Reserve,
			FrameEnd:     frameEnd,
		}
		s.cache.mu.Lock()
		s.cache.HuiYingData = d
		s.cache.mu.Unlock()
		if frameEnd == proto.FrameEndACK {
			s.applyPendingSetting()
		} else {
			s.pending.Consume() // NACK：丢弃待写设置
		}
		s.cache.BumpHuiYingSeq()
		fmt.Printf("回执指令为：回应数据 frameEnd=0x%02X\n", frameEnd)
	} else {
		fmt.Println("接收数据有误")
	}
}

// applyPendingSetting 对应 Java UdpServer.applyPendingSetting：ACK 时应用设置 + 写盘 + 记日志。
func (s *Server) applyPendingSetting() {
	task := s.pending.Consume()
	if task == nil {
		return
	}
	if task.WritesFile && task.Applier != nil {
		s.workparam.ApplyAckSetting(task.Applier)
	}
	var ackErr error
	if task.OnAck != nil {
		if err := task.OnAck(); err != nil {
			ackErr = err
			fmt.Printf("ACK 设置落盘失败: %v\n", err)
		}
	}
	if task.Operation != "" {
		detail := ""
		if ackErr != nil {
			detail = "落盘失败: " + ackErr.Error()
		}
		s.log.Record(task.User, task.Role, task.Operation, detail)
	}
}

// handleVersion 解析版本上报帧（0x10，18 字节）。
func (s *Server) handleVersion(buf []byte, h proto.FrameHeader) {
	payload := buf[12:17]
	end := buf[17]
	if proto.Checksum(h.Mode, payload) != end {
		fmt.Println("接收数据有误(版本校验失败)")
		return
	}
	d := proto.VersionreportData{
		FrameHead:       h.Length,
		FrameRes:        h.Res,
		FrameRecID:      h.RecID,
		FrameSendID:     h.SendID,
		FrameSyn:        h.Syn,
		FrameMode:       h.Mode,
		FrameReserve:    h.Reserve,
		WEBVersiondata:  payload[0],
		MCVersiondata:   payload[1],
		NETVersiondata:  payload[2],
		SPCLVersiondata: payload[3],
		JDCLVersiondata: payload[4],
		FrameEnd:        end,
	}
	s.cache.mu.Lock()
	s.cache.VersionData = d
	s.cache.VersionSeq++
	s.cache.mu.Unlock()
	ver := fmt.Sprintf("WEB=%02X MC=%02X NET=%02X SPCL=%02X JDCL=%02X",
		payload[0], payload[1], payload[2], payload[3], payload[4])
	s.log.Record("(设备上报)", "(设备)", "版本上报", ver)
	fmt.Printf("回执指令为：版本上报 %s\n", ver)
}

// handleSNR 解析信噪比上报帧（0x50，17 字节）：节点ID_A/BCD、节点ID_B/BCD、SNR_AB、SNR_BA。
func (s *Server) handleSNR(buf []byte, h proto.FrameHeader) {
	payload := buf[12:16]
	end := buf[16]
	if proto.Checksum(h.Mode, payload) != end {
		fmt.Println("信噪比上报数据校验失败")
		return
	}
	nodeA := proto.DecodeBcdByte(payload[0])
	nodeB := proto.DecodeBcdByte(payload[1])
	snrAB := int(int8(payload[2]))
	snrBA := int(int8(payload[3]))
	s.snrStore.Put(nodeA, nodeB, snrAB, snrBA)
	s.log.Record("(设备上报)", "(设备)", "信噪比上报",
		fmt.Sprintf("节点%d↔节点%d %d→%d=%d dB %d→%d=%d dB", nodeA, nodeB, nodeA, nodeB, snrAB, nodeB, nodeA, snrBA))
	fmt.Printf("回执指令为：信噪比上报 nodeA=%d nodeB=%d snrAB=%d snrBA=%d\n", nodeA, nodeB, snrAB, snrBA)
}
