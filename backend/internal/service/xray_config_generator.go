package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type XrayConfigGenerator struct {
	runtimeDir string
}

func NewXrayConfigGenerator(runtimeDir string) *XrayConfigGenerator {
	return &XrayConfigGenerator{runtimeDir: runtimeDir}
}

func (g *XrayConfigGenerator) Generate(instance *XrayInstance, node *XrayNode) ([]byte, string, error) {
	if g == nil {
		return nil, "", fmt.Errorf("nil generator")
	}
	if instance == nil || node == nil {
		return nil, "", fmt.Errorf("instance and node are required")
	}
	if instance.ListenHost == "" || instance.ListenPort <= 0 {
		return nil, "", fmt.Errorf("invalid xray instance listen address")
	}
	if instance.InboundType != "" && instance.InboundType != XrayInboundTypeSocks5 {
		return nil, "", fmt.Errorf("unsupported inbound type: %s", instance.InboundType)
	}

	configDir := filepath.Join(g.runtimeDir, "configs")
	logDir := filepath.Join(g.runtimeDir, "logs")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return nil, "", err
	}
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return nil, "", err
	}

	configPath := filepath.Join(configDir, fmt.Sprintf("instance-%d.json", instance.ID))
	logPath := instance.LogPath
	if strings.TrimSpace(logPath) == "" {
		logPath = filepath.Join(logDir, fmt.Sprintf("instance-%d.log", instance.ID))
	}

	proxyOutbound, err := buildProxyOutbound(node)
	if err != nil {
		return nil, "", err
	}

	cfg := xrayConfig{
		Log: xrayLogConfig{
			Error:    logPath,
			LogLevel: "warning",
		},
		Inbounds: []xrayInbound{
			{
				Tag:      "sub2api-in",
				Listen:   instance.ListenHost,
				Port:     instance.ListenPort,
				Protocol: "socks",
				Settings: xraySocksInboundSettings{
					Auth: "noauth",
					UDP:  true,
				},
			},
		},
		Outbounds: []xrayOutbound{
			proxyOutbound,
			{
				Tag:      "direct",
				Protocol: "freedom",
				Settings: map[string]any{},
			},
		},
		Routing: xrayRouting{
			DomainStrategy: "AsIs",
			Rules: []xrayRoutingRule{
				{
					Type:        "field",
					InboundTag:  []string{"sub2api-in"},
					OutboundTag: "proxy",
				},
			},
		},
	}

	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, "", err
	}

	if err := os.WriteFile(configPath, raw, 0o644); err != nil {
		return nil, "", err
	}
	return raw, configPath, nil
}

type xrayConfig struct {
	Log       xrayLogConfig  `json:"log"`
	Inbounds  []xrayInbound  `json:"inbounds"`
	Outbounds []xrayOutbound `json:"outbounds"`
	Routing   xrayRouting    `json:"routing"`
}

type xrayLogConfig struct {
	Access   string `json:"access,omitempty"`
	Error    string `json:"error,omitempty"`
	LogLevel string `json:"loglevel"`
}

type xrayInbound struct {
	Tag      string      `json:"tag"`
	Listen   string      `json:"listen"`
	Port     int         `json:"port"`
	Protocol string      `json:"protocol"`
	Settings interface{} `json:"settings"`
}

type xraySocksInboundSettings struct {
	Auth string `json:"auth"`
	UDP  bool   `json:"udp"`
}

type xrayOutbound struct {
	Tag            string              `json:"tag"`
	Protocol       string              `json:"protocol"`
	Settings       interface{}         `json:"settings"`
	StreamSettings *xrayStreamSettings `json:"streamSettings,omitempty"`
}

type xrayStreamSettings struct {
	Network         string               `json:"network,omitempty"`
	Security        string               `json:"security,omitempty"`
	TCPSettings     *xrayTCPSettings     `json:"tcpSettings,omitempty"`
	WSSettings      *xrayWSSettings      `json:"wsSettings,omitempty"`
	GRPCSettings    *xrayGRPCSettings    `json:"grpcSettings,omitempty"`
	TLSSettings     *xrayTLSSettings     `json:"tlsSettings,omitempty"`
	RealitySettings *xrayRealitySettings `json:"realitySettings,omitempty"`
}

