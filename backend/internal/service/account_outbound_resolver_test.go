//go:build unit

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

type outboundResolverSettingRepoStub struct {
	values map[string]string
}

func (s *outboundResolverSettingRepoStub) Get(context.Context, string) (*Setting, error) {
	panic("unexpected Get call")
}

func (s *outboundResolverSettingRepoStub) GetValue(_ context.Context, key string) (string, error) {
	if s.values == nil {
		return "", ErrSettingNotFound
	}
	value, ok := s.values[key]
	if !ok {
		return "", ErrSettingNotFound
	}
	return value, nil
}

func (s *outboundResolverSettingRepoStub) Set(context.Context, string, string) error {
	panic("unexpected Set call")
}

func (s *outboundResolverSettingRepoStub) GetMultiple(context.Context, []string) (map[string]string, error) {
	panic("unexpected GetMultiple call")
}

func (s *outboundResolverSettingRepoStub) SetMultiple(context.Context, map[string]string) error {
	panic("unexpected SetMultiple call")
}

func (s *outboundResolverSettingRepoStub) GetAll(context.Context) (map[string]string, error) {
	panic("unexpected GetAll call")
}

func (s *outboundResolverSettingRepoStub) Delete(context.Context, string) error {
	panic("unexpected Delete call")
}

type outboundResolverXrayRepoStub struct {
	instances map[int64]*XrayInstance
}

func (s *outboundResolverXrayRepoStub) Create(context.Context, *XrayInstance) error {
	panic("unexpected Create call")
}

func (s *outboundResolverXrayRepoStub) GetByID(_ context.Context, id int64) (*XrayInstance, error) {
	if s.instances == nil {
		return nil, ErrXrayInstanceNotFound
	}
	instance, ok := s.instances[id]
	if !ok {
		return nil, ErrXrayInstanceNotFound
	}
	return instance, nil
}

func (s *outboundResolverXrayRepoStub) List(context.Context) ([]XrayInstance, error) {
	panic("unexpected List call")
}

func (s *outboundResolverXrayRepoStub) Update(context.Context, *XrayInstance) error {
	panic("unexpected Update call")
}

func (s *outboundResolverXrayRepoStub) Delete(context.Context, int64) error {
	panic("unexpected Delete call")
}

func (s *outboundResolverXrayRepoStub) SetDefault(context.Context, int64) error {
	panic("unexpected SetDefault call")
}

func (s *outboundResolverXrayRepoStub) UpdateRuntimeState(context.Context, int64, string, *int, *string) error {
	panic("unexpected UpdateRuntimeState call")
}

func TestResolveAccountProxyURLWithFallback_PrefersExplicitProxy(t *testing.T) {
	proxyID := int64(11)
	xrayID := int64(21)

	account := &Account{
		ProxyID: &proxyID,
		Proxy: &Proxy{
			Protocol: "socks5",
			Host:     "proxy.example.com",
			Port:     1080,
			Username: "user",
			Password: "pass",
		},
		XrayInstanceID: &xrayID,
		XrayInstance: &XrayInstance{
			ID:          xrayID,
			Enabled:     true,
			ListenHost:  "127.0.0.1",
			ListenPort:  11080,
			InboundType: XrayInboundTypeSocks5,
			Status:      XrayInstanceStatusRunning,
		},
	}

	url := resolveAccountProxyURLWithFallback(context.Background(), account, nil, nil)
	require.Equal(t, "socks5://user:pass@proxy.example.com:1080", url)
}

func TestResolveAccountProxyURLWithFallback_UsesAccountXrayInstanceBeforeGlobalDefault(t *testing.T) {
	accountXrayID := int64(21)
	defaultXrayID := int64(22)

	account := &Account{
		XrayInstanceID: &accountXrayID,
	}
	settingRepo := &outboundResolverSettingRepoStub{
		values: map[string]string{
			SettingKeyGatewayDefaultXrayInstanceID: "22",
		},
	}
	xrayRepo := &outboundResolverXrayRepoStub{
		instances: map[int64]*XrayInstance{
			accountXrayID: {
				ID:          accountXrayID,
				Enabled:     true,
				ListenHost:  "127.0.0.1",
				ListenPort:  11081,
				InboundType: XrayInboundTypeSocks5,
				Status:      XrayInstanceStatusRunning,
			},
			defaultXrayID: {
				ID:          defaultXrayID,
				Enabled:     true,
				ListenHost:  "127.0.0.1",
				ListenPort:  11082,
				InboundType: XrayInboundTypeSocks5,
				Status:      XrayInstanceStatusRunning,
			},
		},
	}

	url := resolveAccountProxyURLWithFallback(context.Background(), account, settingRepo, xrayRepo)
	require.Equal(t, "socks5://127.0.0.1:11081", url)
}

func TestResolveAccountProxyURLWithFallback_UsesGlobalDefaultXrayInstance(t *testing.T) {
	settingRepo := &outboundResolverSettingRepoStub{
		values: map[string]string{
			SettingKeyGatewayDefaultXrayInstanceID: "22",
		},
	}
	xrayRepo := &outboundResolverXrayRepoStub{
		instances: map[int64]*XrayInstance{
			22: {
				ID:          22,
				Enabled:     true,
				ListenHost:  "127.0.0.1",
				ListenPort:  11082,
				InboundType: XrayInboundTypeSocks5,
				Status:      XrayInstanceStatusRunning,
			},
		},
	}

	url := resolveAccountProxyURLWithFallback(context.Background(), &Account{}, settingRepo, xrayRepo)
	require.Equal(t, "socks5://127.0.0.1:11082", url)
}

func TestResolveAccountProxyURLWithFallback_IgnoresUnavailableXrayInstances(t *testing.T) {
	accountXrayID := int64(21)
	defaultXrayID := int64(22)

	account := &Account{
		XrayInstanceID: &accountXrayID,
	}
	settingRepo := &outboundResolverSettingRepoStub{
		values: map[string]string{
			SettingKeyGatewayDefaultXrayInstanceID: "22",
		},
	}
	xrayRepo := &outboundResolverXrayRepoStub{
		instances: map[int64]*XrayInstance{
			accountXrayID: {
				ID:          accountXrayID,
				Enabled:     true,
				ListenHost:  "127.0.0.1",
				ListenPort:  11081,
				InboundType: XrayInboundTypeSocks5,
				Status:      XrayInstanceStatusStopped,
			},
			defaultXrayID: {
				ID:          defaultXrayID,
				Enabled:     true,
				ListenHost:  "127.0.0.1",
				ListenPort:  11082,
				InboundType: XrayInboundTypeSocks5,
				Status:      XrayInstanceStatusError,
			},
		},
	}

	url := resolveAccountProxyURLWithFallback(context.Background(), account, settingRepo, xrayRepo)
	require.Empty(t, url)
}
