package service

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/ent/xraynode"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const defaultXraySubscriptionFetchTimeout = 20 * time.Second

type XrayAdminService struct {
	subscriptionRepo XraySubscriptionRepository
	nodeRepo         XrayNodeRepository
	instanceRepo     XrayInstanceRepository
	entClient        *dbent.Client
	runtime          XrayRuntimeManager
	allocator        *XrayPortAllocator
	httpClient       *http.Client
}

type XrayAdminServiceOption func(*XrayAdminService)

func WithXrayAdminHTTPClient(client *http.Client) XrayAdminServiceOption {
	return func(s *XrayAdminService) {
		if s == nil || client == nil {
			return
		}
		s.httpClient = client
	}
}

func WithXrayAdminPortAllocator(allocator *XrayPortAllocator) XrayAdminServiceOption {
	return func(s *XrayAdminService) {
		if s == nil || allocator == nil {
			return
		}
		s.allocator = allocator
	}
}

func NewXrayAdminService(
	subscriptionRepo XraySubscriptionRepository,
	nodeRepo XrayNodeRepository,
	instanceRepo XrayInstanceRepository,
	entClient *dbent.Client,
	runtime XrayRuntimeManager,
) *XrayAdminService {
	return NewXrayAdminServiceWithOptions(subscriptionRepo, nodeRepo, instanceRepo, entClient, runtime)
}

func NewXrayAdminServiceWithOptions(
	subscriptionRepo XraySubscriptionRepository,
	nodeRepo XrayNodeRepository,
	instanceRepo XrayInstanceRepository,
	entClient *dbent.Client,
	runtime XrayRuntimeManager,
	opts ...XrayAdminServiceOption,
) *XrayAdminService {
	svc := &XrayAdminService{
		subscriptionRepo: subscriptionRepo,
		nodeRepo:         nodeRepo,
		instanceRepo:     instanceRepo,
		entClient:        entClient,
		runtime:          runtime,
		allocator:        NewXrayPortAllocator(XrayPortAllocatorOptions{}),
		httpClient: &http.Client{
			Timeout: defaultXraySubscriptionFetchTimeout,
		},
	}
	for _, opt := range opts {
		if opt != nil {
			opt(svc)
		}
	}
	return svc
}

func (s *XrayAdminService) ListSubscriptions(ctx context.Context) ([]XraySubscription, error) {
	return s.subscriptionRepo.List(ctx)
}

func (s *XrayAdminService) GetSubscription(ctx context.Context, id int64) (*XraySubscription, error) {
	return s.subscriptionRepo.GetByID(ctx, id)
}

func (s *XrayAdminService) CreateSubscription(ctx context.Context, input *XraySubscriptionCreateInput) (*XraySubscription, error) {
	if input == nil {
		return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_INPUT_REQUIRED", "xray subscription input is required")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_NAME_REQUIRED", "xray subscription name is required")
	}
	rawURL := strings.TrimSpace(input.URL)
	if _, err := url.ParseRequestURI(rawURL); err != nil {
		return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_URL_INVALID", "xray subscription url is invalid")
	}
	refreshInterval := input.RefreshIntervalMinutes
	if refreshInterval <= 0 {
		refreshInterval = 60
	}

	subscription := &XraySubscription{
		Name:                   name,
		URL:                    rawURL,
		Enabled:                input.Enabled,
		UserAgent:              strings.TrimSpace(input.UserAgent),
		RefreshIntervalMinutes: refreshInterval,
		LastSyncStatus:         XraySyncStatusNever,
	}
	if err := s.subscriptionRepo.Create(ctx, subscription); err != nil {
		return nil, err
	}
	return subscription, nil
}