type xrayTCPSettings struct {
	Header xrayTCPHeader `json:"header"`
}

type xrayTCPHeader struct {
	Type    string                `json:"type"`
	Request *xrayTCPHeaderRequest `json:"request,omitempty"`
}

type xrayTCPHeaderRequest struct {
	Path    []string            `json:"path,omitempty"`
	Headers map[string][]string `json:"headers,omitempty"`
}

type xrayWSSettings struct {
	Path    string            `json:"path,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type xrayGRPCSettings struct {
	ServiceName string `json:"serviceName,omitempty"`
}

type xrayTLSSettings struct {
	ServerName    string   `json:"serverName,omitempty"`
	ALPN          []string `json:"alpn,omitempty"`
	Fingerprint   string   `json:"fingerprint,omitempty"`
	AllowInsecure bool     `json:"allowInsecure,omitempty"`
}

type xrayRealitySettings struct {
	ServerName  string `json:"serverName,omitempty"`
	PublicKey   string `json:"publicKey,omitempty"`
	ShortID     string `json:"shortId,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	SpiderX     string `json:"spiderX,omitempty"`
}

type xrayRouting struct {
	DomainStrategy string            `json:"domainStrategy"`
	Rules          []xrayRoutingRule `json:"rules"`
}

type xrayRoutingRule struct {
	Type        string   `json:"type"`
	InboundTag  []string `json:"inboundTag,omitempty"`
	OutboundTag string   `json:"outboundTag"`
}

func buildProxyOutbound(node *XrayNode) (xrayOutbound, error) {
	if node == nil {
		return xrayOutbound{}, fmt.Errorf("nil xray node")
	}

	stream := buildStreamSettings(node)

	switch node.Protocol {
	case XrayProtocolVMess:
		return xrayOutbound{
			Tag:      "proxy",
			Protocol: "vmess",
			Settings: map[string]any{
				"vnext": []map[string]any{
					{
						"address": node.Server,
						"port":    node.ServerPort,
						"users": []map[string]any{
							{
								"id":       metadataString(node.Metadata, "id"),
								"security": firstNonEmpty(metadataString(node.Metadata, "scy"), "auto"),
							},
						},
					},
				},
			},
			StreamSettings: stream,
		}, nil
	case XrayProtocolVLESS:
		user := map[string]any{
			"id":         metadataString(node.Metadata, "id"),
			"encryption": firstNonEmpty(metadataString(node.Metadata, "encryption"), "none"),
		}
		if flow := metadataString(node.Metadata, "flow"); flow != "" {
			user["flow"] = flow
		}
		return xrayOutbound{
			Tag:      "proxy",
			Protocol: "vless",
			Settings: map[string]any{
				"vnext": []map[string]any{
					{
						"address": node.Server,
						"port":    node.ServerPort,
						"users":   []map[string]any{user},
					},
				},
			},
			StreamSettings: stream,
		}, nil
	case XrayProtocolTrojan:
		return xrayOutbound{
			Tag:      "proxy",
			Protocol: "trojan",
			Settings: map[string]any{
				"servers": []map[string]any{
					{
						"address":  node.Server,
						"port":     node.ServerPort,
						"password": metadataString(node.Metadata, "password"),
					},
				},
			},
			StreamSettings: stream,
		}, nil
	case XrayProtocolShadowsocks:
		return xrayOutbound{
			Tag:      "proxy",
			Protocol: "shadowsocks",
			Settings: map[string]any{
				"servers": []map[string]any{
					{
						"address":  node.Server,
						"port":     node.ServerPort,
						"method":   metadataString(node.Metadata, "method"),
						"password": metadataString(node.Metadata, "password"),
					},
				},
			},
			StreamSettings: stream,
		}, nil
	default:
		return xrayOutbound{}, fmt.Errorf("unsupported xray protocol: %s", node.Protocol)
	}
}

