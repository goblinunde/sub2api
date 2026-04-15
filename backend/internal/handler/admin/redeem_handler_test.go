package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type redeemStatsHandlerRepoStub struct {
	stats *service.RedeemCodeStats
}

func (s *redeemStatsHandlerRepoStub) Create(_ context.Context, _ *service.RedeemCode) error {
	return nil
}
func (s *redeemStatsHandlerRepoStub) CreateBatch(_ context.Context, _ []service.RedeemCode) error {
	return nil
}
func (s *redeemStatsHandlerRepoStub) GetByID(_ context.Context, _ int64) (*service.RedeemCode, error) {
	return nil, nil
}
func (s *redeemStatsHandlerRepoStub) GetByCode(_ context.Context, _ string) (*service.RedeemCode, error) {
	return nil, nil
}
func (s *redeemStatsHandlerRepoStub) Update(_ context.Context, _ *service.RedeemCode) error {
	return nil
}
func (s *redeemStatsHandlerRepoStub) Delete(_ context.Context, _ int64) error { return nil }
func (s *redeemStatsHandlerRepoStub) Use(_ context.Context, _, _ int64) error { return nil }
func (s *redeemStatsHandlerRepoStub) List(_ context.Context, _ pagination.PaginationParams) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *redeemStatsHandlerRepoStub) ListWithFilters(_ context.Context, _ pagination.PaginationParams, _, _, _ string) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *redeemStatsHandlerRepoStub) ListByUser(_ context.Context, _ int64, _ int) ([]service.RedeemCode, error) {
	return nil, nil
}
func (s *redeemStatsHandlerRepoStub) ListByUserPaginated(_ context.Context, _ int64, _ pagination.PaginationParams, _ string) ([]service.RedeemCode, *pagination.PaginationResult, error) {
	return nil, nil, nil
}
func (s *redeemStatsHandlerRepoStub) SumPositiveBalanceByUser(_ context.Context, _ int64) (float64, error) {
	return 0, nil
}
func (s *redeemStatsHandlerRepoStub) GetStats(_ context.Context) (*service.RedeemCodeStats, error) {
	return s.stats, nil
}

// newCreateAndRedeemHandler creates a RedeemHandler with a non-nil (but minimal)
// RedeemService so that CreateAndRedeem's nil guard passes and we can test the
// parameter-validation layer that runs before any service call.
func newCreateAndRedeemHandler() *RedeemHandler {
	return &RedeemHandler{
		adminService:  newStubAdminService(),
		redeemService: &service.RedeemService{}, // non-nil to pass nil guard
	}
}

// postCreateAndRedeemValidation calls CreateAndRedeem and returns the response
// status code. For cases that pass validation and proceed into the service layer,
// a panic may occur (because RedeemService internals are nil); this is expected
// and treated as "validation passed" (returns 0 to indicate panic).
func postCreateAndRedeemValidation(t *testing.T, handler *RedeemHandler, body any) (code int) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	jsonBytes, err := json.Marshal(body)
	require.NoError(t, err)
	c.Request, _ = http.NewRequest(http.MethodPost, "/api/v1/admin/redeem-codes/create-and-redeem", bytes.NewReader(jsonBytes))
	c.Request.Header.Set("Content-Type", "application/json")

	defer func() {
		if r := recover(); r != nil {
			// Panic means we passed validation and entered service layer (expected for minimal stub).
			code = 0
		}
	}()
	handler.CreateAndRedeem(c)
	return w.Code
}

func TestCreateAndRedeem_TypeDefaultsToBalance(t *testing.T) {
	// 不传 type 字段时应默认 balance，不触发 subscription 校验。
	// 验证通过后进入 service 层会 panic（返回 0），说明默认值生效。
	h := newCreateAndRedeemHandler()
	code := postCreateAndRedeemValidation(t, h, map[string]any{
		"code":    "test-balance-default",
		"value":   10.0,
		"user_id": 1,
	})

	assert.NotEqual(t, http.StatusBadRequest, code,
		"omitting type should default to balance and pass validation")
}

func TestCreateAndRedeem_SubscriptionRequiresGroupID(t *testing.T) {
	h := newCreateAndRedeemHandler()
	code := postCreateAndRedeemValidation(t, h, map[string]any{
		"code":          "test-sub-no-group",
		"type":          "subscription",
		"value":         29.9,
		"user_id":       1,
		"validity_days": 30,
		// group_id 缺失
	})

	assert.Equal(t, http.StatusBadRequest, code)
}

func TestCreateAndRedeem_SubscriptionRequiresNonZeroValidityDays(t *testing.T) {
	groupID := int64(5)
	h := newCreateAndRedeemHandler()

	// zero should be rejected
	t.Run("zero", func(t *testing.T) {
		code := postCreateAndRedeemValidation(t, h, map[string]any{
			"code":          "test-sub-bad-days-zero",
			"type":          "subscription",
			"value":         29.9,
			"user_id":       1,
			"group_id":      groupID,
			"validity_days": 0,
		})

		assert.Equal(t, http.StatusBadRequest, code)
	})

	// negative should pass validation (used for refund/reduction)
	t.Run("negative_passes_validation", func(t *testing.T) {
		code := postCreateAndRedeemValidation(t, h, map[string]any{
			"code":          "test-sub-negative-days",
			"type":          "subscription",
			"value":         29.9,
			"user_id":       1,
			"group_id":      groupID,
			"validity_days": -7,
		})

		assert.NotEqual(t, http.StatusBadRequest, code,
			"negative validity_days should pass validation for refund")
	})
}

func TestCreateAndRedeem_SubscriptionValidParamsPassValidation(t *testing.T) {
	groupID := int64(5)
	h := newCreateAndRedeemHandler()
	code := postCreateAndRedeemValidation(t, h, map[string]any{
		"code":          "test-sub-valid",
		"type":          "subscription",
		"value":         29.9,
		"user_id":       1,
		"group_id":      groupID,
		"validity_days": 31,
	})

	assert.NotEqual(t, http.StatusBadRequest, code,
		"valid subscription params should pass validation")
}

func TestCreateAndRedeem_BalanceIgnoresSubscriptionFields(t *testing.T) {
	h := newCreateAndRedeemHandler()
	// balance 类型不传 group_id 和 validity_days，不应报 400
	code := postCreateAndRedeemValidation(t, h, map[string]any{
		"code":    "test-balance-no-extras",
		"type":    "balance",
		"value":   50.0,
		"user_id": 1,
	})

	assert.NotEqual(t, http.StatusBadRequest, code,
		"balance type should not require group_id or validity_days")
}

func TestRedeemHandler_GetStats(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := &redeemStatsHandlerRepoStub{
		stats: &service.RedeemCodeStats{
			TotalCodes:            6,
			ActiveCodes:           2,
			UsedCodes:             3,
			ExpiredCodes:          1,
			TotalValueDistributed: 99.5,
			ByType: map[string]int64{
				service.RedeemTypeBalance:     2,
				service.RedeemTypeConcurrency: 1,
			},
		},
	}
	h := NewRedeemHandler(newStubAdminService(), service.NewRedeemService(repo, nil, nil, nil, nil, nil, nil))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/admin/redeem-codes/stats", nil)

	h.GetStats(c)

	require.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Data service.RedeemCodeStats `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, int64(6), resp.Data.TotalCodes)
	require.Equal(t, int64(2), resp.Data.ActiveCodes)
	require.Equal(t, int64(1), resp.Data.ByType[service.RedeemTypeConcurrency])
	require.Contains(t, resp.Data.ByType, service.RedeemTypeInvitation)
}
