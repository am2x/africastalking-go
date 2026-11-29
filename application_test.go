package africastalking

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/am2x/africastalking-go/internal/testutil"
	"github.com/am2x/africastalking-go/internal/transport"
)

func TestApplicationRequestShape(t *testing.T) {
	at, srv := newTestClient(t, testutil.Fixture(t, http.StatusOK, "sms/application_success.json"))

	if _, err := at.SMS.at.ApplicationData(context.Background()); err != nil {
		t.Fatalf("ApplicationData() = %v", err)
	}

	got := srv.LastRequest(t)
	if got.Method != http.MethodGet {
		t.Errorf("Method = %q, want GET", got.Method)
	}
	if got.Path != applicationPath {
		t.Errorf("Path = %q, want %q", got.Path, applicationPath)
	}
	if got.Accept != transport.ContentTypeJSON {
		t.Errorf("Accept = %q, want application/json", got.Accept)
	}
	if got.APIKey != testAPIKey {
		t.Errorf("apiKey = %q, want the client's key", got.APIKey)
	}

	// A GET has no body, so it should not claim a content type.
	if got.ContentType != "" {
		t.Errorf("Content-Type = %q, want it unset on a bodyless GET", got.ContentType)
	}
	if len(got.Body) != 0 {
		t.Errorf("Body = %q, want empty on a GET", got.Body)
	}
}

func TestApplicationDataDecodesMessages(t *testing.T) {
	at, _ := newTestClient(t, testutil.Fixture(t, http.StatusOK, "sms/application_success.json"))

	resp, err := at.SMS.at.ApplicationData(context.Background())
	if err != nil {
		t.Fatalf("Application() = %v", err)
	}

	if resp.UserData.Balance != "KES 1785.50" {
		t.Errorf("Balance = %q, want KES 1785.50", resp.UserData.Balance)
	}
}

func TestApplicationDataEmptyInboxIsNotAnError(t *testing.T) {
	at, _ := newTestClient(t, testutil.Fixture(t, http.StatusOK, "sms/application_empty.json"))

	resp, err := at.ApplicationData(context.Background())
	if err != nil {
		t.Fatalf("Application() = %v, want nil", err)
	}
	if len(resp.UserData.Balance) != 0 {
		t.Errorf("len(Messages) = %d, want 0", len(resp.UserData.Balance))
	}
}

func TestApplicationDataMapsNon2xxToAPIError(t *testing.T) {
	at, _ := newTestClient(t, testutil.Fixture(t, http.StatusUnauthorized, "sms/application_invalid_key.json"))

	_, err := at.ApplicationData(context.Background())
	if err == nil {
		t.Fatal("Application() = nil error, want an APIError")
	}
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("errors.Is(err, ErrUnauthorized) = false; err = %v", err)
	}
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("errors.As could not extract *APIError from %v", err)
	}
	if apiErr.Endpoint != applicationPath {
		t.Errorf("Endpoint = %q, want %q", apiErr.Endpoint, applicationPath)
	}
}

func TestApplicationIsRetried(t *testing.T) {
	// A application call is a read with no side effect, so unlike a send it is safe to
	// retry a transient failure.
	at, srv := newTestClient(t, testutil.Sequence(
		testutil.Respond(http.StatusServiceUnavailable, `{}`),
		testutil.Fixture(t, http.StatusOK, "sms/application_success.json"),
	))

	resp, err := at.ApplicationData(context.Background())
	if err != nil {
		t.Fatalf("Application() = %v, want the retry to succeed", err)
	}
	if resp.UserData.Balance != "KES 1785.50" {
		t.Errorf("Balance = %q want KES 1785.50 after the retry", resp.UserData.Balance)
	}
	if srv.Count() != 2 {
		t.Errorf("server saw %d requests, want 2 (one failure then a retry)", srv.Count())
	}
}
