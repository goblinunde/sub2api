package service

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseXraySubscription_Base64MixedProtocols(t *testing.T) {
	vmessPayload := `{"v":"2","ps":"vmess-ws","add":"vmess.example.com","port":"443","id":"4784f9b8-a879-4fec-9718-ebddefa47750","aid":"0","net":"ws","type":"none","host":"cdn.example.com","path":"/ws","tls":"tls","sni":"vmess-sni.example.com","alpn":"h2"}`
	vmessLink := "vmess://" + base64.StdEncoding.EncodeToString([]byte(vmessPayload))
	vlessLink := "vless://d8f9885f-0d6a-4cf1-97b6-3c9e33f3c111@vless.example.com:8443?encryption=none&security=tls&type=grpc&serviceName=sub2api&sni=vless-sni.example.com#vless-grpc"
	trojanLink := "trojan://super-secret@trojan.example.com:443?security=tls&type=ws&host=trojan-cdn.example.com&path=%2Fsocket&sni=trojan-sni.example.com#trojan-ws"
	ssCreds := base64.StdEncoding.EncodeToString([]byte("aes-256-gcm:ss-password"))
	ssLink := "ss://" + ssCreds + "@ss.example.com:8388#ss-node"

	raw := base64.StdEncoding.EncodeToString([]byte(strings.Join([]string{
		vmessLink,
		vlessLink,
		trojanLink,
		ssLink,
	}, "\n")))

	nodes, err := ParseXraySubscription(raw)
	require.NoError(t, err)
	require.Len(t, nodes, 4)

	require.Equal(t, XrayProtocolVMess, nodes[0].Protocol)
	require.Equal(t, "vmess-ws", nodes[0].Name)
	require.Equal(t, "vmess.example.com", nodes[0].Server)
	require.Equal(t, 443, nodes[0].ServerPort)
	require.True(t, nodes[0].TLSEnabled)
	require.Equal(t, "ws", nodes[0].Network)
	require.Equal(t, "tls", nodes[0].SecurityMode)
	require.Equal(t, "4784f9b8-a879-4fec-9718-ebddefa47750", nodes[0].Metadata["id"])
	require.Equal(t, "cdn.example.com", nodes[0].Metadata["host"])
	require.Equal(t, "/ws", nodes[0].Metadata["path"])

	require.Equal(t, XrayProtocolVLESS, nodes[1].Protocol)
	require.Equal(t, "vless-grpc", nodes[1].Name)
	require.Equal(t, "vless.example.com", nodes[1].Server)
	require.Equal(t, 8443, nodes[1].ServerPort)
	require.True(t, nodes[1].TLSEnabled)
	require.Equal(t, "grpc", nodes[1].Network)
	require.Equal(t, "tls", nodes[1].SecurityMode)
	require.Equal(t, "sub2api", nodes[1].Metadata["serviceName"])

	require.Equal(t, XrayProtocolTrojan, nodes[2].Protocol)
	require.Equal(t, "trojan-ws", nodes[2].Name)
	require.True(t, nodes[2].TLSEnabled)
	require.Equal(t, "ws", nodes[2].Network)
	require.Equal(t, "tls", nodes[2].SecurityMode)
	require.Equal(t, "super-secret", nodes[2].Metadata["password"])

	require.Equal(t, XrayProtocolShadowsocks, nodes[3].Protocol)
	require.Equal(t, "ss-node", nodes[3].Name)
	require.Equal(t, "ss.example.com", nodes[3].Server)
	require.Equal(t, 8388, nodes[3].ServerPort)
	require.False(t, nodes[3].TLSEnabled)
	require.Equal(t, "aes-256-gcm", nodes[3].Metadata["method"])
	require.Equal(t, "ss-password", nodes[3].Metadata["password"])

	parsedAgain, err := ParseXraySubscription(raw)
	require.NoError(t, err)
	require.Len(t, parsedAgain, len(nodes))
	for i := range nodes {
		require.Equal(t, nodes[i].NodeHash, parsedAgain[i].NodeHash)
		require.NotEmpty(t, nodes[i].NodeHash)
	}
}

func TestParseXraySubscription_InvalidLine(t *testing.T) {
	_, err := ParseXraySubscription("vless://missing-host")
	require.Error(t, err)
}

func TestParseXraySubscription_ShadowsocksV2RayPlugin(t *testing.T) {
	link := "ss://YWVzLTI1Ni1nY206c3MtcGFzc3dvcmQ=@ss.example.com:8388?plugin=v2ray-plugin%3Bmode%3Dwebsocket%3Bhost%3Dcdn.example.com%3Bpath%3D%252Fws%3Btls#ss-plugin"

	nodes, err := ParseXraySubscription(link)
	require.NoError(t, err)
	require.Len(t, nodes, 1)

	node := nodes[0]
	require.Equal(t, XrayProtocolShadowsocks, node.Protocol)
	require.Equal(t, "ss-plugin", node.Name)
	require.Equal(t, "ss.example.com", node.Server)
	require.Equal(t, 8388, node.ServerPort)
	require.True(t, node.TLSEnabled)
	require.Equal(t, "ws", node.Network)
	require.Equal(t, "tls", node.SecurityMode)
	require.Equal(t, "aes-256-gcm", node.Metadata["method"])
	require.Equal(t, "ss-password", node.Metadata["password"])
	require.Equal(t, "v2ray-plugin", node.Metadata["plugin"])
	require.Equal(t, "cdn.example.com", node.Metadata["host"])
	require.Equal(t, "/ws", node.Metadata["path"])
	require.Equal(t, "cdn.example.com", node.Metadata["sni"])
}

func TestParseXraySubscription_ShadowsocksObfsPlugin(t *testing.T) {
	link := "ss://YWVzLTI1Ni1nY206c3MtcGFzc3dvcmQ=@ss.example.com:8388?plugin=simple-obfs%3Bobfs%3Dhttp%3Bobfs-host%3Dcdn.example.com#ss-obfs"

	nodes, err := ParseXraySubscription(link)
	require.NoError(t, err)
	require.Len(t, nodes, 1)

	node := nodes[0]
	require.Equal(t, XrayProtocolShadowsocks, node.Protocol)
	require.Equal(t, "ss-obfs", node.Name)
	require.Equal(t, "tcp", node.Network)
	require.Equal(t, "none", node.SecurityMode)
	require.False(t, node.TLSEnabled)
	require.Equal(t, "obfs-local", node.Metadata["plugin"])
	require.Equal(t, "http", node.Metadata["obfs"])
	require.Equal(t, "cdn.example.com", node.Metadata["obfsHost"])
}
