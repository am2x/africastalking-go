package africastalking

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/am2x/africastalking-go/internal/testutil"
	"github.com/am2x/africastalking-go/internal/transport"
)

// fastClient is a client with retry delays collapsed so tests do not sleep.
func testClient() *transport.HTTPClient {
	c := transport.New()
	c.BaseDelay = time.Nanosecond
	c.MaxDelay = time.Millisecond

	return c
}

func jsonReq(url, method, contentType string, retryable bool, body []byte) transport.Request {
	return transport.Request{
		Method:      method,
		URL:         url,
		ContentType: contentType,
		Body:        body,
		Retryable:   retryable,
	}
}

func TestParseNotification(t *testing.T) {
	svc := &SMSService{}
	tests := []struct {
		name           string // description of this test case
		eventType      EventType
		method         string
		contentType    string
		payload        url.Values
		wantStatusCode int
		wantType       *Event
		wantErr        bool
	}{
		// TODO: Add test cases.
		{
			name:           "valid bulk sms opt out",
			eventType:      SMSBulkOptOut,
			method:         http.MethodPost,
			contentType:    transport.ContentTypeFormEncoded,
			payload:        url.Values{"senderId": {"TXid_123"}, "phoneNumber": {"+12345"}},
			wantStatusCode: http.StatusOK,
			wantType: &Event{
				Type: SMSBulkOptOut,
				Data: BulkSmsOptOut{SenderID: "TXid_123", PhoneNumber: "+12345"},
			},
			wantErr: false,
		},
		{
			name:           "rejects GET method",
			method:         http.MethodGet,
			contentType:    transport.ContentTypeFormEncoded,
			payload:        nil,
			wantStatusCode: http.StatusMethodNotAllowed,
			wantErr:        true,
			wantType:       nil,
		},
		{
			name:           "rejects oversized payload",
			method:         http.MethodPost,
			contentType:    transport.ContentTypeFormEncoded,
			payload:        url.Values{"data": {"+ strings.Repeat(`a`, 70000) + `"}},
			wantStatusCode: http.StatusBadRequest,
			wantType:       nil,
			wantErr:        true,
		},
		{
			name:           "rejects missing required fields",
			method:         http.MethodPost,
			contentType:    transport.ContentTypeFormEncoded,
			payload:        url.Values{"unknown": {"field"}},
			wantStatusCode: http.StatusBadRequest,
			wantType:       nil,
			wantErr:        true,
		},
		{
			name:           "rejects malformed Form",
			method:         http.MethodPost,
			contentType:    transport.ContentTypeFormEncoded,
			payload:        url.Values{"id": {"=unclosed"}},
			wantStatusCode: http.StatusBadRequest,
			wantType:       nil,
			wantErr:        true,
		},
		{
			name:           "rejects wrong content-type",
			method:         http.MethodPost,
			contentType:    transport.ContentTypeJSON,
			payload:        url.Values{"id": {"ATXid_123"}, "status": {"Success"}},
			wantStatusCode: http.StatusBadRequest,
			wantType:       nil,
			wantErr:        true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var (
				got    *Event
				gotErr error
			)
			srv := testutil.NewServer(t, http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) {
					got, gotErr = svc.ParseNotification(tt.eventType, w, r)
					if gotErr != nil {
						if !tt.wantErr {
							t.Errorf("ParseNotification() failed: %v", gotErr)
						}
						return
					}
				}))
			body := []byte(tt.payload.Encode())
			resp, err := testClient().Do(context.Background(), jsonReq(srv.URL+"/notification", tt.method, tt.contentType, true, body), "")
			if err != nil {
				t.Fatalf("ParseNotification() = %v", err)
			}

			if resp.StatusCode != tt.wantStatusCode {
				t.Fatalf("ParseNotification() want method %d, got = %d", tt.wantStatusCode, resp.StatusCode)
			}

			// Assert Go processing error
			if (gotErr != nil) != tt.wantErr {
				t.Fatal("ParseNotification() succeeded unexpectedly")
			}
			// TODO: update the condition below to compare got with tt.want.
			if !reflect.DeepEqual(got, tt.wantType) {
				t.Errorf("ParseNotification() = %v, want %v", got, tt.wantType)
			}
		})
	}
}
