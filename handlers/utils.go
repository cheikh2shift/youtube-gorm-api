package handlers

import (
	"net"
	"net/http"
	"strings"
)

// GetClientIP retrieves the client's IP address from an http.Request.
// It first checks for common proxy headers (X-Forwarded-For, X-Real-IP)
// and falls back to the request's RemoteAddr, stripping the port.
func GetClientIP(r *http.Request) string {
	// Check for the X-Forwarded-For header, which is commonly
	// set by proxies and load balancers.
	ip := r.Header.Get("X-Forwarded-For")
	if ip != "" {
		// X-Forwarded-For can contain a comma-separated list of IPs.
		// The client's IP is the first one in the list.
		parts := strings.Split(ip, ",")
		return strings.TrimSpace(parts[0])
	}

	// If not found, check the X-Real-IP header.
	ip = r.Header.Get("X-Real-IP")
	if ip != "" {
		return strings.TrimSpace(ip)
	}

	// As a final fallback, use the RemoteAddr field from the request.
	// This will contain "IP:port" so we need to split it.
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		// If SplitHostPort fails, return the original RemoteAddr.
		// This handles cases where RemoteAddr might not contain a port.
		return r.RemoteAddr
	}

	return ip
}
