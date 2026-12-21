package config

import (
	"os"
	"strings"
)

// SecurityHeadersConfig controls browser security headers.
type SecurityHeadersConfig struct {
	ContentSecurityPolicy string
	HSTSMaxAge            string
}

// CORSConfig controls allowed cross-origin frontend origins.
type CORSConfig struct {
	AllowedOrigins []string
}

func LoadSecurityHeadersConfig() SecurityHeadersConfig {
	csp := os.Getenv("CONTENT_SECURITY_POLICY")
	if csp == "" {
		csp = "default-src 'self'; base-uri 'self'; object-src 'none'; frame-ancestors 'none'; form-action 'self'"
	}
	maxAge := os.Getenv("HSTS_MAX_AGE")
	if maxAge == "" {
		maxAge = "31536000"
	}
	return SecurityHeadersConfig{ContentSecurityPolicy: csp, HSTSMaxAge: maxAge}
}

// LoadCORSConfig loads trusted frontend origins from FRONTEND_URL (comma-separated).
// Wildcard "*" entries are ignored to prevent insecure credentialed CORS.
func LoadCORSConfig() CORSConfig {
	raw := os.Getenv("FRONTEND_URL")
	var origins []string
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(strings.TrimRight(part, "/"))
		if origin == "" || origin == "*" {
			continue
		}
		origins = append(origins, origin)
	}
	if len(origins) == 0 && os.Getenv("GIN_MODE") != "release" {
		origins = []string{"http://localhost:3000"}
	}
	return CORSConfig{AllowedOrigins: origins}
}
