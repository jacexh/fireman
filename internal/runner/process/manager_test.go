package process

import (
	"context"
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	m := NewManager("/usr/bin/echo", "/workspace", "/plugins")
	if m == nil {
		t.Fatal("expected non-nil manager")
	}
	if m.binary != "/usr/bin/echo" {
		t.Fatalf("expected binary /usr/bin/echo, got %s", m.binary)
	}
}

func TestManagerStartStop(t *testing.T) {
	m := NewManager("/usr/bin/cat", "/tmp", "/tmp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.Start(ctx, nil); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if !m.Running() {
		t.Fatal("expected process to be running")
	}

	if err := m.Stop(); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}

	if m.Running() {
		t.Fatal("expected process to be stopped")
	}
}

func TestManagerWriteStdin(t *testing.T) {
	m := NewManager("/usr/bin/cat", "/tmp", "/tmp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.Start(ctx, nil); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer m.Stop()

	if err := m.WriteStdin([]byte("hello\n")); err != nil {
		t.Fatalf("WriteStdin failed: %v", err)
	}

	select {
	case line := <-m.Lines():
		if string(line) != "hello" {
			t.Fatalf("expected 'hello', got %q", string(line))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for output")
	}
}

func TestManagerInterrupt(t *testing.T) {
	m := NewManager("/usr/bin/sleep", "/tmp", "/tmp")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.Start(ctx, []string{"60"}); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	if err := m.Interrupt(); err != nil {
		t.Fatalf("Interrupt failed: %v", err)
	}

	select {
	case <-m.Done():
		// ok
	case <-time.After(3 * time.Second):
		t.Fatal("process did not exit after interrupt")
	}
}
