package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestXraySubscriptionRepository_CreateListAndUpdateSyncState(t *testing.T) {
	client := newXrayRepoSQLiteClient(t)
	repo := NewXraySubscriptionRepository(client)
	ctx := context.Background()

	sub := &service.XraySubscription{
		Name:                   "airport-a",
		URL:                    "https://example.com/sub",
		Enabled:                true,
		UserAgent:              "Sub2API-Test",
		RefreshIntervalMinutes: 60,
	}

	require.NoError(t, repo.Create(ctx, sub))
	require.NotZero(t, sub.ID)

	list, err := repo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.Equal(t, sub.ID, list[0].ID)

	syncedAt := time.Now().UTC().Truncate(time.Second)
	lastErr := "temporary upstream error"
	require.NoError(t, repo.UpdateSyncState(ctx, sub.ID, service.XraySubscriptionSyncStateUpdate{
		LastSyncAt:     &syncedAt,
		LastSyncStatus: service.XraySyncStatusError,
		LastError:      &lastErr,
	}))

	got, err := repo.GetByID(ctx, sub.ID)
	require.NoError(t, err)
	require.NotNil(t, got.LastSyncAt)
	require.WithinDuration(t, syncedAt, *got.LastSyncAt, time.Second)
	require.Equal(t, service.XraySyncStatusError, got.LastSyncStatus)
	require.Equal(t, lastErr, got.LastError)

	require.NoError(t, repo.Delete(ctx, sub.ID))
	_, err = repo.GetByID(ctx, sub.ID)
	require.ErrorIs(t, err, service.ErrXraySubscriptionNotFound)
}
