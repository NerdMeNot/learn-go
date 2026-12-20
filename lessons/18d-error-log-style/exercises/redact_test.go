package redact

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func logged(f func(*slog.Logger)) string {
	var buf bytes.Buffer
	f(slog.New(slog.NewJSONHandler(&buf, nil)))
	return buf.String()
}

func TestPassword(t *testing.T) {
	out := logged(func(l *slog.Logger) { l.Info("reset", "password", Password("hunter2")) })
	if strings.Contains(out, "hunter2") {
		t.Errorf("the password reached the log: %s", out)
	}
	if !strings.Contains(out, `"password":"REDACTED"`) {
		t.Errorf("want \"password\":\"REDACTED\" in %s", out)
	}
}

func TestAccount(t *testing.T) {
	a := Account{Name: "ana", Email: "ana@example.com", Password: "hunter2"}
	out := logged(func(l *slog.Logger) { l.Info("login", "account", a) })
	for _, secret := range []string{"hunter2", "ana@example.com"} {
		if strings.Contains(out, secret) {
			t.Errorf("%q reached the log: %s", secret, out)
		}
	}
	if !strings.Contains(out, `"account":{"name":"ana"}`) {
		t.Errorf(`want "account":{"name":"ana"} in %s`, out)
	}
}

func TestEmptyPassword(t *testing.T) {
	out := logged(func(l *slog.Logger) { l.Info("reset", "password", Password("")) })
	if !strings.Contains(out, `"password":"REDACTED"`) {
		t.Errorf("an empty password should be redacted too: %s", out)
	}
}