func (s *XrayAdminService) UpdateSubscription(ctx context.Context, id int64, input *XraySubscriptionUpdateInput) (*XraySubscription, error) {
	if input == nil {
		return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_INPUT_REQUIRED", "xray subscription input is required")
	}
	subscription, err := s.subscriptionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_NAME_REQUIRED", "xray subscription name is required")
		}
		subscription.Name = name
	}
	if input.URL != nil {
		rawURL := strings.TrimSpace(*input.URL)
		if _, parseErr := url.ParseRequestURI(rawURL); parseErr != nil {
			return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_URL_INVALID", "xray subscription url is invalid")
		}
		subscription.URL = rawURL
	}
	if input.Enabled != nil {
		subscription.Enabled = *input.Enabled
	}
	if input.UserAgent != nil {
		subscription.UserAgent = strings.TrimSpace(*input.UserAgent)
	}
	if input.RefreshIntervalMinutes != nil {
		if *input.RefreshIntervalMinutes <= 0 {
			return nil, infraerrors.BadRequest("XRAY_SUBSCRIPTION_REFRESH_INTERVAL_INVALID", "xray subscription refresh interval must be greater than 0")
		}
		subscription.RefreshIntervalMinutes = *input.RefreshIntervalMinutes
	}

	if err := s.subscriptionRepo.Update(ctx, subscription); err != nil {
		return nil, err
	}
	return subscription, nil
}

func (s *XrayAdminService) DeleteSubscription(ctx context.Context, id int64) error {
	if _, err := s.subscriptionRepo.GetByID(ctx, id); err != nil {
		return err
	}

	nodes, err := s.nodeRepo.ListBySubscriptionID(ctx, id)
	if err != nil {
		return err
	}
	instances, err := s.instanceRepo.List(ctx)
	if err != nil {
		return err
	}

	nodeIDs := make(map[int64]struct{}, len(nodes))
	for _, node := range nodes {
		nodeIDs[node.ID] = struct{}{}
	}

	for _, instance := range instances {
		if _, ok := nodeIDs[instance.NodeID]; !ok {
			continue
		}
		if err := s.deleteInstanceInternal(ctx, instance.ID); err != nil {
			return err
		}
	}

	if s.entClient != nil {
		if _, err := s.entClient.XrayNode.Delete().Where(xraynode.SubscriptionIDEQ(id)).Exec(ctx); err != nil {
			return err
		}
	}
	return s.subscriptionRepo.Delete(ctx, id)
}

func (s *XrayAdminService) SyncSubscription(ctx context.Context, id int64) (*XraySubscriptionSyncResult, error) {
	subscription, err := s.subscriptionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	content, err := s.fetchSubscriptionContent(ctx, subscription.URL, subscription.UserAgent)
	if err != nil {
		return nil, s.markSubscriptionSyncError(ctx, id, err)
	}
	nodes, err := ParseXraySubscription(content)
	if err != nil {
		return nil, s.markSubscriptionSyncError(ctx, id, err)
	}

	for i := range nodes {
		nodes[i].SubscriptionID = id
		nodes[i].Enabled = true
	}
	if err := s.nodeRepo.ReplaceForSubscription(ctx, id, nodes); err != nil {
		return nil, s.markSubscriptionSyncError(ctx, id, err)
	}

	now := time.Now()
	empty := ""
	if err := s.subscriptionRepo.UpdateSyncState(ctx, id, XraySubscriptionSyncStateUpdate{
		LastSyncAt:     &now,
		LastSyncStatus: XraySyncStatusSuccess,
		LastError:      &empty,
	}); err != nil {
		return nil, err
	}

	updated, err := s.subscriptionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	latestNodes, err := s.nodeRepo.ListBySubscriptionID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &XraySubscriptionSyncResult{
		Subscription: *updated,
		Nodes:        latestNodes,
	}, nil
}

func (s *XrayAdminService) ListNodesBySubscription(ctx context.Context, subscriptionID int64) ([]XrayNode, error) {
	return s.nodeRepo.ListBySubscriptionID(ctx, subscriptionID)
}

func (s *XrayAdminService) GetNode(ctx context.Context, id int64) (*XrayNode, error) {
	return s.nodeRepo.GetByID(ctx, id)
}

func (s *XrayAdminService) ListInstances(ctx context.Context) ([]XrayInstance, error) {
	return s.instanceRepo.List(ctx)
}

