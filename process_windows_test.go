package main

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

func TestConPTYLifecycle(t *testing.T) {
	child, err := launch(commandOptions{TTY: true, Shell: true, dimensions: dimensions{80, 24}})
	if err != nil {
		t.Fatal(err)
	}
	output := child.output[0].file
	t.Cleanup(func() {
		child.stop()
		output.Close()
		child.input.Close()
	})
	data := make(chan string, 32)
	exited := make(chan int, 1)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := output.Read(buf)
			if n > 0 {
				data <- string(buf[:n])
			}
			if err != nil {
				close(data)
				return
			}
		}
	}()
	go func() { exited <- child.wait() }()

	var seen bytes.Buffer
	receive := func(marker string) {
		t.Helper()
		timeout := time.NewTimer(15 * time.Second)
		defer timeout.Stop()
		for !strings.Contains(seen.String(), marker) {
			select {
			case s, ok := <-data:
				if !ok {
					t.Fatalf("ConPTY output closed while waiting for %q: %q", marker, seen.String())
				}
				seen.WriteString(s)
			case <-timeout.C:
				t.Fatalf("ConPTY did not produce %q: %q", marker, seen.String())
			}
		}
	}
	write := func(format string, args ...any) {
		t.Helper()
		if _, err := io.WriteString(child.input, fmt.Sprintf(format, args...)+"\r"); err != nil {
			t.Fatal(err)
		}
	}

	write("[Console]::WriteLine(('FIRST' + [Console]::WindowWidth + 'x' + [Console]::WindowHeight))")
	receive("FIRST80x24")
	if err := child.resize(dimensions{97, 36}); err != nil {
		t.Fatal(err)
	}
	write("[Console]::WriteLine(('SECOND' + [Console]::WindowWidth + 'x' + [Console]::WindowHeight + [char]0xD55C))")
	receive("SECOND97x36한")
	write("exit 17")
	select {
	case code := <-exited:
		if code != 17 {
			t.Fatalf("PowerShell exit code = %d, want 17", code)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("ConPTY did not exit after PowerShell exited")
	}
}

func TestConPTYStopsWithRelay(t *testing.T) {
	child, err := launch(commandOptions{TTY: true, Shell: true, dimensions: dimensions{80, 24}})
	if err != nil {
		t.Fatal(err)
	}
	defer child.input.Close()
	defer child.output[0].file.Close()
	defer child.stop()
	drained := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, child.output[0].file)
		close(drained)
	}()
	exited := make(chan int, 1)
	go func() { exited <- child.wait() }()
	child.stop()
	select {
	case <-exited:
	case <-time.After(15 * time.Second):
		t.Fatal("PowerShell did not stop on relay cancellation")
	}
	select {
	case <-drained:
	case <-time.After(15 * time.Second):
		t.Fatal("ConPTY did not close its output pipe")
	}
}
