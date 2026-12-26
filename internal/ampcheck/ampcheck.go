package ampcheck

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// UserAmpPath 是主控 AMP 用户程序的固定路径；wangguan 用它的运行状态做业务门禁。
const UserAmpPath = "/root/zhukong/user_amp"

// Running 判断 user_amp 是否正在运行。
// 通过 /proc/<pid>/exe 的真实可执行文件路径判断，不依赖 pidfile，也不以同名文件存在为准。

func Running() bool {
	if runtime.GOOS != "linux" {
		return true
	}
	return runningIn("/proc", UserAmpPath)
}
func runningIn(procRoot, target string) bool {
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return false
	}
	want := filepath.Clean(target)
	for _, entry := range entries {
		name := entry.Name()
		if _, err := strconv.Atoi(name); err != nil {
			continue
		}
		procDir := filepath.Join(procRoot, name)
		stat, err := os.ReadFile(filepath.Join(procDir, "stat"))
		if err != nil {
			continue
		}
		data := string(stat)
		end := strings.LastIndexByte(data, ')')
		if end < 0 {
			continue
		}
		fields := strings.Fields(data[end+1:])
		// 排除僵尸/正在退出的进程；剩余字段第一列是进程状态。
		if len(fields) == 0 || fields[0] == "Z" || fields[0] == "X" {
			continue
		}
		exe, err := os.Readlink(filepath.Join(procDir, "exe"))
		if err != nil {
			continue
		}
		exe = strings.TrimSuffix(exe, " (deleted)")
		if filepath.Clean(exe) == want {
			return true
		}
	}
	return false
}
