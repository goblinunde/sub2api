package service

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

func ParseXraySubscription(raw string) ([]XrayNode, error) {
	normalized := normalizeSubscriptionText(raw)
	if normalized == "" {
		return nil, fmt.Errorf("empty subscription content")
	}

	lines := strings.Split(normalized, "\n")
	nodes := make([]XrayNode, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		node, err := parseXrayNodeLine(line)
		if err != nil {
			return nil, err
		}
		node.RawLink = line
		node.NodeHash = computeXrayNodeHash(node)
		nodes = append(nodes, node)
	}

	if len(nodes) == 0 {
		return nil, fmt.Errorf("no supported nodes found")
	}
	return nodes, nil
}

func normalizeSubscriptionText(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		return raw
	}

	if decoded, err := decodeBase64Loose(raw); err == nil {
		text := strings.TrimSpace(string(decoded))
		if strings.Contains(text, "://") {
			return text
		}
	}
	return raw
}

func parseXrayNodeLine(line string) (XrayNode, error) {
	switch {
	case strings.HasPrefix(line, XrayProtocolVMess+"://"):
		return parseVMessNode(line)
	case strings.HasPrefix(line, XrayProtocolVLESS+"://"):
		return parseVLESSNode(line)
	case strings.HasPrefix(line, XrayProtocolTrojan+"://"):
		return parseTrojanNode(line)
	case strings.HasPrefix(line, XrayProtocolShadowsocks+"://"):
		return parseShadowsocksNode(line)
	default:
		return XrayNode{}, fmt.Errorf("unsupported node scheme: %s", line)
	}
}

type vmessSubscriptionPayload struct {
	Name     string `json:"ps"`
	Server   string `json:"add"`
	Port     string `json:"port"`
	ID       string `json:"id"`
	AlterID  string `json:"aid"`
	Network  string `json:"net"`
	Type     string `json:"type"`
	Host     string `json:"host"`
	Path     string `json:"path"`
	TLS      string `json:"tls"`
	SNI      string `json:"sni"`
	ALPN     string `json:"alpn"`
	Security string `json:"scy"`
}

func parseVMessNode(line string) (XrayNode, error) {
	rawPayload := strings.TrimPrefix(line, XrayProtocolVMess+"://")
	decoded, err := decodeBase64Loose(rawPayload)
	if err != nil {
		return XrayNode{}, fmt.Errorf("decode vmess payload: %w", err)
	}

	var payload vmessSubscriptionPayload
	if err := json.Unmarshal(decoded, &payload); err != nil {
		return XrayNode{}, fmt.Errorf("unmarshal vmess payload: %w", err)
	}

	port, err := strconv.Atoi(strings.TrimSpace(payload.Port))
	if err != nil || port <= 0 {
		return XrayNode{}, fmt.Errorf("invalid vmess port")
	}
	if strings.TrimSpace(payload.Server) == "" || strings.TrimSpace(payload.ID) == "" {
		return XrayNode{}, fmt.Errorf("invalid vmess payload")
	}

	securityMode := strings.TrimSpace(payload.TLS)
	if securityMode == "" {
		securityMode = "none"
	}
	network := strings.TrimSpace(payload.Network)
	if network == "" {
		network = "tcp"
	}

	metadata := map[string]any{
		"id":   strings.TrimSpace(payload.ID),
		"aid":  strings.TrimSpace(payload.AlterID),
		"type": strings.TrimSpace(payload.Type),
		"scy":  strings.TrimSpace(payload.Security),
	}
	addIfNotEmpty(metadata, "host", payload.Host)
	addIfNotEmpty(metadata, "path", payload.Path)
	addIfNotEmpty(metadata, "sni", payload.SNI)
	addIfNotEmpty(metadata, "alpn", payload.ALPN)

	return XrayNode{
		Name:         firstNonEmpty(payload.Name, payload.Server),
		Protocol:     XrayProtocolVMess,
		Server:       strings.TrimSpace(payload.Server),
		ServerPort:   port,
		Enabled:      true,
		TLSEnabled:   securityMode != "none",
		Network:      network,
		SecurityMode: securityMode,
		Metadata:     metadata,
	}, nil
}

