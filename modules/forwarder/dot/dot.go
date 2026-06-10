package dot

import (
	"context"
	"crypto/tls"
	"net"
	"strconv"

	"codeberg.org/miekg/dns"
	kdns "github.com/openkaze/dns"
)

// defaultPort is the default port for DNS-over-TLS.
const DefaultPort = 853

type DoTForwarder struct {
	Addr string
	Port uint16

	TLSConf *tls.Config

	Conn net.Conn
}

// TODO
// port 默认情况需要在配置文件解析时处理
func NewDoTForwarder(addr string, port uint16) kdns.Forwarder {
	dotForwarder := &DoTForwarder{
		Addr: addr,
		Port: port,
		TLSConf: &tls.Config{
			ServerName: addr,
			// Use the default capacity for the LRU cache.  It may be useful to
			// store several caches since the user may be routed to different
			// servers in case there's load balancing on the server-side.
			ClientSessionCache: tls.NewLRUClientSessionCache(0),
			MinVersion:         tls.VersionTLS13,
			// TODO
			// RootCAs:      opts.RootCAs,
			// CipherSuites: opts.CipherSuites,
			//
			// #nosec G402 -- TLS certificate verification could be disabled by
			// configuration.
			// InsecureSkipVerify:    opts.InsecureSkipVerify,
			// VerifyPeerCertificate: opts.VerifyServerCertificate,
			// VerifyConnection:      opts.VerifyConnection,
		},
	}
	return dotForwarder
}

func (dot *DoTForwarder) Forward(ctx context.Context, msg *dns.Msg) (*dns.Msg, error) {
	conn, err := dot.conn(ctx)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (dot *DoTForwarder) conn(ctx context.Context) (*tls.Conn, error) {
	if tlsConn, ok := dot.Conn.(*tls.Conn); ok {
		return tlsConn, nil
	}

	address := net.JoinHostPort(dot.Addr, strconv.Itoa(int(dot.Port)))

	dialer := &net.Dialer{}

	rawConn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}

	tlsConn := tls.Client(rawConn, dot.TLSConf)

	if err := tlsConn.HandshakeContext(ctx); err != nil {
		rawConn.Close()
		return nil, err
	}

	dot.Conn = tlsConn

	return tlsConn, nil
}

var _ kdns.Forwarder = (*DoTForwarder)(nil)
