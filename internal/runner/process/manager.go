package process

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

type Manager struct {
	binary     string
	workDir    string
	pluginsDir string

	cmd     *exec.Cmd
	stdin   io.WriteCloser
	lines   chan []byte
	done    chan struct{}
	mu      sync.Mutex
	running bool
}

func NewManager(binary, workDir, pluginsDir string) *Manager {
	return &Manager{
		binary:     binary,
		workDir:    workDir,
		pluginsDir: pluginsDir,
		lines:      make(chan []byte, 256),
		done:       make(chan struct{}),
	}
}

func (m *Manager) Start(ctx context.Context, extraArgs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	args := extraArgs
	m.cmd = exec.CommandContext(ctx, m.binary, args...)
	m.cmd.Dir = m.workDir
	m.cmd.Env = os.Environ()
	m.cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	var err error
	m.stdin, err = m.cmd.StdinPipe()
	if err != nil {
		return err
	}

	stdout, err := m.cmd.StdoutPipe()
	if err != nil {
		return err
	}

	if err := m.cmd.Start(); err != nil {
		return err
	}

	m.running = true

	go func() {
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
		for scanner.Scan() {
			line := make([]byte, len(scanner.Bytes()))
			copy(line, scanner.Bytes())
			m.lines <- line
		}
	}()

	go func() {
		m.cmd.Wait()
		m.mu.Lock()
		m.running = false
		m.mu.Unlock()
		close(m.done)
	}()

	return nil
}

func (m *Manager) WriteStdin(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return os.ErrClosed
	}
	_, err := m.stdin.Write(data)
	return err
}

func (m *Manager) Interrupt() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running || m.cmd.Process == nil {
		return nil
	}
	return m.cmd.Process.Signal(syscall.SIGINT)
}

func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running || m.cmd.Process == nil {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()

	m.stdin.Close()
	m.Interrupt()

	select {
	case <-m.done:
		return nil
	case <-time.After(5 * time.Second):
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.running && m.cmd.Process != nil {
			return m.cmd.Process.Kill()
		}
		return nil
	}
}

func (m *Manager) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

func (m *Manager) Lines() <-chan []byte {
	return m.lines
}

func (m *Manager) Done() <-chan struct{} {
	return m.done
}
