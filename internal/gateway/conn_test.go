package gateway

import (
	"fmt"
	"sync"
	"testing"
)

// TestConnectionManager_Concurrency 并发压力测试
func TestConnectionManager_Concurrency(t *testing.T) {
	// 1. 初始化 Manager (Bucket 小一点，增加锁竞争概率，检测死锁)
	cm := NewConnectionManager(8)

	// 2. 准备并发数
	concurrency := 10000 // 建议先用 1万，20万在本地跑可能会耗尽你的电脑文件句柄
	var wg sync.WaitGroup
	wg.Add(concurrency)

	t.Logf("Starting concurrency test with %d routines...", concurrency)

	for i := 0; i < concurrency; i++ {
		go func(id int) {
			defer wg.Done()

			// 模拟：一半是同一个用户(user_fixed)争抢锁，一半是随机用户
			var userID string
			if id%2 == 0 {
				userID = "user_fixed"
			} else {
				userID = fmt.Sprintf("user_%d", id)
			}

			deviceID := fmt.Sprintf("dev_%d", id)

			// 【关键修复】必须初始化 send channel，否则 Close() 时会 panic
			client := &Client{
				UserID:   userID,
				DeviceID: deviceID,
				send:     make(chan []byte, 10), // 给个缓冲

			}

			// 1. 注册
			cm.Add(client)

			// 2. 模拟并发读 (PushAll 内部有 RLock -> RUnlock)
			// 我们只对那个固定用户推，因为随机用户刚连上可能还没来得及推
			if userID == "user_fixed" {
				_ = cm.PushAll(userID, []byte("ping"))
			}

			// 3. 注销
			cm.Remove(client)
		}(i)
	}

	wg.Wait()

	// 3. 验收标准
	count := cm.Count()
	if count != 0 {
		t.Errorf("Connection leak detected! Expected 0, got %d", count)
	} else {
		t.Log("Concurrency test passed. No leaks.")
	}
}