func buildStreamSettings(node *XrayNode) *xrayStreamSettings {
	stream := &xrayStreamSettings{}
	if tcpSettings := buildTCPSettings(node); tcpSettings != nil {
		stream.Network = "tcp"
		stream.TCPSettings = tcpSettings
	} else if network := strings.TrimSpace(node.Network); network != "" && network != "tcp" {
		stream.Network = network
	}

	switch strings.TrimSpace(node.Network) {
	case "ws":
		stream.WSSettings = &xrayWSSettings{
			Path: metadataString(node.Metadata, "path"),
		}
		if host := metadataString(node.Metadata, "host"); host != "" {
			stream.WSSettings.Headers = map[string]string{"Host": host}
		}
	case "grpc":
		stream.GRPCSettings = &xrayGRPCSettings{
			ServiceName: metadataString(node.Metadata, "serviceName"),
		}
	}

	switch strings.TrimSpace(node.SecurityMode) {
	case "tls":
		stream.Security = "tls"
		stream.TLSSettings = &xrayTLSSettings{
			ServerName:  firstNonEmpty(metadataString(node.Metadata, "serverName"), metadataString(node.Metadata, "sni")),
			ALPN:        metadataStrings(node.Metadata, "alpn"),
			Fingerprint: metadataString(node.Metadata, "fingerprint"),
		}
	case "reality":
		stream.Security = "reality"
		stream.RealitySettings = &xrayRealitySettings{
			ServerName:  firstNonEmpty(metadataString(node.Metadata, "serverName"), metadataString(node.Metadata, "sni")),
			PublicKey:   metadataString(node.Metadata, "publicKey"),
			ShortID:     metadataString(node.Metadata, "shortId"),
			Fingerprint: metadataString(node.Metadata, "fingerprint"),
			SpiderX:     metadataString(node.Metadata, "spiderX"),
		}
	default:
		if node.TLSEnabled {
			stream.Security = "tls"
			stream.TLSSettings = &xrayTLSSettings{
				ServerName:  firstNonEmpty(metadataString(node.Metadata, "serverName"), metadataString(node.Metadata, "sni")),
				ALPN:        metadataStrings(node.Metadata, "alpn"),
				Fingerprint: metadataString(node.Metadata, "fingerprint"),
			}
		}
	}

	if stream.Network == "" && stream.Security == "" && stream.TCPSettings == nil && stream.WSSettings == nil && stream.GRPCSettings == nil {
		return nil
	}
	return stream
}

func buildTCPSettings(node *XrayNode) *xrayTCPSettings {
	if node == nil {
		return nil
	}
	if metadataString(node.Metadata, "plugin") != "obfs-local" || metadataString(node.Metadata, "obfs") != "http" {
		return nil
	}

	host := metadataString(node.Metadata, "obfsHost")
	if host == "" {
		return nil
	}

	return &xrayTCPSettings{
		Header: xrayTCPHeader{
			Type: "http",
			Request: &xrayTCPHeaderRequest{
				Path: []string{"/"},
				Headers: map[string][]string{
					"Host": {host},
				},
			},
		},
	}
}

func metadataString(metadata map[string]any, key string) string {
	if metadata == nil {
		return ""
	}
	raw, ok := metadata[key]
	if !ok || raw == nil {
		return ""
	}
	switch value := raw.(type) {
	case string:
		return strings.TrimSpace(value)
	case []string:
		if len(value) == 0 {
			return ""
		}
		return strings.TrimSpace(value[0])
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", value))
	}
}

func metadataStrings(metadata map[string]any, key string) []string {
	if metadata == nil {
		return nil
	}
	raw, ok := metadata[key]
	if !ok || raw == nil {
		return nil
	}
	switch value := raw.(type) {
	case []string:
		out := make([]string, 0, len(value))
		for _, item := range value {
			if strings.TrimSpace(item) != "" {
				out = append(out, strings.TrimSpace(item))
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(value))
		for _, item := range value {
			if text := strings.TrimSpace(fmt.Sprintf("%v", item)); text != "" {
				out = append(out, text)
			}
		}
		return out
	case string:
		if strings.TrimSpace(value) == "" {
			return nil
		}
		if strings.Contains(value, ",") {
			parts := strings.Split(value, ",")
			out := make([]string, 0, len(parts))
			for _, part := range parts {
				if text := strings.TrimSpace(part); text != "" {
					out = append(out, text)
				}
			}
			return out
		}
		return []string{strings.TrimSpace(value)}
	default:
		text := strings.TrimSpace(fmt.Sprintf("%v", value))
		if text == "" {
			return nil
		}
		return []string{text}
	}
}
