package inventory

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetch(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		valid      bool
	}{
		{"success", `{"info":{"success":1,"resultcount":2},"results":{"nodes":[{"id":2,"hostname":"z"},{"id":1,"hostname":"a","extra":"ok"}]}}`, true},
		{"missing list", `{"info":{"success":1,"resultcount":0}}`, false},
		{"error envelope", `{"info":{"success":0,"errormessage":"unavailable"}}`, false},
		{"partial list", `{"info":{"success":1,"resultcount":10},"results":{"nodes":[]}}`, false},
		{"duplicate", `{"info":{"success":1,"resultcount":2},"results":{"nodes":[{"id":1,"hostname":"a"},{"id":1,"hostname":"b"}]}}`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, tc.body) }))
			defer srv.Close()
			s, err := Fetch(t.Context(), srv.Client(), srv.URL)
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.valid && (s.Nodes[0].Text("hostname") != "a" || s.Nodes[0].Text("extra") != "ok") {
				t.Fatal("lost node fields or hostname order")
			}
		})
	}
}
