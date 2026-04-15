package service

import (
	"context"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

type redeemStatsRepoStub struct {
	stats *RedeemCodeStats
	err   error
}

func (s *redeemStatsRepoStub) Create(context.Context, *RedeemCode) error { return nil }
func (s *redeemStatsRepoStub) CreateBatch(context.Context, []RedeemCode) error {
	return nil
}
func (s *redeemStatsRepoStub) GetByID(context.Context, int64) (*RedeemCode, error) {
	return nil, nil
}
func (s *redeemStatsRepoStub) GetByCode(context.Context, string) (*RedeemCode, error) {
	return nil, nil
}
func (s *redeemStatsRepoStub) Update(context.Context, *RedeemCode) error { return nil }
func (s *redeemStatsRepoStub) Delete(context.Context, int64) error       { return nil }
func (s *redeemStatsRepoStub) Use(context.Context, int64, int64) error   { return nil }
func (s *redeemStatsRepoStub) List(context.Context, pagination.PaginationParams) ([]RedeemCode, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *redeemStatsRepoStub) ListWithFilters(context.Context, pagination.PaginationParams, string, string, string) ([]RedeemCode, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *redeemStatsRepoStub) ListByUser(context.Context, int64, int) ([]RedeemCode, error) {
	return nil, nil
}
func (s *redeemStatsRepoStub) ListByUserPaginated(context.Context, int64, pagination.PaginationParams, string) ([]RedeemCode, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *redeemStatsRepoStub) SumPositiveBalanceByUser(context.Context, int64) (float64, error) {
	return 0, nil
}
func (s *redeemStatsRepoStub) GetStats(context.Context) (*RedeemCodeStats, error) {
	return s.stats, s.err
}

func TestRedeemService_GetStats_FillsMissingTypes(t *testing.T) {
	repo := &redeemStatsRepoStub{
		stats: &RedeemCodeStats{
			TotalCodes:            3,
			ActiveCodes:           1,
			UsedCodes:             2,
			ExpiredCodes:          0,
			TotalValueDistributed: 12.5,
			ByType: map[string]int64{
				RedeemTypeBalance: 2,
			},
		},
	}
	svc := NewRedeemService(repo, nil, nil, nil, nil, nil, nil)

	stats, err := svc.GetStats(context.Background())
	require.NoError(t, err)
	require.Equal(t, int64(3), stats.TotalCodes)
	require.Equal(t, int64(2), stats.ByType[RedeemTypeBalance])
	require.Contains(t, stats.ByType, RedeemTypeConcurrency)
	require.Contains(t, stats.ByType, RedeemTypeSubscription)
	require.Contains(t, stats.ByType, RedeemTypeInvitation)
	require.Contains(t, stats.ByType, AdjustmentTypeAdminBalance)
	require.Contains(t, stats.ByType, AdjustmentTypeAdminConcurrency)
}

func TestRedeemService_GetStats_NilRepoReturnsZeroStats(t *testing.T) {
	svc := &RedeemService{}

	stats, err := svc.GetStats(context.Background())
	require.NoError(t, err)
	require.Zero(t, stats.TotalCodes)
	require.Equal(t, int64(0), stats.ByType[RedeemTypeBalance])
	require.Equal(t, int64(0), stats.ByType[AdjustmentTypeAdminConcurrency])
}
