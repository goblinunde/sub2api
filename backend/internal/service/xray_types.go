package service

import (
	"context"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrXraySubscriptionNotFound = infraerrors.NotFound("XRAY_SUBSCRIPTION_NOT_FOUND", "xray subscription not found")
	ErrXrayNodeNotFound         = infraerrors.NotFound("XRAY_NODE_NOT_FOUND", "xray node not found")
	ErrXrayInstanceNotFound     = infraerrors.NotFound("XRAY_INSTANCE_NOT_FOUND", "xray instance not found")
)

const (
	XrayProtocolVMess       = "vmess"
	XrayProtocolVLESS       = "vless"
	XrayProtocolTrojan      = "trojan"
	XrayProtocolShadowsocks = "ss"
)

const (
	XrayInboundTypeSocks5 = "socks5"
)

const (
	XrayInstanceStatusStopped  = "stopped"
	XrayInstanceStatusStarting = "starting"
	XrayInstanceStatusRunning  = "running"
	XrayInstanceStatusError    = "error"
	XrayInstanceStatusStopping = "stopping"
)

const (
	XraySyncStatusNever   = "never"
	XraySyncStatusSuccess = "success"
	XraySyncStatusError   = "error"
)

type XraySubscription struct {
	ID                     int64
	Name                   string
	URL                    string
	Enabled                bool
	UserAgent              string
	RefreshIntervalMinutes int
	LastSyncAt             *time.Time
	LastSyncStatus         string
	LastError              string
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type XraySubscriptionSyncStateUpdate struct {
	LastSyncAt     *time.Time
	LastSyncStatus string
	LastError      *string
}

type XrayNode struct {
	ID             int64
	SubscriptionID int64
	Name           string
	Protocol       string
	Server         string
	ServerPort     int
	RawLink        string
	NodeHash       string
	Enabled        bool
	TLSEnabled     bool
	Network        string
	SecurityMode   string
	Metadata       map[string]any
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type XrayInstance struct {
	ID            int64
	Name          string
	NodeID        int64
	Enabled       bool
	IsDefault     bool
	ListenHost    string
	ListenPort    int
	InboundType   string
	Status        string
	PID           *int
	ConfigPath    string
	LogPath       string
	LastStartedAt *time.Time
	LastStoppedAt *time.Time
	LastError     string
	AutoStart     bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type XraySubscriptionCreateInput struct {
	Name                   string
	URL                    string
	Enabled                bool
	UserAgent              string
	RefreshIntervalMinutes int
}

type XraySubscriptionUpdateInput struct {
	Name                   *string
	URL                    *string
	Enabled                *bool
	UserAgent              *string
	RefreshIntervalMinutes *int
}

type XraySubscriptionSyncResult struct {
	Subscription XraySubscription
	Nodes        []XrayNode
}

type XrayInstanceCreateInput struct {
	Name        string
	NodeID      int64
	Enabled     bool
	IsDefault   bool
	ListenHost  string
	ListenPort  *int
	InboundType string
	AutoStart   bool
}

type XrayInstanceUpdateInput struct {
	Name        *string
	NodeID      *int64
	Enabled     *bool
	ListenHost  *string
	ListenPort  *int
	InboundType *string
	AutoStart   *bool
}

type XrayRuntimeManager interface {
	Start(ctx context.Context, instance *XrayInstance, node *XrayNode) error
	Stop(ctx context.Context, instance *XrayInstance) error
}

type XraySubscriptionRepository interface {
	Create(ctx context.Context, subscription *XraySubscription) error
	GetByID(ctx context.Context, id int64) (*XraySubscription, error)
	List(ctx context.Context) ([]XraySubscription, error)
	Update(ctx context.Context, subscription *XraySubscription) error
	Delete(ctx context.Context, id int64) error
	UpdateSyncState(ctx context.Context, id int64, update XraySubscriptionSyncStateUpdate) error
}

type XrayNodeRepository interface {
	GetByID(ctx context.Context, id int64) (*XrayNode, error)
	ListBySubscriptionID(ctx context.Context, subscriptionID int64) ([]XrayNode, error)
	ListEnabledBySubscriptionID(ctx context.Context, subscriptionID int64) ([]XrayNode, error)
	ReplaceForSubscription(ctx context.Context, subscriptionID int64, nodes []XrayNode) error
}

type XrayInstanceRepository interface {
	Create(ctx context.Context, instance *XrayInstance) error
	GetByID(ctx context.Context, id int64) (*XrayInstance, error)
	List(ctx context.Context) ([]XrayInstance, error)
	Update(ctx context.Context, instance *XrayInstance) error
	Delete(ctx context.Context, id int64) error
	SetDefault(ctx context.Context, id int64) error
	UpdateRuntimeState(ctx context.Context, id int64, status string, pid *int, lastError *string) error
}