func parseVLESSNode(line string) (XrayNode, error) {
	u, err := url.Parse(line)
	if err != nil {
		return XrayNode{}, fmt.Errorf("parse vless url: %w", err)
	}

	host := strings.TrimSpace(u.Hostname())
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return XrayNode{}, fmt.Errorf("invalid vless port")
	}
	id := ""
	if u.User != nil {
		id = strings.TrimSpace(u.User.Username())
	}
	if host == "" || id == "" {
		return XrayNode{}, fmt.Errorf("invalid vless url")
	}

	query := u.Query()
	securityMode := strings.TrimSpace(query.Get("security"))
	if securityMode == "" {
		securityMode = "none"
	}
	network := strings.TrimSpace(query.Get("type"))
	if network == "" {
		network = "tcp"
	}

	metadata := map[string]any{
		"id":         id,
		"encryption": firstNonEmpty(query.Get("encryption"), "none"),
	}
	addIfNotEmpty(metadata, "flow", query.Get("flow"))
	addIfNotEmpty(metadata, "serviceName", query.Get("serviceName"))
	addIfNotEmpty(metadata, "host", query.Get("host"))
	addIfNotEmpty(metadata, "path", query.Get("path"))
	addIfNotEmpty(metadata, "sni", query.Get("sni"))
	addIfNotEmpty(metadata, "serverName", query.Get("sni"))
	addIfNotEmpty(metadata, "alpn", query.Get("alpn"))
	addIfNotEmpty(metadata, "fingerprint", query.Get("fp"))
	addIfNotEmpty(metadata, "publicKey", query.Get("pbk"))
	addIfNotEmpty(metadata, "shortId", query.Get("sid"))
	addIfNotEmpty(metadata, "spiderX", query.Get("spx"))

	name, _ := url.PathUnescape(u.Fragment)
	return XrayNode{
		Name:         firstNonEmpty(name, host),
		Protocol:     XrayProtocolVLESS,
		Server:       host,
		ServerPort:   port,
		Enabled:      true,
		TLSEnabled:   securityMode != "none",
		Network:      network,
		SecurityMode: securityMode,
		Metadata:     metadata,
	}, nil
}

func parseTrojanNode(line string) (XrayNode, error) {
	u, err := url.Parse(line)
	if err != nil {
		return XrayNode{}, fmt.Errorf("parse trojan url: %w", err)
	}

	host := strings.TrimSpace(u.Hostname())
	port, err := strconv.Atoi(u.Port())
	if err != nil || port <= 0 {
		return XrayNode{}, fmt.Errorf("invalid trojan port")
	}
	password := ""
	if u.User != nil {
		password = strings.TrimSpace(u.User.Username())
	}
	if host == "" || password == "" {
		return XrayNode{}, fmt.Errorf("invalid trojan url")
	}

	query := u.Query()
	securityMode := strings.TrimSpace(query.Get("security"))
	if securityMode == "" {
		securityMode = "tls"
	}
	network := strings.TrimSpace(query.Get("type"))
	if network == "" {
		network = "tcp"
	}

	metadata := map[string]any{
		"password": password,
	}
	addIfNotEmpty(metadata, "host", query.Get("host"))
	addIfNotEmpty(metadata, "path", query.Get("path"))
	addIfNotEmpty(metadata, "sni", query.Get("sni"))
	addIfNotEmpty(metadata, "serverName", query.Get("sni"))
	addIfNotEmpty(metadata, "alpn", query.Get("alpn"))
	addIfNotEmpty(metadata, "fingerprint", query.Get("fp"))
	addIfNotEmpty(metadata, "serviceName", query.Get("serviceName"))

	name, _ := url.PathUnescape(u.Fragment)
	return XrayNode{
		Name:         firstNonEmpty(name, host),
		Protocol:     XrayProtocolTrojan,
		Server:       host,
		ServerPort:   port,
		Enabled:      true,
		TLSEnabled:   securityMode != "none",
		Network:      network,
		SecurityMode: securityMode,
		Metadata:     metadata,
	}, nil
}

