package store

import (
	"fmt"
	"sync"
	"time"
)

// AckTimeoutMs 设置指令 ACK 超时阈值（Java WorkParamPendingSetting.ACK_TIMEOUT_MS）。
const AckTimeoutMs = 3000

// PendingTask 待确认设置：写盘动作 + 日志上下文 + 下发时间戳。
type PendingTask struct {
	Applier    func(d map[string]interface{})
	WritesFile bool
	// OnAck 是可选回调，用于 ACK 后需要落盘的独立数据；现有工作参数任务无需登记。
	OnAck     func() error
	User      string
	Role      string
	Operation string
	CreatedAt int64
}

// WorkParamPendingSetting 待落盘的工作参数设置（单槽位，最后写入即生效）。
// ACK 时 Consume 取出并应用，NACK/超时作废；超时判定在 Consume 时按时间戳检查。
type WorkParamPendingSetting struct {
	mu   sync.Mutex
	slot *PendingTask
}

func NewWorkParamPendingSetting() *WorkParamPendingSetting {
	return &WorkParamPendingSetting{}
}

func (s *WorkParamPendingSetting) Set(applier func(d map[string]interface{}), writesFile bool, user, role, operation string) {
	s.set(applier, writesFile, nil, user, role, operation)
}

// SetAck 登记不写 workparam.json、但在收到 ACK 后执行独立落盘回调的设置任务。
func (s *WorkParamPendingSetting) SetAck(onAck func() error, user, role, operation string) {
	s.set(nil, false, onAck, user, role, operation)
}

func (s *WorkParamPendingSetting) set(applier func(d map[string]interface{}), writesFile bool, onAck func() error, user, role, operation string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.slot = &PendingTask{Applier: applier, WritesFile: writesFile, OnAck: onAck, User: user, Role: role, Operation: operation, CreatedAt: time.Now().UnixMilli()}
}

// Consume 取出并清除当前待写设置；空槽或超时返回 nil。
func (s *WorkParamPendingSetting) Consume() *PendingTask {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := s.slot
	s.slot = nil
	if task == nil {
		return nil
	}
	if time.Now().UnixMilli()-task.CreatedAt > AckTimeoutMs {
		fmt.Printf("设置指令超时未收到 ACK（>%dms），该条设置作废\n", AckTimeoutMs)
		return nil
	}
	return task
}
