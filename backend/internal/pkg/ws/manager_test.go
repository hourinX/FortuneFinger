package ws

import (
	"net/http/httptest"
	"testing"
)

func TestAccessToken(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/ws?key=monitor.snapshot", nil)
	request.Header.Set("Sec-WebSocket-Protocol", AuthProtocol+", access-token")
	token, exists := AccessToken(request)
	if !exists || token != "access-token" {
		t.Fatalf("AccessToken() = %q, %v", token, exists)
	}
}

func TestAccessTokenRejectsInvalidProtocol(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/ws?key=monitor.snapshot", nil)
	request.Header.Set("Sec-WebSocket-Protocol", "access-token")
	if _, exists := AccessToken(request); exists {
		t.Fatal("AccessToken() accepted invalid protocol")
	}
}
