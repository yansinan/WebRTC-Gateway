package agent

import "net/netip"

// Tailscale assigns IPv4 addresses from 100.64.0.0/10 and IPv6 addresses from
// fd7a:115c:a1e0::/48. Used by the optional owner_tailnet_only policy to keep
// owner (password) authentication inside the tailnet.
var tailscalePeerPrefixes = []netip.Prefix{
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("fd7a:115c:a1e0::/48"),
}

func isTailscalePeerIP(raw string) bool {
	addr, err := netip.ParseAddr(normalizeClientIP(raw))
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, p := range tailscalePeerPrefixes {
		if p.Contains(addr) {
			return true
		}
	}
	return false
}
