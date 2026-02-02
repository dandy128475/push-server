package gateway

import (
	"errors"
	"hash/fnv"
	"sync"
	"sync/atomic"
)

var (
	ErrUserOffline = errors.New("user offline")
	ErrBufferFull  = errors.New("send buffer full")
)

// Bucket 减少锁竞争的分片
type Bucket struct {
	sync.RWMutex
	// Key: UserID -> Value: Map[DeviceID]*Client
	userConns map[string]map[string]*Client
}

// ConnectionManager 连接管理器
type ConnectionManager struct {
	buckets []*Bucket

	// 当N是2的幂时，XmodN 等价于X&(N-1)。bucketMask存储的就是N-1。
	bucketMask uint32

	// 增加原子计数器，用于监控实时在线数
	totalConn int64
}

// NewConnectionManager 初始化
// 必须传入 2 的幂作为 bucketSize，否则会强制设置为 1024
func NewConnectionManager(bucketSize int) *ConnectionManager {
	if bucketSize <= 0 || (bucketSize&(bucketSize-1)) != 0 {
		bucketSize = 1024
	}
	cm := &ConnectionManager{
		buckets:    make([]*Bucket, bucketSize),
		bucketMask: uint32(bucketSize - 1),
	}
	for i := 0; i < bucketSize; i++ {
		cm.buckets[i] = &Bucket{
			userConns: make(map[string]map[string]*Client),
		}
	}
	return cm
}

// GetBucket 一致性哈希获取分片
func (cm *ConnectionManager) GetBucket(userID string) *Bucket {
	h := fnv.New32a()
	h.Write([]byte(userID))
	return cm.buckets[h.Sum32()&cm.bucketMask]
}

// Add 注册连接 (支持多端)
func (cm *ConnectionManager) Add(client *Client) {
	b := cm.GetBucket(client.UserID)
	b.Lock()
	defer b.Unlock()

	if _, ok := b.userConns[client.UserID]; !ok {
		b.userConns[client.UserID] = make(map[string]*Client)
	}

	// 如果该设备已有旧连接，先踢掉旧的（互踢逻辑）
	if oldClient, ok := b.userConns[client.UserID][client.DeviceID]; ok {
		oldClient.Close()
	}

	b.userConns[client.UserID][client.DeviceID] = client
	atomic.AddInt64(&cm.totalConn, 1) // 指标 +1
}

// Remove 移除连接
func (cm *ConnectionManager) Remove(client *Client) {
	b := cm.GetBucket(client.UserID)
	b.Lock()
	defer b.Unlock()

	if devices, ok := b.userConns[client.UserID]; ok {
		if curr, ok := devices[client.DeviceID]; ok && curr == client {
			// 只有当 map 里的对象就是当前要移除的对象时才删除
			// 防止因为网络抖动，新连接刚连上就被旧连接的清理逻辑给删了
			delete(devices, client.DeviceID)
			atomic.AddInt64(&cm.totalConn, -1) // 指标 -1

			// 内存回收：如果该用户没设备了，把 map 删掉
			if len(devices) == 0 {
				delete(b.userConns, client.UserID)
			}
		}
	}
}

// PushAll 多端全推
// 策略：拷贝指针 -> 释放锁 -> 并发发送
func (cm *ConnectionManager) PushAll(userID string, payload []byte) error {
	b := cm.GetBucket(userID)

	// 1. 快速加读锁，拷贝目标连接切片
	b.RLock()
	deviceMap, ok := b.userConns[userID]
	if !ok || len(deviceMap) == 0 {
		b.RUnlock()
		return ErrUserOffline
	}

	// Snapshot: 只拷贝指针，开销极小
	clients := make([]*Client, 0, len(deviceMap))
	for _, c := range deviceMap {
		clients = append(clients, c)
	}
	b.RUnlock() // 关键：在这里释放锁，后续 IO 不阻塞 bucket

	// 2. 遍历发送 (不用再加锁)
	for _, c := range clients {
		// 这里不需要 select default，因为在 Client.Send 方法里封装了非阻塞逻辑
		c.Send(payload)
	}
	return nil
}

// Count 获取当前实时连接数 (线程安全)
func (cm *ConnectionManager) Count() int64 {
	return atomic.LoadInt64(&cm.totalConn)
}
