package udp

import (
	"sync"

	"com.xsq.goproto/internal/proto"
)

// Cache 对应 Java 的 UdpCache：缓存解析结果 + 序列号。
type Cache struct {
	mu sync.RWMutex

	HuiYingData   proto.HuiYingData
	VersionData   proto.VersionreportData
	WeiZhiData    proto.WeiZhiData
	GongZuoMode   proto.GongZuoModeBackData

	HuiYingSeq  int64
	VersionSeq  int64
	TimeoutSeq  int64
	LastTimeout string
}

func NewCache() *Cache {
	return &Cache{}
}

func (c *Cache) GetHuiYingData() proto.HuiYingData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.HuiYingData
}

func (c *Cache) GetWeiZhiData() proto.WeiZhiData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.WeiZhiData
}

func (c *Cache) SetHuiYingData(d proto.HuiYingData) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.HuiYingData = d
}

func (c *Cache) GetVersionData() proto.VersionreportData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.VersionData
}

func (c *Cache) SetVersionData(d proto.VersionreportData) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.VersionData = d
}

func (c *Cache) GetGongZuoMode() proto.GongZuoModeBackData {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.GongZuoMode
}

func (c *Cache) SetGongZuoMode(d proto.GongZuoModeBackData) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.GongZuoMode = d
}

func (c *Cache) BumpHuiYingSeq() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.HuiYingSeq++
}

func (c *Cache) BumpVersionSeq() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.VersionSeq++
}

func (c *Cache) GetHuiYingSeq() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.HuiYingSeq
}

func (c *Cache) GetVersionSeq() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.VersionSeq
}

func (c *Cache) GetTimeoutSeq() int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.TimeoutSeq
}

func (c *Cache) GetLastTimeout() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.LastTimeout
}

// PushTimeoutEvent 设置指令超时：自增超时序列并记录提示（对应 Java UdpCache.pushTimeoutEvent）。
func (c *Cache) PushTimeoutEvent(tip string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.TimeoutSeq++
	c.LastTimeout = tip
}