func parseShadowsocksNode(line string) (XrayNode, error) {
	raw := strings.TrimPrefix(line, XrayProtocolShadowsocks+"://")

	fragment := ""
	if idx := strings.IndexByte(raw, '#'); idx >= 0 {
		fragment, _ = url.PathUnescape(raw[idx+1:])
		raw = raw[:idx]
	}

	queryPart := ""
	if idx := strings.IndexByte(raw, '?'); idx >= 0 {
		queryPart = raw[idx+1:]
		raw = raw[:idx]
	}

	credPart := raw
	serverPart := ""
	if strings.Contains(raw, "@") {
		parts := strings.SplitN(raw, "@", 2)
		credPart = parts[0]
		serverPart = parts[1]
	} else {
		decoded, err := decodeBase64Loose(raw)
		if err != nil {
			return XrayNode{}, fmt.Errorf("decode shadowsocks url: %w", err)
		}
		decodedText := string(decoded)
		parts := strings.SplitN(decodedText, "@", 2)
		if len(parts) != 2 {
			return XrayNode{}, fmt.Errorf("invalid shadowsocks url")
		}
		credPart = parts[0]
		serverPart = parts[1]
	}

	if !strings.Contains(credPart, ":") {
		decoded, err := decodeBase64Loose(credPart)
		if err != nil {
			return XrayNode{}, fmt.Errorf("decode shadowsocks credentials: %w", err)
		}
		credPart = string(decoded)
	}

	creds := strings.SplitN(credPart, ":", 2)
	if len(creds) != 2 {
		return XrayNode{}, fmt.Errorf("invalid shadowsocks credentials")
	}

	serverURL, err := url.Parse("//" + serverPart)
	if err != nil {
		return XrayNode{}, fmt.Errorf("parse shadowsocks host: %w", err)
	}

	host := strings.TrimSpace(serverURL.Hostname())
	port, err := strconv.Atoi(serverURL.Port())
	if err != nil || port <= 0 {
		return XrayNode{}, fmt.Errorf("invalid shadowsocks port")
	}

	metadata := map[string]any{
		"method":   strings.TrimSpace(creds[0]),
		"password": strings.TrimSpace(creds[1]),
	}
	network := "tcp"
	securityMode := "none"
	tlsEnabled := false
	if queryPart != "" {
		queryValues, err := url.ParseQuery(queryPart)
		if err == nil {
			network, securityMode, tlsEnabled, err = applyShadowsocksPluginOptions(queryValues.Get("plugin"), metadata)
			if err != nil {
				return XrayNode{}, err
			}
		}
	}

	return XrayNode{
		Name:         firstNonEmpty(fragment, host),
		Protocol:     XrayProtocolShadowsocks,
		Server:       host,
		ServerPort:   port,
		Enabled:      true,
		TLSEnabled:   tlsEnabled,
		Network:      network,
		SecurityMode: securityMode,
		Metadata:     metadata,
	}, nil
}

func applyShadowsocksPluginOptions(rawPlugin string, metadata map[string]any) (string, string, bool, error) {
	network := "tcp"
	securityMode := "none"
	tlsEnabled := false

	rawPlugin = strings.TrimSpace(rawPlugin)
	if rawPlugin == "" {
		return network, securityMode, tlsEnabled, nil
	}

	parts := strings.Split(rawPlugin, ";")
	if len(parts) == 0 {
		return "", "", false, fmt.Errorf("invalid shadowsocks plugin")
	}

	pluginName := strings.TrimSpace(parts[0])
	if pluginName == "simple-obfs" {
		pluginName = "obfs-local"
	}
	if pluginName == "" {
		return "", "", false, fmt.Errorf("invalid shadowsocks plugin")
	}
	metadata["plugin"] = pluginName

	options := parseShadowsocksPluginOptionMap(parts[1:])

	switch pluginName {
	case "obfs-local":
		addIfNotEmpty(metadata, "obfs", options["obfs"])
		addIfNotEmpty(metadata, "obfsHost", options["obfs-host"])
	case "v2ray-plugin":
		mode := firstNonEmpty(options["mode"], "websocket")
		switch mode {
		case "websocket":
			network = "ws"
		case "quic":
			network = "quic"
		default:
			return "", "", false, fmt.Errorf("unsupported shadowsocks plugin mode: %s", mode)
		}

		addIfNotEmpty(metadata, "pluginMode", mode)
		addIfNotEmpty(metadata, "host", options["host"])
		if path := normalizePluginPath(options["path"]); path != "" {
			metadata["path"] = path
		}
		if options["tls"] != "" {
			securityMode = "tls"
			tlsEnabled = true
			if host := strings.TrimSpace(options["host"]); host != "" {
				metadata["sni"] = host
				metadata["serverName"] = host
			}
		}
		if muxRaw := strings.TrimSpace(options["mux"]); muxRaw != "" && muxRaw != "0" {
			return "", "", false, fmt.Errorf("unsupported shadowsocks plugin mux: %s", muxRaw)
		}
		addIfNotEmpty(metadata, "certRaw", options["certRaw"])
	default:
		addIfNotEmpty(metadata, "pluginOptsRaw", strings.Join(parts[1:], ";"))
	}

	return network, securityMode, tlsEnabled, nil
}

