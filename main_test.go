package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

func TestConfirmAnswers(t *testing.T) {
	for in, want := range map[string]bool{
		"y\n": true, "YES\n": true, "j\n": true, "ja\n": true,
		"n\n": false, "\n": false, "": false,
	} {
		ask := confirmer(context.Background(), strings.NewReader(in), io.Discard, false)
		if got := ask("Continue?"); got != want {
			t.Errorf("answer %q = %v, want %v", in, got, want)
		}
	}
}

func TestConfirmYesFlagSkipsPrompt(t *testing.T) {
	var out bytes.Buffer
	if !confirmer(context.Background(), strings.NewReader(""), &out, true)("Continue?") {
		t.Error("-y must answer yes")
	}
	if out.Len() != 0 {
		t.Errorf("-y must not prompt, got %q", out.String())
	}
}

// Ctrl+C at the prompt has to end it; the terminal read itself never returns.
func TestConfirmInterruptedIsNo(t *testing.T) {
	r, w := io.Pipe()
	defer func() { _ = w.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got := make(chan bool, 1)
	go func() { got <- confirmer(ctx, r, io.Discard, false)("Continue?") }()
	select {
	case yes := <-got:
		if yes {
			t.Error("an interrupted prompt must not count as yes")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("prompt still waiting after the interrupt")
	}
}

// Errors quote CLI stderr, which can carry container-chosen text.
func TestPrintErrorSanitizes(t *testing.T) {
	var out bytes.Buffer
	printError(&out, errors.New("bad\x1b]52;c;cGF5bG9hZA==\x07name"))
	if strings.ContainsAny(out.String(), "\x1b\x07") {
		t.Errorf("escape sequence reached the terminal: %q", out.String())
	}
	if !strings.Contains(out.String(), "bad") {
		t.Errorf("error text lost: %q", out.String())
	}
}
