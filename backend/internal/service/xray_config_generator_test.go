package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXrayConfigGenerator_GeneratesProtocolSpecificOutbounds(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		node           *XrayNode
		expectedProto  string
		expectedAssert func(t *testing.T, outbound map[string]any)
	}{
		{
			name: "vmess-ws-tls",
			node: &XrayNode{
				Name:         "vmess-ws",
				Protocol:     XrayProtocolVMess,
				Server:       "vmess.example.com",
				ServerPort:   443,
				TLSEnabled:   true,
				Network:      "ws",
				SecurityMode: "tls",
				Metadata: map[string]any{
					"id":   "4784f9b8-a879-4fec-9718-ebddefa47750",
					"host": "cdn.example.com",
					"path": "/ws",
					"sni":  "vmess-sni.example.com",
					"scy":  "auto",
				},
			},
			expectedProto: "vmess",
			expectedAssert: func(t *testing.T, outbound map[string]any) {
				stream := outbound["streamSettings"].(map[string]any)
				require.Equal(t, "ws", stream["network"])
				require.Equal(t, "tls", stream["security"])
				wsSettings := stream["wsSettings"].(map[string]any)
				require.Equal(t, "/ws", wsSettings["path"])
				headers := wsSettings["headers"].(map[string]any)
				require.Equal(t, "cdn.example.com", headers["Host"])
			},
		},
		{
			name: "vless-reality",
			node: &XrayNode{
				Name:         "vless-reality",
				Protocol:     XrayProtocolVLESS,
				Server:       "vless.example.com",
				ServerPort:   443,
				TLSEnabled:   true,
				Network:      "tcp",
				SecurityMode: "reality",
				Metadata: map[string]any{
					"id":          "d8f9885f-0d6a-4cf1-97b6-3c9e33f3c111",
					"serverName":  "reality.example.com",
					"publicKey":   "uGJjV2Q2M0Q0bHFtdnN6a0J5dWRGdUJhQlBfUzV6WFNtQ0E",
					"shortId":     "a1b2c3d4",
					"fingerprint": "chrome",
				},
			},
			expectedProto: "vless",
			expectedAssert: func(t *testing.T, outbound map[string]any) {
				stream := outbound["streamSettings"].(map[string]any)
				require.Equal(t, "reality", stream["security"])
				reality := stream["realitySettings"].(map[string]any)
				require.Equal(t, "reality.example.com", reality["serverName"])
				require.Equal(t, "a1b2c3d4", reality["shortId"])
			},
		},
		{
			name: "trojan-ws-tls",
			node: &XrayNode{
				Name:         "trojan-ws",
				Protocol:     XrayProtocolTrojan,
				Server:       "trojan.example.com",
				ServerPort:   443,
				TLSEnabled:   true,
				Network:      "ws",
				SecurityMode: "tls",
				Metadata: map[string]any{
					"password": "super-secret",
					"host":     "trojan-cdn.example.com",
					"path":     "/socket",
					"sni":      "trojan-sni.example.com",
				},
			},
			expectedProto: "trojan",
			expectedAssert: func(t *testing.T, outbound map[string]any) {
				settings := outbound["settings"].(map[string]any)
				servers := settings["servers"].([]any)
				server := servers[0].(map[string]any)
				require.Equal(t, "super-secret", server["password"])
				stream := outbound["streamSettings"].(map[string]any)
				require.Equal(t, "tls", stream["security"])
			},
		},
		{
			name: "shadowsocks",
			node: &XrayNode{
				Name:       "ss-node",
				Protocol:   XrayProtocolShadowsocks,
				Server:     "ss.example.com",
				ServerPort: 8388,
				Metadata: map[string]any{
					"method":   "aes-256-gcm",
					"password": "ss-password",
				},
			},
			expectedProto: "shadowsocks",
			expectedAssert: func(t *testing.T, outbound map[string]any) {
				settings := outbound["settings"].(map[string]any)
				servers := settings["servers"].([]any)
				server := servers[0].(map[string]any)
				require.Equal(t, "aes-256-gcm", server["method"])
				require.Equal(t, "ss-password", server["password"])
			},
		},
		{
			name: "shadowsocks-v2ray-plugin-ws-tls",
			node: &XrayNode{
				Name:         "ss-plugin",
				Protocol:     XrayProtocolShadowsocks,
				Server:       "ss.example.com",
				ServerPort:   8388,
				TLSEnabled:   true,
				Network:      "ws",
				SecurityMode: "tls",
				Metadata: map[string]any{
					"method":   "aes-256-gcm",
					"password": "ss-password",
					"plugin":   "v2ray-plugin",
					"host":     "cdn.example.com",
					"path":     "/ws",
					"sni":      "cdn.example.com",
				},
			},
			expectedProto: "shadowsocks",
			expectedAssert: func(t *testing.T, outbound map[string]any) {
				stream := outbound["streamSettings"].(map[string]any)
				require.Equal(t, "ws", stream["network"])
				require.Equal(t, "tls", stream["security"])
				wsSettings := stream["wsSettings"].(map[string]any)
				require.Equal(t, "/ws", wsSettings["path"])
				require.Equal(t, "cdn.example.com", wsSettings["headers"].(map[string]any)["Host"])
			},
		},
		{
			name: "shadowsocks-obfs-http",
			node: &XrayNode{
				Name:       "ss-obfs",
				Protocol:   XrayProtocolShadowsocks,
				Server:     "ss.example.com",
				ServerPort: 8388,
				Network:    "tcp",
				Metadata: map[string]any{
					"method":   "aes-256-gcm",
					"password": "ss-password",
					"plugin":   "obfs-local",
					"obfs":     "http",
					"obfsHost": "cdn.example.com",
				},
			},
			expectedProto: "shadowsocks",
			expectedAssert: func(t *testing.T, outbound map[string]any) {
				stream := outbound["streamSettings"].(map[string]any)
				require.Equal(t, "tcp", stream["network"])
				tcpSettings := stream["tcpSettings"].(map[string]any)
				header := tcpSettings["header"].(map[string]any)
				require.Equal(t, "http", header["type"])
				request := header["request"].(map[string]any)
				headers := request["headers"].(map[string]any)
				require.Equal(t, []any{"cdn.example.com"}, headers["Host"])
			},
		},
	}

	for _, tc := range testCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			runtimeDir := t.TempDir()
			generator := NewXrayConfigGenerator(runtimeDir)
			instance := &XrayInstance{
				ID:          11,
				Name:        tc.name,
				ListenHost:  "127.0.0.1",
				ListenPort:  11080,
				InboundType: XrayInboundTypeSocks5,
			}

			raw, configPath, err := generator.Generate(instance, tc.node)
			require.NoError(t, err)

			expectedPath := filepath.Join(runtimeDir, "configs", "instance-11.json")
			require.Equal(t, expectedPath, configPath)

			stored, err := os.ReadFile(configPath)
			require.NoError(t, err)
			require.Equal(t, string(raw), string(stored))

			var cfg map[string]any
			require.NoError(t, json.Unmarshal(raw, &cfg))

			inbounds := cfg["inbounds"].([]any)
			require.Len(t, inbounds, 1)
			inbound := inbounds[0].(map[string]any)
			require.Equal(t, "socks", inbound["protocol"])
			require.Equal(t, "127.0.0.1", inbound["listen"])
			require.Equal(t, float64(11080), inbound["port"])

			outbounds := cfg["outbounds"].([]any)
			require.Len(t, outbounds, 2)
			outbound := outbounds[0].(map[string]any)
			require.Equal(t, tc.expectedProto, outbound["protocol"])

			tc.expectedAssert(t, outbound)
		})
	}
}
