package core

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"sync"
	"time"

	"github.com/ameshkov/dnscrypt/v2"
	"github.com/ameshkov/dnscrypt/v2/xsecretbox"
	"github.com/miekg/dns"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/nacl/box"
	"golang.org/x/crypto/nacl/secretbox"
)

type crypt struct {
	*target
	prefix    []byte
	key       []byte
	provider  string
	noPadding bool

	mu      sync.Mutex
	session *session
}

type session struct {
	cert   *dnscrypt.Cert
	public [32]byte
	shared [32]byte
	until  time.Time
}

func relayPrefix(ip, port string) ([]byte, error) {
	addr, err := netip.ParseAddrPort(net.JoinHostPort(ip, port))
	if err != nil {
		return nil, err
	}
	full := addr.Addr().As16()
	prefix := append([]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0, 0}, full[:]...)
	return binary.BigEndian.AppendUint16(prefix, addr.Port()), nil
}

func openCrypt(t *target, s Server, relay *Server) (Upstream, error) {
	key, err := keyBytes(s.PublicKey)
	if err != nil {
		return nil, err
	}
	c := &crypt{target: t, key: key, provider: dns.Fqdn(s.Provider), noPadding: s.NoPadding}
	if relay == nil {
		return c, nil
	}
	if c.prefix, err = relayPrefix(t.ip, t.port); err != nil {
		return nil, err
	}
	ip, port, err := splitAddress(relay.Address, relay.defaultPort())
	if err != nil {
		return nil, err
	}
	t.ip, t.port = ip, port
	return c, nil
}

func (c *crypt) send(ctx context.Context, network string, body []byte) ([]byte, error) {
	conn, err := c.dial(ctx, network)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	limit := time.Now().Add(1500 * time.Millisecond)
	if network == "tcp" {
		limit = limit.Add(1500 * time.Millisecond)
	}
	if deadline, ok := ctx.Deadline(); ok && deadline.Before(limit) {
		limit = deadline
	}
	conn.SetDeadline(limit)
	packet := append(append([]byte{}, c.prefix...), body...)
	if network == "tcp" {
		packet = append(binary.BigEndian.AppendUint16(nil, uint16(len(packet))), packet...)
	}
	if _, err := conn.Write(packet); err != nil {
		return nil, err
	}
	if network == "tcp" {
		return readFrame(conn)
	}
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	return buf[:n], err
}

func (c *crypt) open(ctx context.Context) (*session, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.session != nil && time.Now().Before(c.session.until) {
		return c.session, nil
	}
	q := new(dns.Msg).SetQuestion(c.provider, dns.TypeTXT)
	q.SetEdns0(4096, false)
	body, err := q.Pack()
	if err != nil {
		return nil, err
	}
	var best *dnscrypt.Cert
	for _, network := range []string{"udp", "udp", "tcp"} {
		var data []byte
		if data, err = c.send(ctx, network, body); err != nil {
			continue
		}
		r := new(dns.Msg)
		if err = r.Unpack(data); err != nil {
			continue
		}
		if best = c.newest(r); best != nil || !r.Truncated {
			break
		}
	}
	if best == nil {
		return nil, errors.Join(errors.New("Сервер DNSCrypt не показал верный сертификат"), err)
	}
	s := &session{cert: best, until: time.Now().Add(time.Hour)}
	if end := time.Unix(int64(best.NotAfter), 0); end.Before(s.until) {
		s.until = end
	}
	var secret [32]byte
	rand.Read(secret[:])
	curve25519.ScalarBaseMult(&s.public, &secret)
	if best.EsVersion == dnscrypt.XChacha20Poly1305 {
		if s.shared, err = xsecretbox.SharedKey(secret, best.ResolverPk); err != nil {
			return nil, err
		}
	} else {
		box.Precompute(&s.shared, &best.ResolverPk, &secret)
	}
	c.session = s
	return s, nil
}

