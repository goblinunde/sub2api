package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type xrayAdminHandlerServiceStub struct{}

func (s *xrayAdminHandlerServiceStub) ListSubscriptions(context.Context) ([]service.XraySubscription, error) {
	return []service.XraySubscription{{ID: 1, Name: "Airport-A", URL: "https://example.com/sub"}}, nil
}

func (s *xrayAdminHandlerServiceStub) GetSubscription(_ context.Context, id int64) (*service.XraySubscription, error) {
	return &service.XraySubscription{ID: id, Name: "Airport-A", URL: "https://example.com/sub"}, nil
}

func (s *xrayAdminHandlerServiceStub) CreateSubscription(context.Context, *service.XraySubscriptionCreateInput) (*service.XraySubscription, error) {
	return &service.XraySubscription{ID: 2, Name: "Airport-B", URL: "https://example.com/created"}, nil
}

func (s *xrayAdminHandlerServiceStub) UpdateSubscription(_ context.Context, id int64, _ *service.XraySubscriptionUpdateInput) (*service.XraySubscription, error) {
	return &service.XraySubscription{ID: id, Name: "Airport-Updated", URL: "https://example.com/updated"}, nil
}

func (s *xrayAdminHandlerServiceStub) DeleteSubscription(context.Context, int64) error { return nil }

func (s *xrayAdminHandlerServiceStub) SyncSubscription(_ context.Context, id int64) (*service.XraySubscriptionSyncResult, error) {
	return &service.XraySubscriptionSyncResult{
		Subscription: service.XraySubscription{ID: id, Name: "Airport-A", LastSyncStatus: service.XraySyncStatusSuccess},
		Nodes: []service.XrayNode{
			{ID: 7, SubscriptionID: id, Name: "Node-A", Protocol: service.XrayProtocolVLESS, Server: "node-a.example.com", ServerPort: 443, Enabled: true},
		},
	}, nil
}

func (s *xrayAdminHandlerServiceStub) ListNodesBySubscription(_ context.Context, subscriptionID int64) ([]service.XrayNode, error) {
	return []service.XrayNode{{ID: 7, SubscriptionID: subscriptionID, Name: "Node-A", Protocol: service.XrayProtocolVLESS, Server: "node-a.example.com", ServerPort: 443, Enabled: true}}, nil
}

func (s *xrayAdminHandlerServiceStub) GetNode(_ context.Context, id int64) (*service.XrayNode, error) {
	return &service.XrayNode{ID: id, SubscriptionID: 1, Name: "Node-A", Protocol: service.XrayProtocolVLESS, Server: "node-a.example.com", ServerPort: 443, Enabled: true}, nil
}

func (s *xrayAdminHandlerServiceStub) ListInstances(context.Context) ([]service.XrayInstance, error) {
	return []service.XrayInstance{{ID: 11, Name: "Instance-A", NodeID: 7, ListenHost: "127.0.0.1", ListenPort: 11080, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusStopped}}, nil
}

func (s *xrayAdminHandlerServiceStub) GetInstance(_ context.Context, id int64) (*service.XrayInstance, error) {
	return &service.XrayInstance{ID: id, Name: "Instance-A", NodeID: 7, ListenHost: "127.0.0.1", ListenPort: 11080, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusStopped}, nil
}

func (s *xrayAdminHandlerServiceStub) CreateInstance(context.Context, *service.XrayInstanceCreateInput) (*service.XrayInstance, error) {
	return &service.XrayInstance{ID: 12, Name: "Instance-B", NodeID: 8, ListenHost: "127.0.0.1", ListenPort: 11081, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusStopped}, nil
}

func (s *xrayAdminHandlerServiceStub) UpdateInstance(_ context.Context, id int64, _ *service.XrayInstanceUpdateInput) (*service.XrayInstance, error) {
	return &service.XrayInstance{ID: id, Name: "Instance-Updated", NodeID: 8, ListenHost: "127.0.0.1", ListenPort: 11082, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusStopped}, nil
}

func (s *xrayAdminHandlerServiceStub) DeleteInstance(context.Context, int64) error { return nil }

