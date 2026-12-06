package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEquityEndpoint(t *testing.T) {
	srv := httptest.NewServer(newMux(2000))
	defer srv.Close()

	tests := []struct {
		name, method, body string
		want               int
	}{
		{"valid flop", http.MethodPost, `{"Hand1":"AsKd","Hand2":"QhQc","Board":"AhKsTc"}`, http.StatusOK},
		{"valid preflop", http.MethodPost, `{"Hand1":"AsKd","Hand2":"QhQc"}`, http.StatusOK},
		{"odd length", http.MethodPost, `{"Hand1":"AsK","Hand2":"QhQc"}`, http.StatusBadRequest},
		{"bad card", http.MethodPost, `{"Hand1":"AsKx","Hand2":"QhQc"}`, http.StatusBadRequest},
		{"duplicate card", http.MethodPost, `{"Hand1":"AsKd","Hand2":"AsQc"}`, http.StatusBadRequest},
		{"empty", http.MethodPost, `{}`, http.StatusBadRequest},
		{"not json", http.MethodPost, `hello`, http.StatusBadRequest},
		{"too large", http.MethodPost, `{"Hand1":"` + strings.Repeat("A", 5000) + `"}`, http.StatusRequestEntityTooLarge},
		{"wrong method", http.MethodGet, ``, http.StatusMethodNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, srv.URL+"/equity", strings.NewReader(tc.body))
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			if resp.StatusCode != tc.want {
				t.Fatalf("status = %d, want %d", resp.StatusCode, tc.want)
			}
			if tc.want == http.StatusOK {
				var r result
				if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
					t.Fatal(err)
				}
				if r.N != 2000 || r.Win+r.Lose+r.Draw != r.N || r.Equity <= 0 || r.Equity >= 1 {
					t.Fatalf("unexpected result %+v", r)
				}
			}
		})
	}
}
