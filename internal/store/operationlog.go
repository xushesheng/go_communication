package store

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// OperationLogService 操作日志服务（Java OperationLogService）。
// 每次启动在 data/logs/ 下按启动时间生成 operation-yyyyMMdd-HHmmss.log。
type OperationLogService struct {
	mu      sync.Mutex
	dir     string
	logFile *os.File
}

func NewOperationLogService(dataDir string) *OperationLogService {
	s := &OperationLogService{dir: filepath.Join(dataDir, "logs")}
	s.init()
	return s
}

func (s *OperationLogService) init() {
	os.MkdirAll(s.dir, 0o755)
	name := "operation-" + time.Now().Format("20060102-150405") + ".log"
	f, err := os.OpenFile(filepath.Join(s.dir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	s.logFile = f
	s.Record("(系统)", "(系统)", "程序启动", "日志文件="+name)
}

// Record 记录一条日志，说明与指令数据由调用方给出。
func (s *OperationLogService) Record(user, role, description, detail string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logFile == nil {
		return
	}
	if user == "" {
		user = "未知"
	}
	if role == "" {
		role = "未知"
	}
	line := fmt.Sprintf("时间=%s 用户=%s 角色=%s 说明=%s 指令=%s\n",
		time.Now().Format("2006-01-02 15:04:05"), user, role, description, detail)
	if _, err := s.logFile.WriteString(line); err != nil {
		fmt.Fprintf(os.Stderr, "操作日志写入失败: %v\n", err)
	}
	s.logFile.Sync()
}
