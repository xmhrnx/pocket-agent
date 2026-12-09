package tools

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"time"
)

// fetchClient reads pages for models. Its redirects, like the first
// request, may only lead to public addresses.
var fetchClient = &http.Client{
	Timeout: 25 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many redirects")
		}
		return publicHost(req.Context(), req.URL.Hostname())
	},
}

// publicHost refuses hosts on the device or its network - loopback,
// private, link-local (cloud metadata) and shared addresses. A page a
// model reads could otherwise lead it to fetch a router's or a local
// service's pages, whose contents then go to the model's provider.
func publicHost(ctx context.Context, host string) error {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	for _, ip := range ips {
		ip = ip.Unmap()
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
			ip.IsUnspecified() || ip.IsMulticast() || cgnat.Contains(ip) {
			return fmt.Errorf("%s is on this device or its local network, which web pages can't be read from", host)
		}
	}
	return nil
}

// cgnat is the shared address space carriers and VPNs use (RFC 6598).
var cgnat = netip.MustParsePrefix("100.64.0.0/10")

const userAgent = "Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Mobile Safari/537.36 PocketAgent/1.0"