func (c *crypt) newest(r *dns.Msg) *dnscrypt.Cert {
	var best *dnscrypt.Cert
	for _, rr := range r.Answer {
		txt, ok := rr.(*dns.TXT)
		if !ok {
			continue
		}
		cert := &dnscrypt.Cert{}
		if cert.Deserialize(txtBytes(txt)) != nil || !cert.VerifyDate() || !cert.VerifySignature(c.key) {
			continue
		}
		if best == nil || cert.Serial > best.Serial || (cert.Serial == best.Serial && cert.EsVersion > best.EsVersion) {
			best = cert
		}
	}
	return best
}

func txtBytes(txt *dns.TXT) []byte {
	buf := make([]byte, dns.Len(txt)+1)
	end, err := dns.PackRR(txt, buf, 0, nil, false)
	if err != nil {
		return nil
	}
	_, start, err := dns.UnpackDomainName(buf, 0)
	if err != nil {
		return nil
	}
	var out []byte
	for i := start + 10; i < end; i += int(buf[i]) + 1 {
		out = append(out, buf[i+1:i+1+int(buf[i])]...)
	}
	return out
}

func (c *crypt) seal(s *session, packet []byte) []byte {
	var nonce [24]byte
	rand.Read(nonce[:12])
	out := append(append(append([]byte{}, s.cert.ClientMagic[:]...), s.public[:]...), nonce[:12]...)
	size := len(packet) + 1
	if !c.noPadding {
		size = max(256, (size+63)/64*64)
	}
	padded := make([]byte, size)
	copy(padded, packet)
	padded[len(packet)] = 0x80
	if s.cert.EsVersion == dnscrypt.XChacha20Poly1305 {
		return xsecretbox.Seal(out, nonce[:], padded, s.shared[:])
	}
	return secretbox.Seal(out, padded, &nonce, &s.shared)
}

func (c *crypt) Ask(ctx context.Context, q *dns.Msg) (*dns.Msg, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*askTime)
	defer cancel()
	s, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	body, err := q.Pack()
	if err != nil {
		return nil, err
	}
	for _, network := range []string{"udp", "udp", "tcp"} {
		sealed := c.seal(s, body)
		var data []byte
		if data, err = c.send(ctx, network, sealed); err != nil {
			continue
		}
		answer := dnscrypt.EncryptedResponse{EsVersion: s.cert.EsVersion}
		var packet []byte
		if packet, err = answer.Decrypt(data, s.shared); err != nil {
			continue
		}
		if string(answer.Nonce[:12]) != string(sealed[40:52]) {
			err = errors.New("unexpected DNSCrypt nonce")
			continue
		}
		r := new(dns.Msg)
		if err = r.Unpack(packet); err != nil {
			continue
		}
		if r.Truncated && network == "udp" {
			err = errors.New("truncated")
			if data, err = c.send(ctx, "tcp", c.seal(s, body)); err == nil {
				if packet, err = answer.Decrypt(data, s.shared); err == nil {
					r = new(dns.Msg)
					err = r.Unpack(packet)
				}
			}
			if err != nil {
				return nil, err
			}
		}
		r.Id = q.Id
		return r, nil
	}
	c.mu.Lock()
	c.session = nil
	c.mu.Unlock()
	return nil, err
}

func (*crypt) Close() {}

func measureRelay(ctx context.Context, s Server, path Path) (time.Duration, error) {
	probe, err := FromStamp(relayProbe)
	if err != nil {
		return 0, err
	}
	probe.Name = "probe"
	u, err := Open(probe, &s, path)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 2*askTime)
	defer cancel()
	_, err = u.(*crypt).open(ctx)
	return time.Since(start), err
}

const relayProbe = "sdns://AQMAAAAAAAAAETk0LjE0MC4xNC4xNDo1NDQzINErR_JS3PLCu_iZEIbq95zkSV2LFsigxDIuUso_OQhzIjIuZG5zY3J5cHQuZGVmYXVsdC5uczEuYWRndWFyZC5jb20"
