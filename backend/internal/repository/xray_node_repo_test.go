package repository

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestXrayNodeRepository_ReplaceForSubscriptionDisablesAbsentNodes(t *testing.T) {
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

	repo := NewXrayNodeRepository(client)

	initial := []service.XrayNode{
		{
			SubscriptionID: sub.ID,
			Name:           "node-a",
			Protocol:       service.XrayProtocolVLESS,
			Server:         "a.example.com",
			ServerPort:     443,
			RawLink:        "vless://node-a",
			NodeHash:       "hash-a",
			Enabled:        true,
			TLSEnabled:     true,
			Network:        "ws",
			SecurityMode:   "tls",
			Metadata:       map[string]any{"id": "uuid-a"},
		},
		{
			SubscriptionID: sub.ID,
			Name:           "node-b",
			Protocol:       service.XrayProtocolTrojan,
			Server:         "b.example.com",
			ServerPort:     443,
			RawLink:        "trojan://node-b",
			NodeHash:       "hash-b",
			Enabled:        true,
			TLSEnabled:     true,
			Network:        "tcp",
			SecurityMode:   "tls",
			Metadata:       map[string]any{"password": "secret"},
		},
	}

	require.NoError(t, repo.ReplaceForSubscription(ctx, sub.ID, initial))

	refresh := []service.XrayNode{
		{
			SubscriptionID: sub.ID,
			Name:           "node-a-renamed",
			Protocol:       service.XrayProtocolVLESS,
			Server:         "a.example.com",
			ServerPort:     443,
			RawLink:        "vless://node-a",
			NodeHash:       "hash-a",
			Enabled:        true,
			TLSEnabled:     true,
			Network:        "grpc",
			SecurityMode:   "tls",
			Metadata:       map[string]any{"id": "uuid-a", "serviceName": "svc"},
		},
		{
			SubscriptionID: sub.ID,
			Name:           "node-c",
			Protocol:       service.XrayProtocolShadowsocks,
			Server:         "c.example.com",
			ServerPort:     8388,
			RawLink:        "ss://node-c",
			NodeHash:       "hash-c",
			Enabled:        true,
			TLSEnabled:     false,
			Network:        "tcp",
			SecurityMode:   "none",
			Metadata:       map[string]any{"method": "aes-256-gcm", "password": "pwd"},
		},
		{
			SubscriptionID: sub.ID,
			Name:           "node-c-duplicate",
			Protocol:       service.XrayProtocolShadowsocks,
			Server:         "c.example.com",
			ServerPort:     8388,
			RawLink:        "ss://node-c",
			NodeHash:       "hash-c",
			Enabled:        true,
			TLSEnabled:     false,
			Network:        "tcp",
			SecurityMode:   "none",
			Metadata:       map[string]any{"method": "aes-256-gcm", "password": "pwd"},
		},
	}

	require.NoError(t, repo.ReplaceForSubscription(ctx, sub.ID, refresh))

	allNodes, err := repo.ListBySubscriptionID(ctx, sub.ID)
	require.NoError(t, err)
	require.Len(t, allNodes, 3)

	byHash := make(map[string]service.XrayNode, len(allNodes))
	for _, node := range allNodes {
		byHash[node.NodeHash] = node
	}

	require.Equal(t, "node-a-renamed", byHash["hash-a"].Name)
	require.Equal(t, "grpc", byHash["hash-a"].Network)
	require.False(t, byHash["hash-b"].Enabled)
	require.True(t, byHash["hash-c"].Enabled)

	enabledNodes, err := repo.ListEnabledBySubscriptionID(ctx, sub.ID)
	require.NoError(t, err)
	require.Len(t, enabledNodes, 2)
}
