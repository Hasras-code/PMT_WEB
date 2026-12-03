package auth

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

type failingMailer struct{ err error }

func (m failingMailer) Send(context.Context, string, string, string) error { return m.err }

func TestMailDeliveryFailureIsDiagnosableWithoutLoggingRecipientOrToken(t *testing.T) {
	var output bytes.Buffer
	service := Service{
		Mail: failingMailer{err: errors.New("SMTP authentication failed: 535 invalid credentials")},
		Log:  slog.New(slog.NewTextHandler(&output, nil)),
	}
	service.send(context.Background(), "student@example.test", "EMAIL_VERIFY", "secret-verification-token")

	log := output.String()
	if !strings.Contains(log, "SMTP authentication failed: 535 invalid credentials") {
		t.Fatalf("SMTP failure reason missing from log: %s", log)
	}
	if strings.Contains(log, "student@example.test") || strings.Contains(log, "secret-verification-token") {
		t.Fatalf("mail log exposed recipient or token: %s", log)
	}
}
