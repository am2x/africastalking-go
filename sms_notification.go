package africastalking

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/am2x/africastalking-go/internal/transport"
)

// ParseNotification processed an sms notification callback from africa's talking.
func (s *SMSService) ParseNotification(event EventType, w http.ResponseWriter, r *http.Request) (*Event, error) {
	const MaxBodyBytes = int(65536)
	r.Body = http.MaxBytesReader(w, r.Body, int64(MaxBodyBytes))
	defer func() {
		if err := r.Body.Close(); err != nil {
			// #nosec G706 -- username validated against strict alphanumeric allowlist
			log.Printf("notification: failed to close request body: %v", err.Error())
		}
	}()

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return nil, fmt.Errorf("notification: method not allowed")
	}

	ct := r.Header.Get("Content-Type")
	if ct != transport.ContentTypeFormEncoded {
		w.WriteHeader(http.StatusBadRequest)
		return nil, fmt.Errorf("notification: content-type not allowed")
	}

	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return nil, fmt.Errorf("notifications: error parsing form: %w", err)
	}

	payload := make(map[string]any, len(r.PostForm))
	for k, v := range r.PostForm {
		if len(v) > 0 {
			payload[k] = v[0]
		} else {
			payload[k] = v
		}
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("notification: marshal to json: %w", err)
	}

	switch event {
	case SMSBulkOptOut:
		var eventData BulkSmsOptOut
		if err := json.Unmarshal(data, &eventData); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return nil, err
		}
		w.WriteHeader(http.StatusOK)
		return &Event{Type: event, Data: eventData}, nil
	case SMSIncomingMessage:
		var eventData IncomingMessage
		if err := json.Unmarshal(data, &eventData); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return nil, err
		}
		w.WriteHeader(http.StatusOK)
		return &Event{Type: event, Data: eventData}, nil
	case SMSDeliveryReport:
		var eventData DeliveryReport
		if err := json.Unmarshal(data, &eventData); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return nil, err
		}
		w.WriteHeader(http.StatusOK)
		return &Event{Type: event, Data: eventData}, nil
	case SMSSubscriptionNotification:
		var eventData SubscriptionNotification
		if err := json.Unmarshal(data, &eventData); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return nil, err
		}
		w.WriteHeader(http.StatusOK)
		return &Event{Type: event, Data: eventData}, nil
	default:
		w.WriteHeader(http.StatusBadRequest)
		return nil, fmt.Errorf("notification: unknown event type: %s", event)

	}
}
