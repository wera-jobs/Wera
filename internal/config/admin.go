package config

import (
	"os"
	"strconv"
	"strings"
)

// Admin is how the admin API is exposed and guarded (#365).
type Admin struct {
	// Routes mounts /api/admin. Off on the public instance: the console
	// reaches the LAN instance, or the admin host below.
	Routes bool
	// MFA asks admins for an authenticator code before admin routes.
	MFA bool
	// PublicHost is the admin console's internet address (for example
	// admin.wera-jobs.com). Requests for it must carry a valid Cloudflare
	// Access token for AccessAUD from AccessTeam (for example
	// "wera.cloudflareaccess.com"); without those set, they are refused.
	PublicHost string
	AccessTeam string
	AccessAUD  string
}

// LoadAdmin reads ADMIN_ROUTES and ADMIN_MFA (both on unless "false"),
// ADMIN_PUBLIC_HOST, ADMIN_ACCESS_TEAM and ADMIN_ACCESS_AUD.
func LoadAdmin() Admin {
	on := func(key string) bool {
		v, err := strconv.ParseBool(strings.TrimSpace(os.Getenv(key)))
		return err != nil || v
	}
	return Admin{
		Routes:     on("ADMIN_ROUTES"),
		MFA:        on("ADMIN_MFA"),
		PublicHost: strings.ToLower(strings.TrimSpace(os.Getenv("ADMIN_PUBLIC_HOST"))),
		AccessTeam: strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(os.Getenv("ADMIN_ACCESS_TEAM")), "https://"), "/"),
		AccessAUD:  strings.TrimSpace(os.Getenv("ADMIN_ACCESS_AUD")),
	}
}
