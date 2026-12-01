package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTrustedProxyClientIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := ConfigureTrustedProxies(router); err != nil {
		t.Fatal(err)
	}
	router.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	for _, tc := range []struct{ name, remote, forwarded, real, want string }{
		{"nginx IPv4", "127.0.0.1:2485", "198.51.100.7", "198.51.100.7", "198.51.100.7"},
		{"nginx IPv6", "[::1]:2485", "198.51.100.7", "", "198.51.100.7"},
		{"real IP fallback", "127.0.0.1:2485", "", "198.51.100.8", "198.51.100.8"},
		{"untrusted proxy", "203.0.113.9:1234", "198.51.100.7", "198.51.100.7", "203.0.113.9"},
		{"spoofed forwarded prefix", "127.0.0.1:2485", "1.2.3.4, 198.51.100.7", "", "198.51.100.7"},
		{"direct request", "198.51.100.10:1234", "", "", "198.51.100.10"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/ip", nil)
			req.RemoteAddr = tc.remote
			req.Header.Set("X-Forwarded-For", tc.forwarded)
			req.Header.Set("X-Real-IP", tc.real)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if response.Body.String() != tc.want {
				t.Fatalf("got %s, want %s", response.Body.String(), tc.want)
			}
		})
	}
}
