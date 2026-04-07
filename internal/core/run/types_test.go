package run

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigUIEnabledRequiresTTYLikeStreams(t *testing.T) {
	tmpDir := t.TempDir()
	stdinPath := filepath.Join(tmpDir, "stdin.txt")
	stdoutPath := filepath.Join(tmpDir, "stdout.txt")
	stderrPath := filepath.Join(tmpDir, "stderr.txt")
	if err := os.WriteFile(stdinPath, []byte("in"), 0o600); err != nil {
		t.Fatalf("write stdin fixture: %v", err)
	}
	if err := os.WriteFile(stdoutPath, []byte("out"), 0o600); err != nil {
		t.Fatalf("write stdout fixture: %v", err)
	}
	if err := os.WriteFile(stderrPath, []byte("err"), 0o600); err != nil {
		t.Fatalf("write stderr fixture: %v", err)
	}

	stdinFile, err := os.Open(stdinPath)
	if err != nil {
		t.Fatalf("open stdin fixture: %v", err)
	}
	defer stdinFile.Close()
	stdoutFile, err := os.OpenFile(stdoutPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("open stdout fixture: %v", err)
	}
	defer stdoutFile.Close()
	stderrFile, err := os.OpenFile(stderrPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("open stderr fixture: %v", err)
	}
	defer stderrFile.Close()

	prevStdin := uiStdin
	prevStdout := uiStdout
	prevStderr := uiStderr
	t.Cleanup(func() {
		uiStdin = prevStdin
		uiStdout = prevStdout
		uiStderr = prevStderr
	})

	uiStdin = func() *os.File { return stdinFile }
	uiStdout = func() *os.File { return stdoutFile }
	uiStderr = func() *os.File { return stderrFile }

	cfg := &config{outputFormat: "", dryRun: false}
	if cfg.uiEnabled() {
		t.Fatal("expected UI to be disabled without tty-like stdio")
	}
}
