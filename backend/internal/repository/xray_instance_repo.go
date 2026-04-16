package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/xrayinstance"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type xrayInstanceRepository struct {
	client *ent.Client
}

func NewXrayInstanceRepository(client *ent.Client) service.XrayInstanceRepository {
	return &xrayInstanceRepository{client: client}
}

func (r *xrayInstanceRepository) Create(ctx context.Context, instance *service.XrayInstance) error {
	builder := r.client.XrayInstance.Create().
		SetName(instance.Name).
		SetNodeID(instance.NodeID).
		SetEnabled(instance.Enabled).
		SetIsDefault(instance.IsDefault).
		SetListenHost(instance.ListenHost).
		SetListenPort(instance.ListenPort).
		SetInboundType(instance.InboundType).
		SetStatus(instance.Status).
		SetAutoStart(instance.AutoStart)

	if instance.PID != nil {
		builder.SetPid(*instance.PID)
	}
	if instance.ConfigPath != "" {
		builder.SetConfigPath(instance.ConfigPath)
	}
	if instance.LogPath != "" {
		builder.SetLogPath(instance.LogPath)
	}
	if instance.LastStartedAt != nil {
		builder.SetLastStartedAt(*instance.LastStartedAt)
	}
	if instance.LastStoppedAt != nil {
		builder.SetLastStoppedAt(*instance.LastStoppedAt)
	}
	if instance.LastError != "" {
		builder.SetLastError(instance.LastError)
	}

	entity, err := builder.Save(ctx)
	if err != nil {
		return err
	}
	applyXrayInstanceEntity(instance, entity)
	return nil
}

func (r *xrayInstanceRepository) GetByID(ctx context.Context, id int64) (*service.XrayInstance, error) {
	entity, err := r.client.XrayInstance.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, service.ErrXrayInstanceNotFound
		}
		return nil, err
	}
	return xrayInstanceEntityToService(entity), nil
}

func (r *xrayInstanceRepository) List(ctx context.Context) ([]service.XrayInstance, error) {
	entities, err := r.client.XrayInstance.Query().
		Order(ent.Asc(xrayinstance.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]service.XrayInstance, 0, len(entities))
	for _, entity := range entities {
		out = append(out, *xrayInstanceEntityToService(entity))
	}
	return out, nil
}

func (r *xrayInstanceRepository) Update(ctx context.Context, instance *service.XrayInstance) error {
	builder := r.client.XrayInstance.UpdateOneID(instance.ID).
		SetName(instance.Name).
		SetNodeID(instance.NodeID).
		SetEnabled(instance.Enabled).
		SetIsDefault(instance.IsDefault).
		SetListenHost(instance.ListenHost).
		SetListenPort(instance.ListenPort).
		SetInboundType(instance.InboundType).
		SetStatus(instance.Status).
		SetAutoStart(instance.AutoStart)

	if instance.PID != nil {
		builder.SetPid(*instance.PID)
	} else {
		builder.ClearPid()
	}
	if instance.ConfigPath != "" {
		builder.SetConfigPath(instance.ConfigPath)
	} else {
		builder.ClearConfigPath()
	}
	if instance.LogPath != "" {
		builder.SetLogPath(instance.LogPath)
	} else {
		builder.ClearLogPath()
	}
	if instance.LastStartedAt != nil {
		builder.SetLastStartedAt(*instance.LastStartedAt)
	} else {
		builder.ClearLastStartedAt()
	}
	if instance.LastStoppedAt != nil {
		builder.SetLastStoppedAt(*instance.LastStoppedAt)
	} else {
		builder.ClearLastStoppedAt()
	}
	if instance.LastError != "" {
		builder.SetLastError(instance.LastError)
	} else {
		builder.ClearLastError()
	}

	entity, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return service.ErrXrayInstanceNotFound
		}
		return err
	}
	applyXrayInstanceEntity(instance, entity)
	return nil
}

func (r *xrayInstanceRepository) Delete(ctx context.Context, id int64) error {
	err := r.client.XrayInstance.DeleteOneID(id).Exec(ctx)
	if ent.IsNotFound(err) {
		return service.ErrXrayInstanceNotFound
	}
	return err
}

func (r *xrayInstanceRepository) SetDefault(ctx context.Context, id int64) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if err := tx.XrayInstance.Update().SetIsDefault(false).Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.XrayInstance.UpdateOneID(id).SetIsDefault(true).Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return service.ErrXrayInstanceNotFound
		}
		return err
	}
	return tx.Commit()
}

func (r *xrayInstanceRepository) UpdateRuntimeState(ctx context.Context, id int64, status string, pid *int, lastError *string) error {
	builder := r.client.XrayInstance.UpdateOneID(id).SetStatus(status)
	if pid != nil {
		builder.SetPid(*pid)
	} else {
		builder.ClearPid()
	}
	if lastError != nil {
		if *lastError == "" {
			builder.ClearLastError()
		} else {
			builder.SetLastError(*lastError)
		}
	}
	if _, err := builder.Save(ctx); err != nil {
		if ent.IsNotFound(err) {
			return service.ErrXrayInstanceNotFound
		}
		return err
	}
	return nil
}

func xrayInstanceEntityToService(entity *ent.XrayInstance) *service.XrayInstance {
	if entity == nil {
		return nil
	}
	var pid *int
	if entity.Pid != nil {
		value := *entity.Pid
		pid = &value
	}
	return &service.XrayInstance{
		ID:            entity.ID,
		Name:          entity.Name,
		NodeID:        entity.NodeID,
		Enabled:       entity.Enabled,
		IsDefault:     entity.IsDefault,
		ListenHost:    entity.ListenHost,
		ListenPort:    entity.ListenPort,
		InboundType:   entity.InboundType,
		Status:        entity.Status,
		PID:           pid,
		ConfigPath:    derefString(entity.ConfigPath),
		LogPath:       derefString(entity.LogPath),
		LastStartedAt: entity.LastStartedAt,
		LastStoppedAt: entity.LastStoppedAt,
		LastError:     derefString(entity.LastError),
		AutoStart:     entity.AutoStart,
		CreatedAt:     entity.CreatedAt,
		UpdatedAt:     entity.UpdatedAt,
	}
}

func applyXrayInstanceEntity(target *service.XrayInstance, entity *ent.XrayInstance) {
	if target == nil || entity == nil {
		return
	}
	applied := xrayInstanceEntityToService(entity)
	*target = *applied
}
