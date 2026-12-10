// Copyright (c) 2026 arumes31
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package auth

import (
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
)

// defaultTrustedProxies covers loopback and private networks, where a
// reverse proxy or Docker network gateway normally connects from.
const defaultTrustedProxies = "127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"

// defaultCloudflareProxies covers official Cloudflare edge IP ranges (IPv4 & IPv6).
const defaultCloudflareProxies = "173.245.48.0/20,103.21.244.0/22,103.22.200.0/22,103.31.4.0/22,141.101.64.0/18,108.162.192.0/18,190.93.240.0/20,188.114.96.0/20,197.234.240.0/22,198.41.128.0/17,162.158.0.0/15,104.16.0.0/13,104.24.0.0/14,172.64.0.0/13,131.0.72.0/22,2400:cb00::/32,2606:4700::/32,2803:f800::/32,2405:b500::/32,2405:8100::/32,2a06:98c0::/29,2c0f:f248::/32"

// parseTrustedProxies parses a comma-separated list of CIDRs or single IPs.
func parseTrustedProxies(value string) []*net.IPNet {
	if strings.TrimSpace(value) == "" {
		value = defaultTrustedProxies
	}
	var networks []*net.IPNet
	for _, entry := range strings.Split(value, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if ip := net.ParseIP(entry); ip != nil {
			bits := 8 * len(ip)
			if ip4 := ip.To4(); ip4 != nil {
				ip, bits = ip4, 32
			}
			networks = append(networks, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		_, network, err := net.ParseCIDR(entry)
		if err != nil {
			slog.Warn("auth: ignoring invalid TRUSTED_PROXIES entry", "entry", entry)
			continue
		}
		networks = append(networks, network)
	}
	return networks
}

func isTrustedProxy(ip net.IP, trusted []*net.IPNet) bool {
	if ip == nil {
		return false
	}
	for _, network := range trusted {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

// parseHeaderIP returns the canonical form of a header IP, or "" if invalid.
func parseHeaderIP(value string) string {
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil {
		return ""
	}
	return ip.String()
}

// forwardedClientIP walks X-Forwarded-For from the right and returns the first
// hop that is not a trusted proxy. Entries left of it are client-controlled.
func forwardedClientIP(xff string, trusted []*net.IPNet) string {
	for {
		i := strings.LastIndexByte(xff, ',')
		var hop string
		if i == -1 {
			hop = xff
		} else {
			hop = xff[i+1:]
		}

		ip := net.ParseIP(strings.TrimSpace(hop))
		if ip == nil {
			return ""
		}
		if !isTrustedProxy(ip, trusted) || i == -1 {
			return ip.String()
		}
		xff = xff[:i]
	}
}

// ProxyMiddleware handles reverse proxy and Cloudflare headers to extract the real client IP.
// Controllable via TRUST_PROXY, TRUSTED_PROXIES and TRUST_CLOUDFLARE environment variables.
func ProxyMiddleware(next http.Handler) http.Handler {
	// Security: Fail-secure default. Only trust proxy headers if explicitly enabled.
	trustProxy := os.Getenv("TRUST_PROXY") == "true"
	trustCF := os.Getenv("TRUST_CLOUDFLARE") == "true"
	trusted := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	cfEnv := strings.TrimSpace(os.Getenv("CLOUDFLARE_PROXIES"))
	var cfProxies []*net.IPNet
	if cfEnv != "" {
		cfProxies = parseTrustedProxies(cfEnv)
	}
	if len(cfProxies) == 0 {
		cfProxies = parseTrustedProxies(defaultCloudflareProxies)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var realIP string
		peerIP := net.ParseIP(clientIP(r))

		// Cloudflare forwarding headers are only honoured from verified Cloudflare
		// edge CIDRs or approved trusted proxy peers; otherwise an untrusted caller
		// could spoof CF-Connecting-IP and pick their own rate-limit identity.
		if trustCF && (isTrustedProxy(peerIP, cfProxies) || isTrustedProxy(peerIP, trusted)) {
			realIP = parseHeaderIP(r.Header.Get("CF-Connecting-IP"))
		}

		// Forwarding headers are only honoured from a trusted proxy peer;
		// otherwise any client could pick its own rate-limit bucket.
		//
		// Deployment note: r.Header.Get returns only the FIRST X-Forwarded-For
		// header value. This is safe only because the trusted proxy is expected
		// to collapse the hop chain into a single X-Forwarded-For header (nginx,
		// Traefik, Cloudflare and Caddy all do). Configure the proxy to overwrite
		// / consolidate the header; do not let it pass through multiple client
		// X-Forwarded-For headers, or a spoofed earlier header could be trusted.
		if realIP == "" && trustProxy && isTrustedProxy(peerIP, trusted) {
			if xff := strings.Join(r.Header.Values("X-Forwarded-For"), ","); xff != "" {
				realIP = forwardedClientIP(xff, trusted)
			} else {
				realIP = parseHeaderIP(r.Header.Get("X-Real-IP"))
			}
		}

		// If we found a real IP, we update r.RemoteAddr
		// Note: RemoteAddr usually contains the port, but we'll store the IP here for simplicity
		// as many internal logs/checks only look at this field.
		if realIP != "" {
			r.RemoteAddr = realIP
		}

		next.ServeHTTP(w, r)
	})
}
