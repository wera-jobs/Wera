package api

import (
	"net"
	"net/netip"
	"net/url"
	"os"
	"strings"
)

// privateSuffixes are host endings that never name a public web site.
var privateSuffixes = []string{".localhost", ".local", ".internal", ".lan", ".home.arpa", ".intranet", ".corp", ".test", ".invalid"}

// publicJobURL reports whether a job's address is on the public web: an
// http(s) URL whose host is a dotted name or a public IP, on the default
// port. A job added from localhost, a private network or an intranet page
// would otherwise be shared with every user (#422).
//
// WERA_ALLOW_PRIVATE_JOB_URLS=1 lets any http(s) address through, for a test
// server whose job pages are served from 127.0.0.1 (the extension's
// end-to-end tests). Never set it on a server people use.
func publicJobURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil {
		return false
	}
	if os.Getenv("WERA_ALLOW_PRIVATE_JOB_URLS") == "1" {
		return u.Hostname() != ""
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return false
	}
	if p := u.Port(); p != "" && p != "80" && p != "443" {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		return ip.IsGlobalUnicast() && !ip.IsPrivate() && !net.IP(ip.AsSlice()).IsLoopback() &&
			!netip.MustParsePrefix("100.64.0.0/10").Contains(ip)
	}
	if host == "localhost" || !strings.Contains(host, ".") {
		return false
	}
	for _, s := range privateSuffixes {
		if strings.HasSuffix(host, s) {
			return false
		}
	}
	return true
}