func parseShadowsocksPluginOptionMap(parts []string) map[string]string {
	options := make(map[string]string, len(parts))
	for _, rawPart := range parts {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			continue
		}
		if key, value, ok := strings.Cut(part, "="); ok {
			options[strings.TrimSpace(key)] = strings.TrimSpace(value)
			continue
		}
		options[part] = part
	}
	return options
}

func normalizePluginPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	raw = strings.ReplaceAll(raw, "\\=", "=")
	raw = strings.ReplaceAll(raw, "\\,", ",")
	raw = strings.ReplaceAll(raw, "\\\\", "\\")
	if unescaped, err := url.PathUnescape(raw); err == nil {
		return unescaped
	}
	return raw
}

func decodeBase64Loose(raw string) ([]byte, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, "\n", "")
	cleaned = strings.ReplaceAll(cleaned, "\r", "")
	cleaned = strings.ReplaceAll(cleaned, "\t", "")

	encodings := []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	}

	for _, enc := range encodings {
		if decoded, err := enc.DecodeString(cleaned); err == nil {
			return decoded, nil
		}
		padded := cleaned
		if mod := len(cleaned) % 4; mod != 0 {
			padded += strings.Repeat("=", 4-mod)
		}
		if decoded, err := enc.DecodeString(padded); err == nil {
			return decoded, nil
		}
	}
	return nil, fmt.Errorf("invalid base64 content")
}

func computeXrayNodeHash(node XrayNode) string {
	h := sha256.Sum256([]byte(stableNodeKey(node)))
	return hex.EncodeToString(h[:])
}

func stableNodeKey(node XrayNode) string {
	var b strings.Builder
	b.WriteString(node.Protocol)
	b.WriteByte('|')
	b.WriteString(node.Server)
	b.WriteByte('|')
	b.WriteString(strconv.Itoa(node.ServerPort))
	b.WriteByte('|')
	b.WriteString(node.Network)
	b.WriteByte('|')
	b.WriteString(node.SecurityMode)
	b.WriteByte('|')
	if node.TLSEnabled {
		b.WriteString("tls")
	} else {
		b.WriteString("notls")
	}
	b.WriteByte('|')
	b.WriteString(stableValueString(node.Metadata))
	return b.String()
}

func stableValueString(v any) string {
	switch val := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(val))
		for key := range val {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, key := range keys {
			parts = append(parts, key+":"+stableValueString(val[key]))
		}
		return "{" + strings.Join(parts, ",") + "}"
	case []string:
		parts := make([]string, 0, len(val))
		for _, item := range val {
			parts = append(parts, stableValueString(item))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case []any:
		parts := make([]string, 0, len(val))
		for _, item := range val {
			parts = append(parts, stableValueString(item))
		}
		return "[" + strings.Join(parts, ",") + "]"
	default:
		encoded, _ := json.Marshal(val)
		return string(encoded)
	}
}

func addIfNotEmpty(target map[string]any, key, value string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	target[key] = strings.TrimSpace(value)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
