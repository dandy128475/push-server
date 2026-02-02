package protocol

// Packet 模拟私有二进制协议
// 实际场景通常包含: Ver(1) + Op(1) + Seq(4) + BodyLen(4) + Body
type Packet struct {
	OpCode int
	Body   []byte
}

const (
	OpHandshake = 1
	OpHeartbeat = 2
	OpPush      = 3 // 下行推送
)
