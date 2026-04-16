package admin

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

type XrayAdminService interface {
	ListSubscriptions(ctx context.Context) ([]service.XraySubscription, error)
	GetSubscription(ctx context.Context, id int64) (*service.XraySubscription, error)
	CreateSubscription(ctx context.Context, input *service.XraySubscriptionCreateInput) (*service.XraySubscription, error)
	UpdateSubscription(ctx context.Context, id int64, input *service.XraySubscriptionUpdateInput) (*service.XraySubscription, error)
	DeleteSubscription(ctx context.Context, id int64) error
	SyncSubscription(ctx context.Context, id int64) (*service.XraySubscriptionSyncResult, error)
	ListNodesBySubscription(ctx context.Context, subscriptionID int64) ([]service.XrayNode, error)
	GetNode(ctx context.Context, id int64) (*service.XrayNode, error)
	ListInstances(ctx context.Context) ([]service.XrayInstance, error)
	GetInstance(ctx context.Context, id int64) (*service.XrayInstance, error)
	CreateInstance(ctx context.Context, input *service.XrayInstanceCreateInput) (*service.XrayInstance, error)
	UpdateInstance(ctx context.Context, id int64, input *service.XrayInstanceUpdateInput) (*service.XrayInstance, error)
	DeleteInstance(ctx context.Context, id int64) error
	StartInstance(ctx context.Context, id int64) (*service.XrayInstance, error)
	StopInstance(ctx context.Context, id int64) (*service.XrayInstance, error)
	SetDefaultInstance(ctx context.Context, id int64) (*service.XrayInstance, error)
}

type XrayHandler struct {
	xrayService XrayAdminService
}

func NewXrayHandler(xrayService XrayAdminService) *XrayHandler {
	return &XrayHandler{xrayService: xrayService}
}

type createXraySubscriptionRequest struct {
	Name                   string `json:"name" binding:"required"`
	URL                    string `json:"url" binding:"required"`
	Enabled                *bool  `json:"enabled"`
	UserAgent              string `json:"user_agent"`
	RefreshIntervalMinutes int    `json:"refresh_interval_minutes"`
}

type updateXraySubscriptionRequest struct {
	Name                   *string `json:"name"`
	URL                    *string `json:"url"`
	Enabled                *bool   `json:"enabled"`
	UserAgent              *string `json:"user_agent"`
	RefreshIntervalMinutes *int    `json:"refresh_interval_minutes"`
}

type createXrayInstanceRequest struct {
	Name        string `json:"name" binding:"required"`
	NodeID      int64  `json:"node_id" binding:"required"`
	Enabled     *bool  `json:"enabled"`
	IsDefault   bool   `json:"is_default"`
	ListenHost  string `json:"listen_host"`
	ListenPort  *int   `json:"listen_port"`
	InboundType string `json:"inbound_type"`
	AutoStart   *bool  `json:"auto_start"`
}

type updateXrayInstanceRequest struct {
	Name        *string `json:"name"`
	NodeID      *int64  `json:"node_id"`
	Enabled     *bool   `json:"enabled"`
	ListenHost  *string `json:"listen_host"`
	ListenPort  *int    `json:"listen_port"`
	InboundType *string `json:"inbound_type"`
	AutoStart   *bool   `json:"auto_start"`
}

type xraySubscriptionResponse struct {
	ID                     int64  `json:"id"`
	Name                   string `json:"name"`
	URL                    string `json:"url"`
	Enabled                bool   `json:"enabled"`
	UserAgent              string `json:"user_agent"`
	RefreshIntervalMinutes int    `json:"refresh_interval_minutes"`
	LastSyncAt             *int64 `json:"last_sync_at"`
	LastSyncStatus         string `json:"last_sync_status"`
	LastError              string `json:"last_error"`
	CreatedAt              int64  `json:"created_at"`
	UpdatedAt              int64  `json:"updated_at"`
}

type xrayNodeResponse struct {
	ID             int64          `json:"id"`
	SubscriptionID int64          `json:"subscription_id"`
	Name           string         `json:"name"`
	Protocol       string         `json:"protocol"`
	Server         string         `json:"server"`
	ServerPort     int            `json:"server_port"`
	RawLink        string         `json:"raw_link"`
	NodeHash       string         `json:"node_hash"`
	Enabled        bool           `json:"enabled"`
	TLSEnabled     bool           `json:"tls_enabled"`
	Network        string         `json:"network"`
	SecurityMode   string         `json:"security_mode"`
	Metadata       map[string]any `json:"metadata"`
	CreatedAt      int64          `json:"created_at"`
	UpdatedAt      int64          `json:"updated_at"`
}

