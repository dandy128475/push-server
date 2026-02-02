package gateway

import (
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// 这些配置可以写入config，方便后续修改
const (
	// 允许向客户端写入消息的超时时间。
	// 如果超过 10 秒消息还没发出去，说明该连接网络太差或已阻塞，系统会强制断开它。
	writeWait = 10 * time.Second

	// 等待客户端响应 Pong 消息的最大时长。
	// 服务端发 Ping，客户端回 Pong。如果 60 秒内没收到 Pong，判定用户已掉线。
	pongWait = 60 * time.Second

	// 向客户端发送 Ping 心跳包的周期。
	// 必须比 pongWait 短。这里设为 pongWait 的 90%（即 54秒），
	// 确保在触发“超时断开”前，有足够的频率去检测连接活性。
	pingPeriod = (pongWait * 9) / 10

	// 允许接收来自客户端的最大消息长度。
	// 设为 512 字节是为了防止恶意攻击（例如发送超大包撑爆网关内存）。
	maxMessageSize = 512
)

// Client 封装 WebSocket 连接及读写逻辑
type Client struct {
	cm       *ConnectionManager
	conn     *websocket.Conn
	UserID   string
	DeviceID string

	// send 缓冲通道：如果满了，说明客户端卡死，会被强行断开
	send chan []byte

	mu       sync.RWMutex
	isClosed bool
}

func NewClient(userId, deviceId string, conn *websocket.Conn, cm *ConnectionManager) *Client {
	return &Client{
		UserID:   userId,
		DeviceID: deviceId,
		conn:     conn,
		cm:       cm,
		send:     make(chan []byte, 256), // 缓冲区大小需根据业务调整
		isClosed: false,
	}
}

// ReadPump 读协程：负责处理心跳和客户端上行数据
// DeadLine，否则连接假死检测不到
func (c *Client) ReadPump() {
	defer func() {
		c.cm.Remove(c) // 断开时自动从 Manager 移除
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		// 收到 Pong，续命
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("error: %v", err)
			}
			break
		}
		// 这里可以处理客户端发来的 Ack 消息
	}
}

// WritePump 写协程：负责下发消息和发送 Ping
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// 假如 channel 被关闭，发送 Close 帧
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// 如果有积压的消息，一次性写出，减少 syscall 调用
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			// 定时发送 Ping
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// Send 对外暴露的发送方法（非阻塞）
func (c *Client) Send(msg []byte) {
	// 1. 加读锁：防止发送过程中 channel 被 Close 掉
	c.mu.RLock()
	if c.isClosed {
		c.mu.RUnlock()
		return
	}

	// 2. 尝试发送
	select {
	case c.send <- msg:
		c.mu.RUnlock() // 发送成功，解锁
	default:
		// 缓冲区满
		c.mu.RUnlock() // 【关键】先释放读锁，因为 Close 需要加写锁，否则死锁

		log.Printf("[Gateway] Client buffer full, dropping: %s-%s", c.UserID, c.DeviceID)
		c.Close()
	}
}

// Close 关闭连接
// 1.关闭已经关闭的channel会panic，所以需要用sync.Once来确保只关闭一次
// 2.或者writepump检测error退出
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	// 如果已经关闭，直接返回，防止 "close of closed channel" panic
	if c.isClosed {
		return
	}

	c.isClosed = true
	close(c.send)

	// 关闭 Socket 连接 (如果是真实连接)
	if c.conn != nil {
		c.conn.Close()
	}
}
