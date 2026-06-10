package rootzone

import (
	"io"

	"codeberg.org/miekg/dns"
)

// Parse parses a DNS root zone file into a flat list of DNS RRs.
//
// root-zone file: https://www.internic.net/domain/root.zone
func Parse(r io.Reader, filename string) ([]dns.RR, error) {
	zp := dns.NewZoneParser(r, "", filename)

	var out []dns.RR

	for {
		rr, ok := zp.Next()
		if !ok {
			break
		}
		out = append(out, rr)
	}

	if err := zp.Err(); err != nil {
		return nil, err
	}

	return out, nil
}