type xrayInstanceResponse struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	NodeID        int64  `json:"node_id"`
	Enabled       bool   `json:"enabled"`
	IsDefault     bool   `json:"is_default"`
	ListenHost    string `json:"listen_host"`
	ListenPort    int    `json:"listen_port"`
	InboundType   string `json:"inbound_type"`
	Status        string `json:"status"`
	PID           *int   `json:"pid"`
	ConfigPath    string `json:"config_path"`
	LogPath       string `json:"log_path"`
	LastStartedAt *int64 `json:"last_started_at"`
	LastStoppedAt *int64 `json:"last_stopped_at"`
	LastError     string `json:"last_error"`
	AutoStart     bool   `json:"auto_start"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

type xraySubscriptionSyncResponse struct {
	Subscription xraySubscriptionResponse `json:"subscription"`
	Nodes        []xrayNodeResponse       `json:"nodes"`
}

func (h *XrayHandler) ListSubscriptions(c *gin.Context) {
	items, err := h.xrayService.ListSubscriptions(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]xraySubscriptionResponse, 0, len(items))
	for i := range items {
		out = append(out, toXraySubscriptionResponse(&items[i]))
	}
	response.Success(c, out)
}

func (h *XrayHandler) GetSubscription(c *gin.Context) {
	id, ok := parseXrayID(c, "subscription")
	if !ok {
		return
	}
	item, err := h.xrayService.GetSubscription(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXraySubscriptionResponse(item))
}

func (h *XrayHandler) CreateSubscription(c *gin.Context) {
	var req createXraySubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	item, err := h.xrayService.CreateSubscription(c.Request.Context(), &service.XraySubscriptionCreateInput{
		Name:                   strings.TrimSpace(req.Name),
		URL:                    strings.TrimSpace(req.URL),
		Enabled:                enabled,
		UserAgent:              strings.TrimSpace(req.UserAgent),
		RefreshIntervalMinutes: req.RefreshIntervalMinutes,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Created(c, toXraySubscriptionResponse(item))
}

func (h *XrayHandler) UpdateSubscription(c *gin.Context) {
	id, ok := parseXrayID(c, "subscription")
	if !ok {
		return
	}
	var req updateXraySubscriptionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	item, err := h.xrayService.UpdateSubscription(c.Request.Context(), id, &service.XraySubscriptionUpdateInput{
		Name:                   trimStringPtr(req.Name),
		URL:                    trimStringPtr(req.URL),
		Enabled:                req.Enabled,
		UserAgent:              trimStringPtr(req.UserAgent),
		RefreshIntervalMinutes: req.RefreshIntervalMinutes,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXraySubscriptionResponse(item))
}

func (h *XrayHandler) DeleteSubscription(c *gin.Context) {
	id, ok := parseXrayID(c, "subscription")
	if !ok {
		return
	}
	if err := h.xrayService.DeleteSubscription(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Xray subscription deleted successfully"})
}

func (h *XrayHandler) SyncSubscription(c *gin.Context) {
	id, ok := parseXrayID(c, "subscription")
	if !ok {
		return
	}
	result, err := h.xrayService.SyncSubscription(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	nodes := make([]xrayNodeResponse, 0, len(result.Nodes))
	for i := range result.Nodes {
		nodes = append(nodes, toXrayNodeResponse(&result.Nodes[i]))
	}
	response.Success(c, xraySubscriptionSyncResponse{
		Subscription: toXraySubscriptionResponse(&result.Subscription),
		Nodes:        nodes,
	})
}

func (h *XrayHandler) ListNodesBySubscription(c *gin.Context) {
	id, ok := parseXrayID(c, "subscription")
	if !ok {
		return
	}
	items, err := h.xrayService.ListNodesBySubscription(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]xrayNodeResponse, 0, len(items))
	for i := range items {
		out = append(out, toXrayNodeResponse(&items[i]))
	}
	response.Success(c, out)
}

func (h *XrayHandler) GetNode(c *gin.Context) {
	id, ok := parseXrayID(c, "node")
	if !ok {
		return
	}
	item, err := h.xrayService.GetNode(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXrayNodeResponse(item))
}

func (h *XrayHandler) ListInstances(c *gin.Context) {
	items, err := h.xrayService.ListInstances(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	out := make([]xrayInstanceResponse, 0, len(items))
	for i := range items {
		out = append(out, toXrayInstanceResponse(&items[i]))
	}
	response.Success(c, out)
}

func (h *XrayHandler) GetInstance(c *gin.Context) {
	id, ok := parseXrayID(c, "instance")
	if !ok {
		return
	}
	item, err := h.xrayService.GetInstance(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXrayInstanceResponse(item))
}

func (h *XrayHandler) CreateInstance(c *gin.Context) {
	var req createXrayInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	autoStart := false
	if req.AutoStart != nil {
		autoStart = *req.AutoStart
	}
	item, err := h.xrayService.CreateInstance(c.Request.Context(), &service.XrayInstanceCreateInput{
		Name:        strings.TrimSpace(req.Name),
		NodeID:      req.NodeID,
		Enabled:     enabled,
		IsDefault:   req.IsDefault,
		ListenHost:  strings.TrimSpace(req.ListenHost),
		ListenPort:  req.ListenPort,
		InboundType: strings.TrimSpace(req.InboundType),
		AutoStart:   autoStart,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Created(c, toXrayInstanceResponse(item))
}

func (h *XrayHandler) UpdateInstance(c *gin.Context) {
	id, ok := parseXrayID(c, "instance")
	if !ok {
		return
	}
	var req updateXrayInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request: "+err.Error())
		return
	}
	item, err := h.xrayService.UpdateInstance(c.Request.Context(), id, &service.XrayInstanceUpdateInput{
		Name:        trimStringPtr(req.Name),
		NodeID:      req.NodeID,
		Enabled:     req.Enabled,
		ListenHost:  trimStringPtr(req.ListenHost),
		ListenPort:  req.ListenPort,
		InboundType: trimStringPtr(req.InboundType),
		AutoStart:   req.AutoStart,
	})
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXrayInstanceResponse(item))
}

func (h *XrayHandler) DeleteInstance(c *gin.Context) {
	id, ok := parseXrayID(c, "instance")
	if !ok {
		return
	}
	if err := h.xrayService.DeleteInstance(c.Request.Context(), id); err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, gin.H{"message": "Xray instance deleted successfully"})
}

func (h *XrayHandler) StartInstance(c *gin.Context) {
	id, ok := parseXrayID(c, "instance")
	if !ok {
		return
	}
	item, err := h.xrayService.StartInstance(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXrayInstanceResponse(item))
}

func (h *XrayHandler) StopInstance(c *gin.Context) {
	id, ok := parseXrayID(c, "instance")
	if !ok {
		return
	}
	item, err := h.xrayService.StopInstance(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXrayInstanceResponse(item))
}

func (h *XrayHandler) SetDefaultInstance(c *gin.Context) {
	id, ok := parseXrayID(c, "instance")
	if !ok {
		return
	}
	item, err := h.xrayService.SetDefaultInstance(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, toXrayInstanceResponse(item))
}

func parseXrayID(c *gin.Context, label string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.BadRequest(c, "Invalid "+label+" ID")
		return 0, false
	}
	return id, true
}

func trimStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}

func toUnixMillisPtr(value *time.Time) *int64 {
	if value == nil {
		return nil
	}
	millis := value.UnixMilli()
	return &millis
}

func toXraySubscriptionResponse(item *service.XraySubscription) xraySubscriptionResponse {
	if item == nil {
		return xraySubscriptionResponse{}
	}
	return xraySubscriptionResponse{
		ID:                     item.ID,
		Name:                   item.Name,
		URL:                    item.URL,
		Enabled:                item.Enabled,
		UserAgent:              item.UserAgent,
		RefreshIntervalMinutes: item.RefreshIntervalMinutes,
		LastSyncAt:             toUnixMillisPtr(item.LastSyncAt),
		LastSyncStatus:         item.LastSyncStatus,
		LastError:              item.LastError,
		CreatedAt:              item.CreatedAt.UnixMilli(),
		UpdatedAt:              item.UpdatedAt.UnixMilli(),
	}
}

func toXrayNodeResponse(item *service.XrayNode) xrayNodeResponse {
	if item == nil {
		return xrayNodeResponse{}
	}
	return xrayNodeResponse{
		ID:             item.ID,
		SubscriptionID: item.SubscriptionID,
		Name:           item.Name,
		Protocol:       item.Protocol,
		Server:         item.Server,
		ServerPort:     item.ServerPort,
		RawLink:        item.RawLink,
		NodeHash:       item.NodeHash,
		Enabled:        item.Enabled,
		TLSEnabled:     item.TLSEnabled,
		Network:        item.Network,
		SecurityMode:   item.SecurityMode,
		Metadata:       item.Metadata,
		CreatedAt:      item.CreatedAt.UnixMilli(),
		UpdatedAt:      item.UpdatedAt.UnixMilli(),
	}
}

func toXrayInstanceResponse(item *service.XrayInstance) xrayInstanceResponse {
	if item == nil {
		return xrayInstanceResponse{}
	}
	return xrayInstanceResponse{
		ID:            item.ID,
		Name:          item.Name,
		NodeID:        item.NodeID,
		Enabled:       item.Enabled,
		IsDefault:     item.IsDefault,
		ListenHost:    item.ListenHost,
		ListenPort:    item.ListenPort,
		InboundType:   item.InboundType,
		Status:        item.Status,
		PID:           item.PID,
		ConfigPath:    item.ConfigPath,
		LogPath:       item.LogPath,
		LastStartedAt: toUnixMillisPtr(item.LastStartedAt),
		LastStoppedAt: toUnixMillisPtr(item.LastStoppedAt),
		LastError:     item.LastError,
		AutoStart:     item.AutoStart,
		CreatedAt:     item.CreatedAt.UnixMilli(),
		UpdatedAt:     item.UpdatedAt.UnixMilli(),
	}
}
