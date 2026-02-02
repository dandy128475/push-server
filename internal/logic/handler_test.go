package logic

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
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

// TestHTTPHandler_HandlePush_MissingParams
// 验证缺少 uid 或 msg 时返回 400
func TestHTTPHandler_HandlePush_MissingParams(t *testing.T) {
	svc := NewPushService(&mockGatewayClient{})
	h := NewHTTPHandler(svc)

	// 没有任何 query 参数
	req := httptest.NewRequest(http.MethodPost, "/api/push", nil)
	rr := httptest.NewRecorder()

	h.HandlePush(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

// TestHTTPHandler_HandlePush_Success
// 验证入参完整时，会调用业务层，并返回 200
func TestHTTPHandler_HandlePush_Success(t *testing.T) {
	mockClient := &mockGatewayClient{}
	svc := NewPushService(mockClient)
	h := NewHTTPHandler(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/push?uid=user1&msg=hello", nil)
	rr := httptest.NewRecorder()

	h.HandlePush(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if body := rr.Body.String(); body != "Push request accepted" {
		t.Fatalf("unexpected response body: %q", body)
	}

	// 验证业务层确实被调用了（通过 mock 记录参数）
	if mockClient.lastUserID != "user1" {
		t.Fatalf("expected userID %q, got %q", "user1", mockClient.lastUserID)
	}
	if string(mockClient.lastBody) != "hello" {
		t.Fatalf("expected msg %q, got %q", "hello", string(mockClient.lastBody))
	}
}


