package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestXrayInstanceRepository_SetDefaultAndUpdateRuntimeState(t *testing.T) {
	client := newXrayRepoSQLiteClient(t)
	ctx := context.Background()

	sub, err := client.XraySubscription.Create().
		SetName("airport-a").
		SetURL("https://example.com/sub").
		SetEnabled(true).
		SetUserAgent("Sub2API-Test").
		SetRefreshIntervalMinutes(60).
		Save(ctx)
	require.NoError(t, err)

	node, err := client.XrayNode.Create().
		SetSubscriptionID(sub.ID).
		SetName("node-a").
		SetProtocol(service.XrayProtocolVLESS).
		SetServer("a.example.com").
		SetServerPort(443).
		SetRawLink("vless://node-a").
		SetNodeHash("hash-a").
		SetEnabled(true).
		SetTLSEnabled(true).
		SetNetwork("ws").
		SetSecurityMode("tls").
		SetMetadataJSON(map[string]any{"id": "uuid-a"}).
		Save(ctx)
	require.NoError(t, err)

	repo := NewXrayInstanceRepository(client)

	first := &service.XrayInstance{
		Name:        "instance-a",
		NodeID:      node.ID,
		Enabled:     true,
		ListenHost:  "127.0.0.1",
		ListenPort:  11080,
		InboundType: service.XrayInboundTypeSocks5,
		Status:      service.XrayInstanceStatusStopped,
	}
	second := &service.XrayInstance{
		Name:        "instance-b",
		NodeID:      node.ID,
		Enabled:     true,
		ListenHost:  "127.0.0.1",
		ListenPort:  11081,
		InboundType: service.XrayInboundTypeSocks5,
		Status:      service.XrayInstanceStatusStopped,
	}

	require.NoError(t, repo.Create(ctx, first))
	require.NoError(t, repo.Create(ctx, second))

	require.NoError(t, repo.SetDefault(ctx, second.ID))

	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 2)

	byID := make(map[int64]service.XrayInstance, len(list))
	for _, item := range list {
		byID[item.ID] = item
	}
	require.False(t, byID[first.ID].IsDefault)
	require.True(t, byID[second.ID].IsDefault)

	pid := 4321
	lastErr := "spawn failed"
	require.NoError(t, repo.UpdateRuntimeState(ctx, second.ID, service.XrayInstanceStatusError, &pid, &lastErr))

	got, err := repo.GetByID(ctx, second.ID)
	require.NoError(t, err)
	require.Equal(t, service.XrayInstanceStatusError, got.Status)
	require.NotNil(t, got.PID)
	require.Equal(t, pid, *got.PID)
	require.Equal(t, lastErr, got.LastError)

	require.NoError(t, repo.Delete(ctx, first.ID))
	_, err = repo.GetByID(ctx, first.ID)
	require.ErrorIs(t, err, service.ErrXrayInstanceNotFound)
}
