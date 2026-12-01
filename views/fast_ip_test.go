package views

import (
	"DDNSServer/db"
	"DDNSServer/models"
	"DDNSServer/utils"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestFastEndpointsRejectInvalidClientIPBeforeDatabaseAccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if err := utils.ConfigureTrustedProxies(router); err != nil {
		t.Fatal(err)
	}
	router.POST("/fast/ip2a", IpToDomainRecord)
	router.PUT("/fast/record", UpdateForToken)
	previous := db.DB
	db.DB = nil
	t.Cleanup(func() { db.DB = previous })
	for _, ip := range []string{"127.0.0.1", "127.0.0.2", "0.0.0.0", "224.0.0.1", "169.254.1.2", "::1", "2001:db8::1", "invalid"} {
		for _, endpoint := range []struct{ method, path string }{{http.MethodPost, "/fast/ip2a"}, {http.MethodPut, "/fast/record"}} {
			req := httptest.NewRequest(endpoint.method, endpoint.path, strings.NewReader(`{"token":"test-token"}`))
			req.Header.Set("Content-Type", "application/json")
			req.RemoteAddr = "127.0.0.1:2485"
			req.Header.Set("X-Forwarded-For", ip)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("%s %s: status %d", endpoint.path, ip, response.Code)
			}
		}
	}
}

func TestFastUpdateUsesForwardedClientIP(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.AutoMigrate(&models.FastDDNSRecord{}); err != nil {
		t.Fatal(err)
	}
	previous := db.DB
	db.DB = database
	t.Cleanup(func() { db.DB = previous; sqlDB, _ := database.DB(); sqlDB.Close() })
	row := models.FastDDNSRecord{DNSAccountName: "test", ProviderDomainID: "zone", DomainName: "example.com", ProviderRecordID: "record", RecordName: "host", RecordType: "A", RecordContent: "198.51.100.7", TokenHash: db.FastTokenHash("test-token"), TokenEncrypted: "unused"}
	if err := database.Create(&row).Error; err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	if err := utils.ConfigureTrustedProxies(router); err != nil {
		t.Fatal(err)
	}
	router.PUT("/fast/record", UpdateForToken)
	req := httptest.NewRequest(http.MethodPut, "/fast/record", strings.NewReader(`{"token":"test-token"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	req.Header.Set("X-Real-IP", "198.51.100.7")
	req.RemoteAddr = "127.0.0.1:2485"
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"recordContent":"198.51.100.7"`) {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}
