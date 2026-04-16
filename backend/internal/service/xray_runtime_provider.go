package service

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
)

func ProvideXrayRuntimeService(instanceRepo XrayInstanceRepository) *XrayRuntimeService {
	binaryPath := strings.TrimSpace(os.Getenv("XRAY_BINARY_PATH"))
	if binaryPath == "" {
		binaryPath = strings.TrimSpace(os.Getenv("XRAY_BIN"))
	}
	if binaryPath == "" {
		if resolved, err := exec.LookPath("xray"); err == nil {
			binaryPath = resolved
		}
	}

	runtimeDir := strings.TrimSpace(os.Getenv("XRAY_RUNTIME_DIR"))
	if runtimeDir == "" {
		runtimeDir = filepath.Join(".", "data", "xray-runtime")
	}

	return NewXrayRuntimeService(binaryPath, runtimeDir, instanceRepo, NewXrayConfigGenerator(runtimeDir))
}

func ProvideXrayAdminService(
	subscriptionRepo XraySubscriptionRepository,
	nodeRepo XrayNodeRepository,
	instanceRepo XrayInstanceRepository,
	entClient *dbent.Client,
	runtimeService *XrayRuntimeService,
) *XrayAdminService {
	return NewXrayAdminService(subscriptionRepo, nodeRepo, instanceRepo, entClient, runtimeService)
}

func ProvideXrayRuntimeCleanup(runtimeService *XrayRuntimeService) func(context.Context) error {
	return func(ctx context.Context) error {
		if runtimeService == nil {
			return nil
		}
		return runtimeService.StopAll(ctx)
	}
}
