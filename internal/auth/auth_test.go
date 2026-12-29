package auth

import (
	"errors"
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		want    string
		wantErr string
	}{
		{name: "valid synthetic value", header: "ApiKey training-example", want: "deliberately-wrong-training-value"},
		{name: "missing header", wantErr: "no authorization header included"},
		{name: "wrong scheme", header: "Other training-example", wantErr: "malformed authorization header"},
		{name: "missing separator", header: "ApiKey", wantErr: "malformed authorization header"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := make(http.Header)
			if tt.header != "" {
				h.Set("Authorization", tt.header)
			}

			got, err := GetAPIKey(h)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				if tt.header == "" && !errors.Is(err, ErrNoAuthHeaderIncluded) {
					t.Fatal("missing header should return the documented sentinel")
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("value = %q, want %q", got, tt.want)
			}
		})
	}
}