func (s *xrayAdminHandlerServiceStub) StartInstance(_ context.Context, id int64) (*service.XrayInstance, error) {
	return &service.XrayInstance{ID: id, Name: "Instance-A", NodeID: 7, ListenHost: "127.0.0.1", ListenPort: 11080, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusRunning}, nil
}

func (s *xrayAdminHandlerServiceStub) StopInstance(_ context.Context, id int64) (*service.XrayInstance, error) {
	return &service.XrayInstance{ID: id, Name: "Instance-A", NodeID: 7, ListenHost: "127.0.0.1", ListenPort: 11080, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusStopped}, nil
}

func (s *xrayAdminHandlerServiceStub) SetDefaultInstance(_ context.Context, id int64) (*service.XrayInstance, error) {
	return &service.XrayInstance{ID: id, Name: "Instance-A", NodeID: 7, ListenHost: "127.0.0.1", ListenPort: 11080, InboundType: service.XrayInboundTypeSocks5, Status: service.XrayInstanceStatusStopped, IsDefault: true}, nil
}

func setupXrayAdminRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler := NewXrayHandler(&xrayAdminHandlerServiceStub{})

	group := router.Group("/api/v1/admin/xray")
	{
		group.GET("/subscriptions", handler.ListSubscriptions)
		group.GET("/subscriptions/:id", handler.GetSubscription)
		group.POST("/subscriptions", handler.CreateSubscription)
		group.PUT("/subscriptions/:id", handler.UpdateSubscription)
		group.DELETE("/subscriptions/:id", handler.DeleteSubscription)
		group.POST("/subscriptions/:id/sync", handler.SyncSubscription)
		group.GET("/subscriptions/:id/nodes", handler.ListNodesBySubscription)
		group.GET("/nodes/:id", handler.GetNode)
		group.GET("/instances", handler.ListInstances)
		group.GET("/instances/:id", handler.GetInstance)
		group.POST("/instances", handler.CreateInstance)
		group.PUT("/instances/:id", handler.UpdateInstance)
		group.DELETE("/instances/:id", handler.DeleteInstance)
		group.POST("/instances/:id/start", handler.StartInstance)
		group.POST("/instances/:id/stop", handler.StopInstance)
		group.POST("/instances/:id/set-default", handler.SetDefaultInstance)
	}

	return router
}

func TestXrayHandlerEndpoints(t *testing.T) {
	router := setupXrayAdminRouter()

	for _, path := range []string{
		"/api/v1/admin/xray/subscriptions",
		"/api/v1/admin/xray/subscriptions/1",
		"/api/v1/admin/xray/subscriptions/1/nodes",
		"/api/v1/admin/xray/nodes/7",
		"/api/v1/admin/xray/instances",
		"/api/v1/admin/xray/instances/11",
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, path)
	}

	createSubBody, _ := json.Marshal(map[string]any{
		"name": "Airport-B",
		"url":  "https://example.com/sub",
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/xray/subscriptions", bytes.NewReader(createSubBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	updateSubBody, _ := json.Marshal(map[string]any{"name": "Airport-Updated"})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/xray/subscriptions/1", bytes.NewReader(updateSubBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	for _, path := range []string{
		"/api/v1/admin/xray/subscriptions/1",
		"/api/v1/admin/xray/subscriptions/1/sync",
		"/api/v1/admin/xray/instances/11",
		"/api/v1/admin/xray/instances/11/start",
		"/api/v1/admin/xray/instances/11/stop",
		"/api/v1/admin/xray/instances/11/set-default",
	} {
		rec = httptest.NewRecorder()
		method := http.MethodDelete
		if strings.HasSuffix(path, "/sync") || strings.HasSuffix(path, "/start") || strings.HasSuffix(path, "/stop") || strings.HasSuffix(path, "/set-default") {
			method = http.MethodPost
		}
		req = httptest.NewRequest(method, path, nil)
		router.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code, path)
	}

	createInstanceBody, _ := json.Marshal(map[string]any{
		"name":    "Instance-B",
		"node_id": 7,
	})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/v1/admin/xray/instances", bytes.NewReader(createInstanceBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	updateInstanceBody, _ := json.Marshal(map[string]any{"name": "Instance-Updated"})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPut, "/api/v1/admin/xray/instances/11", bytes.NewReader(updateInstanceBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)
}
