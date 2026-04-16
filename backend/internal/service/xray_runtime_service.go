package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type XrayRuntimeService struct {
	binaryPath string
	runtimeDir string
	repo       XrayInstanceRepository
	generator  *XrayConfigGenerator

	mu        sync.Mutex
	processes map[int64]*exec.Cmd
}

func NewXrayRuntimeService(
	binaryPath string,
	runtimeDir string,
	repo XrayInstanceRepository,
	generator *XrayConfigGenerator,
) *XrayRuntimeService {
	if generator == nil {
		generator = NewXrayConfigGenerator(runtimeDir)
	}
	return &XrayRuntimeService{
		binaryPath: binaryPath,
		runtimeDir: runtimeDir,
		repo:       repo,
		generator:  generator,
		processes:  make(map[int64]*exec.Cmd),
	}
}

func (s *XrayRuntimeService) Start(ctx context.Context, instance *XrayInstance, node *XrayNode) error {
	if s == nil {
		return fmt.Errorf("nil xray runtime service")
	}
	if instance == nil || node == nil {
		return fmt.Errorf("instance and node are required")
	}
	if strings.TrimSpace(s.binaryPath) == "" {
		return s.markRuntimeError(ctx, instance.ID, "xray binary path is empty")
	}
	if _, err := os.Stat(s.binaryPath); err != nil {
		return s.markRuntimeError(ctx, instance.ID, fmt.Sprintf("xray binary not found: %v", err))
	}

	if err := s.cleanupStalePIDFile(ctx, instance); err != nil {
		return err
	}
	if pid, err := s.resolvePID(instance); err == nil && pid > 0 && processAlive(pid) {
		return infraerrors.Conflict("XRAY_INSTANCE_ALREADY_RUNNING", "xray instance is already running")
	}

	if err := s.repo.UpdateRuntimeState(ctx, instance.ID, XrayInstanceStatusStarting, nil, nil); err != nil {
		return err
	}

	raw, configPath, err := s.generator.Generate(instance, node)
	if err != nil {
		return s.markRuntimeError(ctx, instance.ID, err.Error())
	}
	_ = raw

	logPath := filepath.Join(s.runtimeDir, "logs", fmt.Sprintf("instance-%d.log", instance.ID))
	if instance.LogPath != "" {
		logPath = instance.LogPath
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
		return s.markRuntimeError(ctx, instance.ID, err.Error())
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return s.markRuntimeError(ctx, instance.ID, err.Error())
	}
	defer func() { _ = logFile.Close() }()

	cmd := exec.CommandContext(context.Background(), s.binaryPath, "-config", configPath)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		return s.markRuntimeError(ctx, instance.ID, err.Error())
	}

	pid := cmd.Process.Pid
	if err := s.writePIDFile(instance.ID, pid); err != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		return s.markRuntimeError(ctx, instance.ID, err.Error())
	}

	now := time.Now()
	instance.ConfigPath = configPath
	instance.LogPath = logPath
	instance.PID = &pid
	instance.Status = XrayInstanceStatusRunning
	instance.LastStartedAt = &now
	instance.LastError = ""
	if err := s.repo.Update(ctx, instance); err != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		_ = os.Remove(s.pidFilePath(instance.ID))
		return err
	}
	if err := s.repo.UpdateRuntimeState(ctx, instance.ID, XrayInstanceStatusRunning, &pid, nil); err != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
		_ = os.Remove(s.pidFilePath(instance.ID))
		return err
	}

	s.mu.Lock()
	s.processes[instance.ID] = cmd
	s.mu.Unlock()
	return nil
}

