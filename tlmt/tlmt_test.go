package tlmt

import (
	"errors"
	"net/http"
	"testing"
)

type countingTransport struct {
	requests int
}

func (transport *countingTransport) RoundTrip(_ *http.Request) (*http.Response, error) {
	transport.requests++
	return nil, errors.New("unexpected request")
}

func TestNewEventDoesNotLookUpIPWhenDisabled(t *testing.T) {
	t.Setenv("DISABLE_TELEMETRY", "1")

	originalTransport := http.DefaultTransport
	transport := &countingTransport{}
	http.DefaultTransport = transport
	t.Cleanup(func() {
		http.DefaultTransport = originalTransport
	})

	event := NewEvent("test", map[string]any{"key": "value"})
	if transport.requests != 0 {
		t.Errorf("made %d HTTP requests with telemetry disabled", transport.requests)
	}
	if event.AnonymousID != "" || event.Name != "" || event.Properties != nil {
		t.Errorf("expected an empty event with telemetry disabled, got %+v", event)
	}
}
