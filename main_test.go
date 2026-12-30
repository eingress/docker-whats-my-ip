package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	const (
		missing = "no Cf-Connecting-Ip header\n"
		invalid = "invalid Cf-Connecting-Ip header\n"
	)
	tests := []struct {
		name, method, path, header string
		wantStatus                 int
		wantBody                   string
	}{
		{"IPv4", http.MethodGet, "/", "203.0.113.42", http.StatusOK, "203.0.113.42\n"},
		{"IPv6", http.MethodGet, "/", "2001:db8::1", http.StatusOK, "2001:db8::1\n"},
		{"IPv6 canonicalised", http.MethodGet, "/", "2001:0DB8:0:0:0:0:0:1", http.StatusOK, "2001:db8::1\n"},
		{"any path", http.MethodGet, "/anything", "203.0.113.42", http.StatusOK, "203.0.113.42\n"},
		{"missing header", http.MethodGet, "/", "", http.StatusBadRequest, missing},
		{"garbage", http.MethodGet, "/", "<script>", http.StatusBadRequest, invalid},
		{"address list", http.MethodGet, "/", "203.0.113.42, 203.0.113.43", http.StatusBadRequest, invalid},
		{"zoned IPv6", http.MethodGet, "/", "fe80::1%eth0", http.StatusBadRequest, invalid},
		{"HEAD", http.MethodHead, "/", "203.0.113.42", http.StatusOK, "203.0.113.42\n"}, // net/http drops the body on the wire
		{"POST", http.MethodPost, "/", "203.0.113.42", http.StatusMethodNotAllowed, "Method Not Allowed\n"},
		{"health", http.MethodGet, "/health", "", http.StatusOK, ""},
	}
	handler := newHandler()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			if tt.header != "" {
				req.Header.Set("Cf-Connecting-Ip", tt.header)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q", got, tt.wantBody)
			}
			if got := rec.Result().Header.Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}
		})
	}
}

func TestParsePort(t *testing.T) {
	tests := []struct {
		value, want string
		wantErr     bool
	}{
		{"", "10101", false},
		{"8080", "8080", false},
		{"65535", "65535", false},
		{"0", "", true},
		{"65536", "", true},
		{"-1", "", true},
		{"abc", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			got, err := parsePort(tt.value)
			if got != tt.want || (err != nil) != tt.wantErr {
				t.Errorf("parsePort(%q) = %q, %v; want %q, error %t", tt.value, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
