package dns

import (
	"context"
	"net/netip"

	"codeberg.org/miekg/dns"
)

type Server interface {
	Answer(ctx context.Context, msg *dns.Msg) (*dns.Msg, error)
}

type Forwarder interface {
	Forward(ctx context.Context, msg *dns.Msg) (*dns.Msg, error)
}

type IPLookup interface {
	LookupIP(ctx context.Context, domain string) ([]netip.Addr, error)
}

var internalUpstream IPLookup

func LookupIP(ctx context.Context, domain string) ([]netip.Addr, error) {
	return internalUpstream.LookupIP(ctx, domain)
}
