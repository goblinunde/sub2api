package repository

import (
	"context"

	"github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/xraynode"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type xrayNodeRepository struct {
	client *ent.Client
}

func NewXrayNodeRepository(client *ent.Client) service.XrayNodeRepository {
	return &xrayNodeRepository{client: client}
}

func (r *xrayNodeRepository) GetByID(ctx context.Context, id int64) (*service.XrayNode, error) {
	entity, err := r.client.XrayNode.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, service.ErrXrayNodeNotFound
		}
		return nil, err
	}
	return xrayNodeEntityToService(entity), nil
}

func (r *xrayNodeRepository) ListBySubscriptionID(ctx context.Context, subscriptionID int64) ([]service.XrayNode, error) {
	entities, err := r.client.XrayNode.Query().
		Where(xraynode.SubscriptionIDEQ(subscriptionID)).
		Order(ent.Asc(xraynode.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return xrayNodeEntitiesToService(entities), nil
}

func (r *xrayNodeRepository) ListEnabledBySubscriptionID(ctx context.Context, subscriptionID int64) ([]service.XrayNode, error) {
	entities, err := r.client.XrayNode.Query().
		Where(
			xraynode.SubscriptionIDEQ(subscriptionID),
			xraynode.EnabledEQ(true),
		).
		Order(ent.Asc(xraynode.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return xrayNodeEntitiesToService(entities), nil
}

func (r *xrayNodeRepository) ReplaceForSubscription(ctx context.Context, subscriptionID int64, nodes []service.XrayNode) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	existing, err := tx.XrayNode.Query().
		Where(xraynode.SubscriptionIDEQ(subscriptionID)).
		All(ctx)
	if err != nil {
		return err
	}

	existingByHash := make(map[string]*ent.XrayNode, len(existing))
	for _, item := range existing {
		existingByHash[item.NodeHash] = item
	}

	deduped := make(map[string]service.XrayNode, len(nodes))
	order := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if node.NodeHash == "" {
			continue
		}
		if _, ok := deduped[node.NodeHash]; !ok {
			order = append(order, node.NodeHash)
		}
		node.SubscriptionID = subscriptionID
		deduped[node.NodeHash] = node
	}

	seen := make(map[string]struct{}, len(deduped))
	for _, hash := range order {
		node := deduped[hash]
		seen[hash] = struct{}{}

		if current, ok := existingByHash[hash]; ok {
			builder := tx.XrayNode.UpdateOneID(current.ID).
				SetName(node.Name).
				SetProtocol(node.Protocol).
				SetServer(node.Server).
				SetServerPort(node.ServerPort).
				SetRawLink(node.RawLink).
				SetNodeHash(node.NodeHash).
				SetEnabled(node.Enabled).
				SetTLSEnabled(node.TLSEnabled).
				SetNetwork(node.Network).
				SetSecurityMode(node.SecurityMode).
				SetMetadataJSON(normalizeNodeMetadata(node.Metadata))
			if _, err := builder.Save(ctx); err != nil {
				return err
			}
			continue
		}

		if _, err := tx.XrayNode.Create().
			SetSubscriptionID(subscriptionID).
			SetName(node.Name).
			SetProtocol(node.Protocol).
			SetServer(node.Server).
			SetServerPort(node.ServerPort).
			SetRawLink(node.RawLink).
			SetNodeHash(node.NodeHash).
			SetEnabled(node.Enabled).
			SetTLSEnabled(node.TLSEnabled).
			SetNetwork(node.Network).
			SetSecurityMode(node.SecurityMode).
			SetMetadataJSON(normalizeNodeMetadata(node.Metadata)).
			Save(ctx); err != nil {
			return err
		}
	}

	for _, item := range existing {
		if _, ok := seen[item.NodeHash]; ok {
			continue
		}
		if _, err := tx.XrayNode.UpdateOneID(item.ID).SetEnabled(false).Save(ctx); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func xrayNodeEntitiesToService(entities []*ent.XrayNode) []service.XrayNode {
	out := make([]service.XrayNode, 0, len(entities))
	for _, entity := range entities {
		out = append(out, *xrayNodeEntityToService(entity))
	}
	return out
}

func xrayNodeEntityToService(entity *ent.XrayNode) *service.XrayNode {
	if entity == nil {
		return nil
	}
	return &service.XrayNode{
		ID:             entity.ID,
		SubscriptionID: entity.SubscriptionID,
		Name:           entity.Name,
		Protocol:       entity.Protocol,
		Server:         entity.Server,
		ServerPort:     entity.ServerPort,
		RawLink:        entity.RawLink,
		NodeHash:       entity.NodeHash,
		Enabled:        entity.Enabled,
		TLSEnabled:     entity.TLSEnabled,
		Network:        entity.Network,
		SecurityMode:   entity.SecurityMode,
		Metadata:       copyJSONMap(entity.MetadataJSON),
		CreatedAt:      entity.CreatedAt,
		UpdatedAt:      entity.UpdatedAt,
	}
}

func normalizeNodeMetadata(metadata map[string]any) map[string]any {
	if metadata == nil {
		return map[string]any{}
	}
	return metadata
}
