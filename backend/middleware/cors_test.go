package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/config"
	"github.com/stretchr/testify/require"
)

func TestCORSAllowsConfiguredOriginAndPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS(config.CORSConfig{AllowedOrigins: []string{"https://app.assetforge.example", "*"}}))
	r.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Preflight for allowed origin
	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	req.Header.Set("Origin", "https://app.assetforge.example")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNoContent, rec.Code)
	require.Equal(t, "https://app.assetforge.example", rec.Header().Get("Access-Control-Allow-Origin"))
	require.Equal(t, "true", rec.Header().Get("Access-Control-Allow-Credentials"))
	require.Contains(t, rec.Header().Get("Access-Control-Allow-Methods"), "PATCH")
	require.Contains(t, rec.Header().Get("Access-Control-Allow-Headers"), "Authorization")

	// Disallowed origin must not receive ACAO header and preflight is rejected
	badReq := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	badReq.Header.Set("Origin", "https://evil.example")
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)

	require.Equal(t, http.StatusForbidden, badRec.Code)
	require.Empty(t, badRec.Header().Get("Access-Control-Allow-Origin"))
}