func (s *XrayRuntimeService) Stop(ctx context.Context, instance *XrayInstance) error {
	if s == nil || instance == nil {
		return fmt.Errorf("instance is required")
	}

	pid, err := s.resolvePID(instance)
	if err != nil {
		return err
	}
	if pid == 0 {
		_ = os.Remove(s.pidFilePath(instance.ID))
		return s.repo.UpdateRuntimeState(ctx, instance.ID, XrayInstanceStatusStopped, nil, nil)
	}

	if err := s.repo.UpdateRuntimeState(ctx, instance.ID, XrayInstanceStatusStopping, &pid, nil); err != nil {
		return err
	}

	s.mu.Lock()
	cmd := s.processes[instance.ID]
	s.mu.Unlock()

	var waitErr error
	if cmd != nil && cmd.Process != nil {
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil && !isAlreadyExited(err) {
			return s.markRuntimeError(ctx, instance.ID, err.Error())
		}
		_, waitErr = cmd.Process.Wait()
	} else {
		proc, err := os.FindProcess(pid)
		if err != nil {
			return err
		}
		if err := proc.Signal(syscall.SIGTERM); err != nil && !isAlreadyExited(err) {
			return s.markRuntimeError(ctx, instance.ID, err.Error())
		}
		waitErr = waitForPIDExit(pid, 5*time.Second)
	}

	s.mu.Lock()
	delete(s.processes, instance.ID)
	s.mu.Unlock()
	_ = os.Remove(s.pidFilePath(instance.ID))
	instance.PID = nil
	instance.Status = XrayInstanceStatusStopped
	now := time.Now()
	instance.LastStoppedAt = &now
	instance.LastError = ""

	if waitErr != nil && !isAlreadyExited(waitErr) {
		return s.markRuntimeError(ctx, instance.ID, waitErr.Error())
	}
	if err := s.repo.Update(ctx, instance); err != nil {
		return err
	}
	return s.repo.UpdateRuntimeState(ctx, instance.ID, XrayInstanceStatusStopped, nil, nil)
}

func (s *XrayRuntimeService) CleanupStaleState(ctx context.Context, instance *XrayInstance) error {
	if s == nil || instance == nil {
		return fmt.Errorf("instance is required")
	}
	return s.cleanupStalePIDFile(ctx, instance)
}

func (s *XrayRuntimeService) StopAll(ctx context.Context) error {
	if s == nil || s.repo == nil {
		return nil
	}
	instances, err := s.repo.List(ctx)
	if err != nil {
		return err
	}
	for i := range instances {
		instance := instances[i]
		if instance.PID == nil && instance.Status != XrayInstanceStatusRunning && instance.Status != XrayInstanceStatusStarting && instance.Status != XrayInstanceStatusStopping {
			continue
		}
		if stopErr := s.Stop(ctx, &instance); stopErr != nil && !errors.Is(stopErr, ErrXrayInstanceNotFound) {
			return stopErr
		}
	}
	return nil
}

func (s *XrayRuntimeService) cleanupStalePIDFile(ctx context.Context, instance *XrayInstance) error {
	pid, err := s.resolvePID(instance)
	if err != nil {
		return err
	}
	if pid == 0 || processAlive(pid) {
		return nil
	}
	_ = os.Remove(s.pidFilePath(instance.ID))
	instance.PID = nil
	instance.Status = XrayInstanceStatusStopped
	return s.repo.UpdateRuntimeState(ctx, instance.ID, XrayInstanceStatusStopped, nil, nil)
}

func (s *XrayRuntimeService) resolvePID(instance *XrayInstance) (int, error) {
	if instance != nil && instance.PID != nil && *instance.PID > 0 {
		return *instance.PID, nil
	}

	raw, err := os.ReadFile(s.pidFilePath(instance.ID))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		return 0, err
	}
	return pid, nil
}

func (s *XrayRuntimeService) writePIDFile(instanceID int64, pid int) error {
	stateDir := filepath.Dir(s.pidFilePath(instanceID))
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(s.pidFilePath(instanceID), []byte(strconv.Itoa(pid)), 0o644)
}

func (s *XrayRuntimeService) pidFilePath(instanceID int64) string {
	return filepath.Join(s.runtimeDir, "state", fmt.Sprintf("instance-%d.pid", instanceID))
}

func (s *XrayRuntimeService) markRuntimeError(ctx context.Context, instanceID int64, message string) error {
	msg := strings.TrimSpace(message)
	if msg == "" {
		msg = "unknown xray runtime error"
	}
	_ = s.repo.UpdateRuntimeState(ctx, instanceID, XrayInstanceStatusError, nil, &msg)
	return errors.New(msg)
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}

func waitForPIDExit(pid int, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if !processAlive(pid) {
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("process %d did not exit before timeout", pid)
}

func isAlreadyExited(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "process already finished") || strings.Contains(msg, "no such process")
}
