// LibrespotProcessAdapter manages a librespot subprocess as a Spotify Connect device.
package adapters

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

type LibrespotConfig struct {
	BinaryPath  string
	Name        string
	DeviceType  string
	CachePath   string
	Volume      float64
	AccessToken string
}

type LibrespotProcessAdapter struct {
	config    LibrespotConfig
	cmd       *exec.Cmd
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	mu        sync.Mutex
	isRunning bool
}

func NewLibrespotProcessAdapter(cfg LibrespotConfig) *LibrespotProcessAdapter {
	return &LibrespotProcessAdapter{config: cfg}
}

func (a *LibrespotProcessAdapter) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.isRunning {
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	args := []string{
		"--name", a.config.Name,
		"--device-type", a.config.DeviceType,
		"--cache", a.config.CachePath,
		"--initial-volume", fmt.Sprintf("%d", int(a.config.Volume*100)),
	}
	if a.config.AccessToken != "" {
		args = append(args, "--access-token", a.config.AccessToken)
	}
	a.cmd = exec.CommandContext(ctx, a.config.BinaryPath, args...)

	stderr, err := a.cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("open librespot stderr: %w", err)
	}
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			log.Printf("librespot: %s", scanner.Text())
		}
	}()

	if err := a.cmd.Start(); err != nil {
		cancel()
		return fmt.Errorf("start librespot: %w", err)
	}
	a.isRunning = true
	log.Printf("librespot started as Spotify Connect device %q", a.config.Name)
	return nil
}

func (a *LibrespotProcessAdapter) Stop() error {
	a.mu.Lock()
	if !a.isRunning || a.cmd == nil || a.cmd.Process == nil {
		a.mu.Unlock()
		return nil
	}
	cmd := a.cmd
	a.isRunning = false
	if a.cancel != nil {
		a.cancel()
	}
	a.mu.Unlock()

	_ = cmd.Process.Signal(syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		a.wg.Wait()
		return err
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		a.wg.Wait()
		return fmt.Errorf("librespot forced to stop after timeout")
	}
}

func (a *LibrespotProcessAdapter) IsRunning() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.isRunning
}
