package service

import (
	"context"
	"net"
	"net/url"
	"strconv"
	"strings"
)

func resolveAccountProxyURL(account *Account) string {
	if account == nil || account.ProxyID == nil || account.Proxy == nil {
		return ""
	}
	return account.Proxy.URL()
}

func resolveAccountProxyURLWithFallback(
	ctx context.Context,
	account *Account,
	settingRepo SettingRepository,
	xrayRepo XrayInstanceRepository,
) string {
	if proxyURL := resolveAccountProxyURL(account); proxyURL != "" {
		return proxyURL
	}
	if proxyURL := resolveAccountXrayProxyURL(ctx, account, xrayRepo); proxyURL != "" {
		return proxyURL
	}
	return resolveDefaultXrayProxyURL(ctx, settingRepo, xrayRepo)
}

func resolveAccountXrayProxyURL(ctx context.Context, account *Account, xrayRepo XrayInstanceRepository) string {
	if account == nil {
		return ""
	}
	if account.XrayInstance != nil {
		if proxyURL := xrayInstanceProxyURL(account.XrayInstance); proxyURL != "" {
			return proxyURL
		}
	}
	if account.XrayInstanceID == nil || xrayRepo == nil {
		return ""
	}
	instance, err := xrayRepo.GetByID(ctx, *account.XrayInstanceID)
	if err != nil {
		return ""
	}
	return xrayInstanceProxyURL(instance)
}

func resolveDefaultXrayProxyURL(ctx context.Context, settingRepo SettingRepository, xrayRepo XrayInstanceRepository) string {
	if settingRepo == nil || xrayRepo == nil {
		return ""
	}
	rawID, err := settingRepo.GetValue(ctx, SettingKeyGatewayDefaultXrayInstanceID)
	if err != nil {
		return ""
	}
	instanceID, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
	if err != nil || instanceID <= 0 {
		return ""
	}
	instance, err := xrayRepo.GetByID(ctx, instanceID)
	if err != nil {
		return ""
	}
	return xrayInstanceProxyURL(instance)
}

func xrayInstanceProxyURL(instance *XrayInstance) string {
	if instance == nil || !instance.Enabled || instance.ListenPort <= 0 {
		return ""
	}
	if strings.TrimSpace(instance.ListenHost) == "" {
		return ""
	}
	if instance.Status != XrayInstanceStatusRunning {
		return ""
	}

	inboundType := strings.TrimSpace(instance.InboundType)
	if inboundType == "" {
		inboundType = XrayInboundTypeSocks5
	}
	if inboundType != XrayInboundTypeSocks5 {
		return ""
	}

	return (&url.URL{
		Scheme: "socks5",
		Host:   net.JoinHostPort(instance.ListenHost, strconv.Itoa(instance.ListenPort)),
	}).String()
}
