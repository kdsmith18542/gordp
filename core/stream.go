package core

import (
	"bufio"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"sync/atomic"
	"time"

	"github.com/huin/asn1ber"
	"github.com/kdsmith18542/gordp/glog"
)

type Stream struct {
	c net.Conn
	b *bufio.ReadWriter

	r func([]byte) (int, error)
	w func([]byte) (int, error)

	// host is the dial host (without port), used as the TLS ServerName
	// for certificate verification in SwitchSSL.
	host string

	// InsecureSkipVerify disables TLS certificate verification in
	// SwitchSSL. It defaults to false (verify against system roots).
	// Set it only for servers with self-signed certificates whose
	// fingerprint has been confirmed out of band.
	InsecureSkipVerify bool

	closed atomic.Bool
}

// ensureIO lazily initializes the read/write functions. They must not
// depend on Peek having been called first: a Write on a fresh Stream
// previously dereferenced a nil function and panicked.
func (s *Stream) ensureIO() error {
	if !s.IsOpen() {
		return io.ErrClosedPipe
	}
	if s.r == nil {
		s.r = func(b []byte) (int, error) { return s.c.Read(b) }
	}
	if s.w == nil {
		s.w = func(b []byte) (int, error) { return s.c.Write(b) }
	}
	return nil
}

func (s *Stream) Read(b []byte) (n int, err error) {
	if err := s.ensureIO(); err != nil {
		return 0, err
	}
	return s.r(b)
}

func (s *Stream) Write(b []byte) (n int, err error) {
	if err := s.ensureIO(); err != nil {
		return 0, err
	}
	return s.w(b)
}

func (s *Stream) Peek(n int) []byte {
	ThrowError(s.ensureIO())
	if s.b == nil {
		s.b = bufio.NewReadWriter(bufio.NewReader(s.c), bufio.NewWriter(s.c))
		s.r = func(b []byte) (int, error) { return s.b.Read(b) }
		s.w = func(b []byte) (int, error) { return s.b.Write(b) }
	}
	d, err := s.b.Peek(n)
	ThrowError(err)
	return d
}

func (s *Stream) SwitchSSL() {
	config := &tls.Config{
		ServerName:         s.host,
		InsecureSkipVerify: s.InsecureSkipVerify, //nolint:gosec // explicit opt-in only; defaults to verified TLS
		MinVersion:         tls.VersionTLS12,
	}
	tlsConn := tls.Client(s.c, config)
	ThrowError(tlsConn.Handshake())
	s.c = tlsConn
	// The buffered reader/writer (if Peek created one) wraps the plain
	// connection; drop it so subsequent I/O uses the TLS connection.
	s.b = nil
	s.r = func(b []byte) (int, error) { return s.c.Read(b) }
	s.w = func(b []byte) (int, error) { return s.c.Write(b) }
	glog.Debug("switch to SSL ok")
}

func (s *Stream) PubKey() []byte {
	if c, ok := s.c.(*tls.Conn); ok {
		pub := c.ConnectionState().PeerCertificates[0].PublicKey.(*rsa.PublicKey)
		data, err := asn1ber.Marshal(*pub)
		ThrowError(err)
		return data
	}
	Throw(fmt.Errorf("not tls connection"))
	return nil
}

// ChannelBindingToken computes the channel binding token from the TLS certificate
// This implements RFC 5929 Channel Binding for TLS
func (s *Stream) ChannelBindingToken() []byte {
	if c, ok := s.c.(*tls.Conn); ok {
		// Create the channel binding token as specified in RFC 5929
		// For TLS, we use the "tls-server-end-point" channel binding type
		// The token is: SHA256(certificate)
		cert := c.ConnectionState().PeerCertificates[0]

		// Compute SHA256 hash of the certificate
		hash := sha256.Sum256(cert.Raw)
		return hash[:]
	}
	Throw(fmt.Errorf("not tls connection"))
	return nil
}

func (s *Stream) Close() {
	if s == nil {
		return
	}
	s.closed.Store(true)
	if s.c != nil {
		_ = s.c.Close()
	}
}

// IsOpen reports whether the stream has a connection that has not been closed.
func (s *Stream) IsOpen() bool {
	return s != nil && s.c != nil && !s.closed.Load()
}

// GetCurrentTimestamp returns the current timestamp in milliseconds since epoch
func GetCurrentTimestamp() int64 {
	return time.Now().UnixMilli()
}

// NewStreamFromConn wraps an already-established connection, e.g. one end
// of net.Pipe in tests. TLS verification uses host as the ServerName.
func NewStreamFromConn(conn net.Conn, host string) *Stream {
	s := &Stream{c: conn, host: host}
	ThrowError(s.ensureIO())
	return s
}

func NewStream(addr string, tmOut time.Duration) *Stream {
	conn, err := net.DialTimeout("tcp", addr, tmOut)
	ThrowError(err)
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	s := &Stream{c: conn, host: host}
	ThrowError(s.ensureIO())
	return s
}