func (s *XrayAdminService) GetInstance(ctx context.Context, id int64) (*XrayInstance, error) {
	return s.instanceRepo.GetByID(ctx, id)
}

func (s *XrayAdminService) CreateInstance(ctx context.Context, input *XrayInstanceCreateInput) (*XrayInstance, error) {
	if input == nil {
		return nil, infraerrors.BadRequest("XRAY_INSTANCE_INPUT_REQUIRED", "xray instance input is required")
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, infraerrors.BadRequest("XRAY_INSTANCE_NAME_REQUIRED", "xray instance name is required")
	}
	if input.NodeID <= 0 {
		return nil, infraerrors.BadRequest("XRAY_INSTANCE_NODE_REQUIRED", "xray instance node_id is required")
	}
	if _, err := s.nodeRepo.GetByID(ctx, input.NodeID); err != nil {
		return nil, err
	}

	listenHost := strings.TrimSpace(input.ListenHost)
	if listenHost == "" {
		listenHost = "127.0.0.1"
	}
	inboundType := strings.TrimSpace(input.InboundType)
	if inboundType == "" {
		inboundType = XrayInboundTypeSocks5
	}

	existingInstances, err := s.instanceRepo.List(ctx)
	if err != nil {
		return nil, err
	}
	existingPorts := make([]int, 0, len(existingInstances))
	for _, instance := range existingInstances {
		existingPorts = append(existingPorts, instance.ListenPort)
	}
	listenPort, err := s.allocator.Allocate(listenHost, input.ListenPort, existingPorts)
	if err != nil {
		return nil, infraerrors.BadRequest("XRAY_INSTANCE_LISTEN_PORT_INVALID", err.Error())
	}

	instance := &XrayInstance{
		Name:        name,
		NodeID:      input.NodeID,
		Enabled:     input.Enabled,
		IsDefault:   false,
		ListenHost:  listenHost,
		ListenPort:  listenPort,
		InboundType: inboundType,
		Status:      XrayInstanceStatusStopped,
		AutoStart:   input.AutoStart,
	}
	if err := s.instanceRepo.Create(ctx, instance); err != nil {
		return nil, err
	}
	if input.IsDefault {
		if err := s.instanceRepo.SetDefault(ctx, instance.ID); err != nil {
			return nil, err
		}
		return s.instanceRepo.GetByID(ctx, instance.ID)
	}
	return instance, nil
}

func (s *XrayAdminService) UpdateInstance(ctx context.Context, id int64, input *XrayInstanceUpdateInput) (*XrayInstance, error) {
	if input == nil {
		return nil, infraerrors.BadRequest("XRAY_INSTANCE_INPUT_REQUIRED", "xray instance input is required")
	}
	instance, err := s.instanceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, infraerrors.BadRequest("XRAY_INSTANCE_NAME_REQUIRED", "xray instance name is required")
		}
		instance.Name = name
	}
	if input.NodeID != nil {
		if *input.NodeID <= 0 {
			return nil, infraerrors.BadRequest("XRAY_INSTANCE_NODE_REQUIRED", "xray instance node_id is required")
		}
		if _, err := s.nodeRepo.GetByID(ctx, *input.NodeID); err != nil {
			return nil, err
		}
		instance.NodeID = *input.NodeID
	}
	if input.Enabled != nil {
		instance.Enabled = *input.Enabled
	}
	if input.ListenHost != nil {
		host := strings.TrimSpace(*input.ListenHost)
		if host == "" {
			return nil, infraerrors.BadRequest("XRAY_INSTANCE_LISTEN_HOST_REQUIRED", "xray instance listen_host is required")
		}
		instance.ListenHost = host
	}
	if input.InboundType != nil {
		inboundType := strings.TrimSpace(*input.InboundType)
		if inboundType == "" {
			return nil, infraerrors.BadRequest("XRAY_INSTANCE_INBOUND_TYPE_REQUIRED", "xray instance inbound_type is required")
		}
		instance.InboundType = inboundType
	}
	if input.AutoStart != nil {
		instance.AutoStart = *input.AutoStart
	}
	if input.ListenPort != nil {
		existingInstances, err := s.instanceRepo.List(ctx)
		if err != nil {
			return nil, err
		}
		existingPorts := make([]int, 0, len(existingInstances))
		for _, item := range existingInstances {
			if item.ID == instance.ID {
				continue
			}
			existingPorts = append(existingPorts, item.ListenPort)
		}
		listenPort, err := s.allocator.Allocate(instance.ListenHost, input.ListenPort, existingPorts)
		if err != nil {
			return nil, infraerrors.BadRequest("XRAY_INSTANCE_LISTEN_PORT_INVALID", err.Error())
		}
		instance.ListenPort = listenPort
	}

	if err := s.instanceRepo.Update(ctx, instance); err != nil {
		return nil, err
	}
	return instance, nil
}

