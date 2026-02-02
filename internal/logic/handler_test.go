package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// mockGatewayClient 用于测试时替换真实的 gRPC Client
type mockGatewayClient struct {
	lastAddr   string
	lastUserID string
	lastBody   []byte
}

func (m *mockGatewayClient) PushToGateway(_ context.Context, addr string, userID string, payload []byte) error {
	m.lastAddr = addr
	m.lastUserID = userID
	m.lastBody = payload
	return nil
}

// 构造一个带路由的 gin.Engine，方便复用
func newTestRouter(svc *PushService) *gin.Engine {
	gin.SetMode(gin.TestMode)

	h := NewHTTPHandler(svc)

	r := gin.New()
	r.POST("/api/push", h.HandlePush)

	return r
}

// 验证缺少 uid 或 msg 时返回 400
func TestHTTPHandler_HandlePush_MissingParams(t *testing.T) {
	svc := NewPushService(&mockGatewayClient{})
	router := newTestRouter(svc)

	// 不传任何字段
	req := httptest.NewRequest(http.MethodPost, "/api/push", strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// 验证入参完整时，会调用业务层，并返回 200 + 正确参数
func TestHTTPHandler_HandlePush_Success(t *testing.T) {
	mockClient := &mockGatewayClient{}
	svc := NewPushService(mockClient)
	router := newTestRouter(svc)

	body := `{"uid":"user1","msg":"hello"}`
	req := httptest.NewRequest(http.MethodPost, "/api/push", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	// 解析 JSON 响应
	var resp map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["status"] != "ok" {
		t.Fatalf("unexpected status field: %v", resp["status"])
	}

	// 验证业务层确实被调用了（通过 mock 记录参数）
	if mockClient.lastUserID != "user1" {
		t.Fatalf("expected userID %q, got %q", "user1", mockClient.lastUserID)
	}
	if string(mockClient.lastBody) != "hello" {
		t.Fatalf("expected msg %q, got %q", "hello", string(mockClient.lastBody))
	}
}
