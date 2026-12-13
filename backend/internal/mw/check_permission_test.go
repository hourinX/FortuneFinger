package mw

import (
	"net/http"
	"testing"
)

func TestIsWriteMethod(t *testing.T) {
	tests := []struct {
		method string
		want   bool
	}{
		{method: http.MethodGet, want: false},
		{method: http.MethodHead, want: false},
		{method: http.MethodOptions, want: false},
		{method: http.MethodPost, want: true},
		{method: http.MethodPut, want: true},
		{method: http.MethodPatch, want: true},
		{method: http.MethodDelete, want: true},
	}
	for _, test := range tests {
		if got := isWriteMethod(test.method); got != test.want {
			t.Fatalf("isWriteMethod(%q) = %v, want %v", test.method, got, test.want)
		}
	}
}