func (s *XrayAdminService) DeleteInstance(ctx context.Context, id int64) error {
	return s.deleteInstanceInternal(ctx, id)
}

func (s *XrayAdminService) StartInstance(ctx context.Context, id int64) (*XrayInstance, error) {
	instance, err := s.instanceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	node, err := s.nodeRepo.GetByID(ctx, instance.NodeID)
	if err != nil {
		return nil, err
	}
	if s.runtime == nil {
		return nil, infraerrors.ServiceUnavailable("XRAY_RUNTIME_UNAVAILABLE", "xray runtime is not configured")
	}
	if err := s.runtime.Start(ctx, instance, node); err != nil {
		return nil, err
	}
	return s.instanceRepo.GetByID(ctx, id)
}

func (s *XrayAdminService) StopInstance(ctx context.Context, id int64) (*XrayInstance, error) {
	instance, err := s.instanceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s.runtime == nil {
		return nil, infraerrors.ServiceUnavailable("XRAY_RUNTIME_UNAVAILABLE", "xray runtime is not configured")
	}
	if err := s.runtime.Stop(ctx, instance); err != nil {
		return nil, err
	}
	return s.instanceRepo.GetByID(ctx, id)
}

func (s *XrayAdminService) SetDefaultInstance(ctx context.Context, id int64) (*XrayInstance, error) {
	if err := s.instanceRepo.SetDefault(ctx, id); err != nil {
		return nil, err
	}
	return s.instanceRepo.GetByID(ctx, id)
}

func (s *XrayAdminService) deleteInstanceInternal(ctx context.Context, id int64) error {
	instance, err := s.instanceRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if s.runtime != nil && (instance.PID != nil || instance.Status == XrayInstanceStatusRunning || instance.Status == XrayInstanceStatusStarting || instance.Status == XrayInstanceStatusStopping) {
		if err := s.runtime.Stop(ctx, instance); err != nil {
			return err
		}
	}
	if s.entClient != nil {
		if _, err := s.entClient.Account.Update().
			Where(account.XrayInstanceIDEQ(id)).
			ClearXrayInstanceID().
			Save(ctx); err != nil {
			return err
		}
	}
	return s.instanceRepo.Delete(ctx, id)
}

func (s *XrayAdminService) fetchSubscriptionContent(ctx context.Context, rawURL string, userAgent string) (string, error) {
	if s.httpClient == nil {
		s.httpClient = &http.Client{Timeout: defaultXraySubscriptionFetchTimeout}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(userAgent) != "" {
		req.Header.Set("User-Agent", strings.TrimSpace(userAgent))
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("xray subscription fetch failed with status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (s *XrayAdminService) markSubscriptionSyncError(ctx context.Context, id int64, err error) error {
	if err == nil {
		return nil
	}
	now := time.Now()
	message := err.Error()
	_ = s.subscriptionRepo.UpdateSyncState(ctx, id, XraySubscriptionSyncStateUpdate{
		LastSyncAt:     &now,
		LastSyncStatus: XraySyncStatusError,
		LastError:      &message,
	})
	return err
}

var _ XrayRuntimeManager = (*XrayRuntimeService)(nil)
