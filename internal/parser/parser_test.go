package parser

import (
	"testing"
)

func TestParseCurl(t *testing.T) {
	tests := []struct {
		name        string
		curlCmd     string
		wantURL     string
		wantHeaders map[string]string
		wantErr     bool
	}{
		{
			name: "basic curl with headers",
			curlCmd: `curl --location 'https://internal-gateway.storicarddev.com/v1/test' \
--header 'x-stori-authorization: platform#white-label' \
--header 'x-request-id: 0' \
--header 'Authorization: Bearer token123'`,
			wantURL: "https://internal-gateway.storicarddev.com/v1/test",
			wantHeaders: map[string]string{
				"x-stori-authorization": "platform#white-label",
				"x-request-id":          "0",
				"Authorization":         "Bearer token123",
			},
			wantErr: false,
		},
		{
			name: "curl with quoted headers",
			curlCmd: `curl --location "https://internal-gateway.storicarddev.com/v1/test" \
--header "x-stori-authorization: platform#white-label" \
--header "x-request-id: 0" \
--header "Authorization: Bearer token123"`,
			wantURL: "https://internal-gateway.storicarddev.com/v1/test",
			wantHeaders: map[string]string{
				"x-stori-authorization": "platform#white-label",
				"x-request-id":          "0",
				"Authorization":         "Bearer token123",
			},
			wantErr: false,
		},
		{
			name: "curl with short flags",
			curlCmd: `curl -L 'https://internal-gateway.storicarddev.com/v1/test' \
-H 'x-stori-authorization: platform#white-label' \
-H 'x-request-id: 0' \
-H 'Authorization: Bearer token123'`,
			wantURL: "https://internal-gateway.storicarddev.com/v1/test",
			wantHeaders: map[string]string{
				"x-stori-authorization": "platform#white-label",
				"x-request-id":          "0",
				"Authorization":         "Bearer token123",
			},
			wantErr: false,
		},
		{
			name:        "invalid curl command",
			curlCmd:     "invalid curl command",
			wantURL:     "",
			wantHeaders: map[string]string{},
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCurl(tt.curlCmd)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseCurl() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}

			if got.URL != tt.wantURL {
				t.Errorf("ParseCurl() URL = %v, want %v", got.URL, tt.wantURL)
			}

			if len(got.Headers) != len(tt.wantHeaders) {
				t.Errorf("ParseCurl() headers count = %v, want %v", len(got.Headers), len(tt.wantHeaders))
			}

			for key, wantValue := range tt.wantHeaders {
				if gotValue, ok := got.Headers[key]; !ok {
					t.Errorf("ParseCurl() missing header %v", key)
				} else if gotValue != wantValue {
					t.Errorf("ParseCurl() header %v = %v, want %v", key, gotValue, wantValue)
				}
			}
		})
	}
}
