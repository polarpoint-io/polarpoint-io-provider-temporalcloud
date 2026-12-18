package clients

import (
	"testing"
)

func TestProviderConfiguration(t *testing.T) {
	cases := map[string]struct {
		in      string
		want    map[string]any
		wantErr bool
	}{
		"APIKeyOnly": {
			in:   `{"api_key":"k"}`,
			want: map[string]any{"api_key": "k"},
		},
		"AllKeys": {
			in: `{"api_key":"k","endpoint":"saas-api.tmprl.cloud:443","allow_insecure":"true","allowed_account_id":"a1b2c"}`,
			want: map[string]any{
				"api_key":            "k",
				"endpoint":           "saas-api.tmprl.cloud:443",
				"allow_insecure":     true,
				"allowed_account_id": "a1b2c",
			},
		},
		"MissingAPIKey": {
			in:      `{"endpoint":"x"}`,
			wantErr: true,
		},
		"BadAllowInsecure": {
			in:      `{"api_key":"k","allow_insecure":"maybe"}`,
			wantErr: true,
		},
		"NotJSON": {
			in:      `api_key=k`,
			wantErr: true,
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := providerConfiguration([]byte(tc.in))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got %v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
			for k, v := range tc.want {
				if got[k] != v {
					t.Errorf("%s: got %v, want %v", k, got[k], v)
				}
			}
		})
	}
}
