package service_test

import (
	"context"
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/account"
	"github.com/Wei-Shaw/sub2api/ent/enttest"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "modernc.org/sqlite"
)

type xrayAdminRuntimeStub struct {
	instanceRepo service.XrayInstanceRepository
	startCalls   []int64
	stopCalls    []int64
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func (s *xrayAdminRuntimeStub) Start(ctx context.Context, instance *service.XrayInstance, _ *service.XrayNode) error {
	s.startCalls = append(s.startCalls, instance.ID)
	pid := 4321
	empty := ""
	return s.instanceRepo.UpdateRuntimeState(ctx, instance.ID, service.XrayInstanceStatusRunning, &pid, &empty)
}

func (s *xrayAdminRuntimeStub) Stop(ctx context.Context, instance *service.XrayInstance) error {
	s.stopCalls = append(s.stopCalls, instance.ID)
	empty := ""
	return s.instanceRepo.UpdateRuntimeState(ctx, instance.ID, service.XrayInstanceStatusStopped, nil, &empty)
}

func newXrayAdminSQLiteClient(t *testing.T) *dbent.Client {
	t.Helper()

	name := strings.ReplaceAll(t.Name(), "/", "_")
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared&_fk=1", name)

	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	_, err = db.Exec("PRAGMA foreign_keys = ON")
	require.NoError(t, err)

	drv := entsql.OpenDB(dialect.SQLite, db)
	client := enttest.NewClient(t, enttest.WithOptions(dbent.Driver(drv)))
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestXrayAdminService_SyncManageAndDelete(t *testing.T) {
	client := newXrayAdminSQLiteClient(t)
	subRepo := repository.NewXraySubscriptionRepository(client)
	nodeRepo := repository.NewXrayNodeRepository(client)
	instanceRepo := repository.NewXrayInstanceRepository(client)
	runtime := &xrayAdminRuntimeStub{instanceRepo: instanceRepo}

	raw := strings.Join([]string{
		"vless://11111111-1111-1111-1111-111111111111@node-a.example.com:443?encryption=none&security=tls&type=ws&host=node-a.example.com&path=%2Fws&sni=node-a.example.com#Node-A",
		"trojan://super-secret@node-b.example.com:443?security=tls&type=tcp&sni=node-b.example.com#Node-B",
	}, "\n")
	httpClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			require.Equal(t, "Sub2API-Xray/1.0", r.Header.Get("User-Agent"))
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(base64.StdEncoding.EncodeToString([]byte(raw)))),
				Header:     make(http.Header),
			}, nil
		}),
	}
	allocator := service.NewXrayPortAllocator(service.XrayPortAllocatorOptions{
		PortChecker: func(string, int) bool { return true },
	})

	svc := service.NewXrayAdminServiceWithOptions(
		subRepo,
		nodeRepo,
		instanceRepo,
		client,
		runtime,
		service.WithXrayAdminHTTPClient(httpClient),
		service.WithXrayAdminPortAllocator(allocator),
	)

	subscription, err := svc.CreateSubscription(context.Background(), &service.XraySubscriptionCreateInput{
		Name:                   "Airport-A",
		URL:                    "https://example.com/subscription-a",
		Enabled:                true,
		UserAgent:              "Sub2API-Xray/1.0",
		RefreshIntervalMinutes: 30,
	})
	require.NoError(t, err)
	require.NotZero(t, subscription.ID)

	syncResult, err := svc.SyncSubscription(context.Background(), subscription.ID)
	require.NoError(t, err)
	require.Equal(t, subscription.ID, syncResult.Subscription.ID)
	require.Len(t, syncResult.Nodes, 2)
	require.Equal(t, service.XraySyncStatusSuccess, syncResult.Subscription.LastSyncStatus)

	nodes, err := svc.ListNodesBySubscription(context.Background(), subscription.ID)
	require.NoError(t, err)
	require.Len(t, nodes, 2)

	instance, err := svc.CreateInstance(context.Background(), &service.XrayInstanceCreateInput{
		Name:        "Instance-A",
		NodeID:      nodes[0].ID,
		Enabled:     true,
		ListenHost:  "127.0.0.1",
		InboundType: service.XrayInboundTypeSocks5,
	})
	require.NoError(t, err)
	require.Equal(t, 11080, instance.ListenPort)
	require.Equal(t, service.XrayInstanceStatusStopped, instance.Status)

	accountEntity, err := client.Account.Create().
		SetName("bound-account").
		SetPlatform("openai").
		SetType("apikey").
		SetCredentials(map[string]any{"api_key": "sk-test"}).
		SetExtra(map[string]any{}).
		SetStatus("active").
		SetXrayInstanceID(instance.ID).
		Save(context.Background())
	require.NoError(t, err)

	started, err := svc.StartInstance(context.Background(), instance.ID)
	require.NoError(t, err)
	require.Equal(t, service.XrayInstanceStatusRunning, started.Status)
	require.Equal(t, []int64{instance.ID}, runtime.startCalls)

	second, err := svc.CreateInstance(context.Background(), &service.XrayInstanceCreateInput{
		Name:        "Instance-B",
		NodeID:      nodes[1].ID,
		Enabled:     true,
		ListenHost:  "127.0.0.1",
		InboundType: service.XrayInboundTypeSocks5,
	})
	require.NoError(t, err)
	require.Equal(t, 11081, second.ListenPort)

	defaulted, err := svc.SetDefaultInstance(context.Background(), second.ID)
	require.NoError(t, err)
	require.True(t, defaulted.IsDefault)

	stopped, err := svc.StopInstance(context.Background(), instance.ID)
	require.NoError(t, err)
	require.Equal(t, service.XrayInstanceStatusStopped, stopped.Status)
	require.Equal(t, []int64{instance.ID}, runtime.stopCalls)

	require.NoError(t, svc.DeleteInstance(context.Background(), instance.ID))
	_, err = instanceRepo.GetByID(context.Background(), instance.ID)
	require.ErrorIs(t, err, service.ErrXrayInstanceNotFound)

	boundAccount, err := client.Account.Get(context.Background(), accountEntity.ID)
	require.NoError(t, err)
	require.Nil(t, boundAccount.XrayInstanceID)

	require.NoError(t, svc.DeleteSubscription(context.Background(), subscription.ID))
	_, err = subRepo.GetByID(context.Background(), subscription.ID)
	require.ErrorIs(t, err, service.ErrXraySubscriptionNotFound)
	remainingNodes, err := nodeRepo.ListBySubscriptionID(context.Background(), subscription.ID)
	require.NoError(t, err)
	require.Len(t, remainingNodes, 0)

	count, err := client.Account.Query().Where(account.XrayInstanceIDNotNil()).Count(context.Background())
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestXrayAdminService_SyncFailurePersistsErrorState(t *testing.T) {
	client := newXrayAdminSQLiteClient(t)
	subRepo := repository.NewXraySubscriptionRepository(client)
	nodeRepo := repository.NewXrayNodeRepository(client)
	instanceRepo := repository.NewXrayInstanceRepository(client)
	runtime := &xrayAdminRuntimeStub{instanceRepo: instanceRepo}

	httpClient := &http.Client{
		Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusBadGateway,
				Body:       io.NopCloser(strings.NewReader("broken")),
				Header:     make(http.Header),
			}, nil
		}),
	}
	allocator := service.NewXrayPortAllocator(service.XrayPortAllocatorOptions{
		PortChecker: func(string, int) bool { return true },
	})

	svc := service.NewXrayAdminServiceWithOptions(
		subRepo,
		nodeRepo,
		instanceRepo,
		client,
		runtime,
		service.WithXrayAdminHTTPClient(httpClient),
		service.WithXrayAdminPortAllocator(allocator),
	)
	subscription, err := svc.CreateSubscription(context.Background(), &service.XraySubscriptionCreateInput{
		Name:                   "Airport-B",
		URL:                    "https://example.com/subscription-b",
		Enabled:                true,
		RefreshIntervalMinutes: 15,
	})
	require.NoError(t, err)

	_, err = svc.SyncSubscription(context.Background(), subscription.ID)
	require.Error(t, err)

	updated, err := subRepo.GetByID(context.Background(), subscription.ID)
	require.NoError(t, err)
	require.Equal(t, service.XraySyncStatusError, updated.LastSyncStatus)
	require.NotEmpty(t, updated.LastError)
}
