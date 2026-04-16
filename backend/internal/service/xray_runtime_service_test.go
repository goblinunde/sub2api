package service

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type xrayRuntimeRepoStub struct {
	instance      *XrayInstance
	stateHistory  []string
	errorMessages []string
}

func (s *xrayRuntimeRepoStub) Create(context.Context, *XrayInstance) error { return nil }
func (s *xrayRuntimeRepoStub) GetByID(context.Context, int64) (*XrayInstance, error) {
	if s.instance == nil {
		return nil, ErrXrayInstanceNotFound
	}
	cp := *s.instance
	return &cp, nil
}
func (s *xrayRuntimeRepoStub) List(context.Context) ([]XrayInstance, error) { return nil, nil }
func (s *xrayRuntimeRepoStub) Delete(context.Context, int64) error          { return nil }
func (s *xrayRuntimeRepoStub) SetDefault(context.Context, int64) error      { return nil }

func (s *xrayRuntimeRepoStub) Update(_ context.Context, instance *XrayInstance) error {
	cp := *instance
	s.instance = &cp
	return nil
}

func (s *xrayRuntimeRepoStub) UpdateRuntimeState(_ context.Context, id int64, status string, pid *int, lastError *string) error {
	if s.instance != nil && s.instance.ID == id {
		s.instance.Status = status
		s.instance.PID = pid
		if lastError != nil {
			s.instance.LastError = *lastError
			s.errorMessages = append(s.errorMessages, *lastError)
		}
	}
	s.stateHistory = append(s.stateHistory, status)
	return nil
}

func TestXrayRuntimeService_StartAndStop(t *testing.T) {
	runtimeDir := t.TempDir()
	binary := createStubXrayBinary(t, runtimeDir)
	repo := &xrayRuntimeRepoStub{
		instance: &XrayInstance{
			ID:          7,
			Name:        "instance-a",
			NodeID:      3,
			ListenHost:  "127.0.0.1",
			ListenPort:  11080,
			InboundType: XrayInboundTypeSocks5,
			Status:      XrayInstanceStatusStopped,
		},
	}
	service := NewXrayRuntimeService(binary, runtimeDir, repo, NewXrayConfigGenerator(runtimeDir))
	node := &XrayNode{
		ID:           3,
		Name:         "node-a",
		Protocol:     XrayProtocolVLESS,
		Server:       "vless.example.com",
		ServerPort:   443,
		TLSEnabled:   true,
		SecurityMode: "tls",
		Metadata: map[string]any{
			"id":         "d8f9885f-0d6a-4cf1-97b6-3c9e33f3c111",
			"encryption": "none",
			"sni":        "vless.example.com",
		},
	}

	err := service.Start(context.Background(), repo.instance, node)
	require.NoError(t, err)
	require.NotNil(t, repo.instance.PID)
	require.Equal(t, XrayInstanceStatusRunning, repo.instance.Status)
	require.FileExists(t, filepath.Join(runtimeDir, "configs", "instance-7.json"))
	require.FileExists(t, filepath.Join(runtimeDir, "logs", "instance-7.log"))
	require.FileExists(t, filepath.Join(runtimeDir, "state", "instance-7.pid"))

	err = service.Stop(context.Background(), repo.instance)
	require.NoError(t, err)
	require.Nil(t, repo.instance.PID)
	require.Equal(t, XrayInstanceStatusStopped, repo.instance.Status)
	_, err = os.Stat(filepath.Join(runtimeDir, "state", "instance-7.pid"))
	require.True(t, os.IsNotExist(err))
	require.Equal(t, []string{XrayInstanceStatusStarting, XrayInstanceStatusRunning, XrayInstanceStatusStopping, XrayInstanceStatusStopped}, repo.stateHistory)
}

func TestXrayRuntimeService_MissingBinaryMarksError(t *testing.T) {
	runtimeDir := t.TempDir()
	repo := &xrayRuntimeRepoStub{
		instance: &XrayInstance{
			ID:          8,
			Name:        "instance-b",
			NodeID:      4,
			ListenHost:  "127.0.0.1",
			ListenPort:  11081,
			InboundType: XrayInboundTypeSocks5,
			Status:      XrayInstanceStatusStopped,
		},
	}
	service := NewXrayRuntimeService(filepath.Join(runtimeDir, "missing-xray"), runtimeDir, repo, NewXrayConfigGenerator(runtimeDir))

	err := service.Start(context.Background(), repo.instance, &XrayNode{
		ID:         4,
		Protocol:   XrayProtocolShadowsocks,
		Server:     "ss.example.com",
		ServerPort: 8388,
		Metadata: map[string]any{
			"method":   "aes-256-gcm",
			"password": "secret",
		},
	})
	require.Error(t, err)
	require.Equal(t, XrayInstanceStatusError, repo.instance.Status)
	require.NotEmpty(t, repo.errorMessages)
}

func TestXrayRuntimeService_CleanupStalePIDFile(t *testing.T) {
	runtimeDir := t.TempDir()
	repo := &xrayRuntimeRepoStub{
		instance: &XrayInstance{
			ID:          9,
			Name:        "instance-c",
			NodeID:      5,
			ListenHost:  "127.0.0.1",
			ListenPort:  11082,
			InboundType: XrayInboundTypeSocks5,
			Status:      XrayInstanceStatusRunning,
		},
	}
	service := NewXrayRuntimeService("/bin/true", runtimeDir, repo, NewXrayConfigGenerator(runtimeDir))

	pidFile := filepath.Join(runtimeDir, "state", "instance-9.pid")
	require.NoError(t, os.MkdirAll(filepath.Dir(pidFile), 0o755))
	require.NoError(t, os.WriteFile(pidFile, []byte("999999"), 0o644))

	err := service.CleanupStaleState(context.Background(), repo.instance)
	require.NoError(t, err)
	_, statErr := os.Stat(pidFile)
	require.True(t, os.IsNotExist(statErr))
	require.Equal(t, XrayInstanceStatusStopped, repo.instance.Status)
}

func createStubXrayBinary(t *testing.T, dir string) string {
	t.Helper()

	path := filepath.Join(dir, "xray-stub.sh")
	content := "#!/bin/sh\nCONFIG=\"\"\nwhile [ \"$#\" -gt 0 ]; do\n  if [ \"$1\" = \"-config\" ]; then\n    CONFIG=\"$2\"\n    shift 2\n    continue\n  fi\n  shift\n done\n echo \"$CONFIG\" >> \"" + filepath.Join(dir, "stub.log") + "\"\n trap 'exit 0' TERM INT\n while true; do\n   sleep 1\n done\n"
	require.NoError(t, os.WriteFile(path, []byte(content), 0o755))
	return path
}
