package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/xraysubscription"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type xraySubscriptionRepository struct {
	client *ent.Client
}

func NewXraySubscriptionRepository(client *ent.Client) service.XraySubscriptionRepository {
	return &xraySubscriptionRepository{client: client}
}

func (r *xraySubscriptionRepository) Create(ctx context.Context, subscription *service.XraySubscription) error {
	created, err := r.client.XraySubscription.Create().
		SetName(subscription.Name).
		SetURL(subscription.URL).
		SetEnabled(subscription.Enabled).
		SetUserAgent(subscription.UserAgent).
		SetRefreshIntervalMinutes(subscription.RefreshIntervalMinutes).
		Save(ctx)
	if err != nil {
		return err
	}
	applyXraySubscriptionEntity(subscription, created)
	return nil
}

func (r *xraySubscriptionRepository) GetByID(ctx context.Context, id int64) (*service.XraySubscription, error) {
	entity, err := r.client.XraySubscription.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, service.ErrXraySubscriptionNotFound
		}
		return nil, err
	}
	return xraySubscriptionEntityToService(entity), nil
}

func (r *xraySubscriptionRepository) List(ctx context.Context) ([]service.XraySubscription, error) {
	entities, err := r.client.XraySubscription.Query().
		Order(ent.Asc(xraysubscription.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]service.XraySubscription, 0, len(entities))
	for _, entity := range entities {
		out = append(out, *xraySubscriptionEntityToService(entity))
	}
	return out, nil
}

func (r *xraySubscriptionRepository) Update(ctx context.Context, subscription *service.XraySubscription) error {
	builder := r.client.XraySubscription.UpdateOneID(subscription.ID).
		SetName(subscription.Name).
		SetURL(subscription.URL).
		SetEnabled(subscription.Enabled).
		SetUserAgent(subscription.UserAgent).
		SetRefreshIntervalMinutes(subscription.RefreshIntervalMinutes)

	if subscription.LastSyncAt != nil {
		builder.SetLastSyncAt(*subscription.LastSyncAt)
	} else {
		builder.ClearLastSyncAt()
	}
	if subscription.LastSyncStatus != "" {
		builder.SetLastSyncStatus(subscription.LastSyncStatus)
	}
	if subscription.LastError != "" {
		builder.SetLastError(subscription.LastError)
	} else {
		builder.ClearLastError()
	}

	updated, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return service.ErrXraySubscriptionNotFound
		}
		return err
	}
	applyXraySubscriptionEntity(subscription, updated)
	return nil
}

func (r *xraySubscriptionRepository) Delete(ctx context.Context, id int64) error {
	err := r.client.XraySubscription.DeleteOneID(id).Exec(ctx)
	if ent.IsNotFound(err) {
		return service.ErrXraySubscriptionNotFound
	}
	return err
}

func (r *xraySubscriptionRepository) UpdateSyncState(ctx context.Context, id int64, update service.XraySubscriptionSyncStateUpdate) error {
	builder := r.client.XraySubscription.UpdateOneID(id)
	if update.LastSyncAt != nil {
		builder.SetLastSyncAt(*update.LastSyncAt)
	}
	if update.LastSyncStatus != "" {
		builder.SetLastSyncStatus(update.LastSyncStatus)
	}
	if update.LastError != nil {
		if *update.LastError == "" {
			builder.ClearLastError()
		} else {
			builder.SetLastError(*update.LastError)
		}
	}

	if _, err := builder.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return service.ErrXraySubscriptionNotFound
		}
		return err
	}
	return nil
}

func xraySubscriptionEntityToService(entity *ent.XraySubscription) *service.XraySubscription {
	if entity == nil {
		return nil
	}
	return &service.XraySubscription{
		ID:                     entity.ID,
		Name:                   entity.Name,
		URL:                    entity.URL,
		Enabled:                entity.Enabled,
		UserAgent:              entity.UserAgent,
		RefreshIntervalMinutes: entity.RefreshIntervalMinutes,
		LastSyncAt:             entity.LastSyncAt,
		LastSyncStatus:         entity.LastSyncStatus,
		LastError:              derefString(entity.LastError),
		CreatedAt:              entity.CreatedAt,
		UpdatedAt:              entity.UpdatedAt,
	}
}

func applyXraySubscriptionEntity(target *service.XraySubscription, entity *ent.XraySubscription) {
	if target == nil || entity == nil {
		return
	}
	target.ID = entity.ID
	target.Name = entity.Name
	target.URL = entity.URL
	target.Enabled = entity.Enabled
	target.UserAgent = entity.UserAgent
	target.RefreshIntervalMinutes = entity.RefreshIntervalMinutes
	target.LastSyncAt = entity.LastSyncAt
	target.LastSyncStatus = entity.LastSyncStatus
	target.LastError = derefString(entity.LastError)
	target.CreatedAt = entity.CreatedAt
	target.UpdatedAt = entity.UpdatedAt
}
