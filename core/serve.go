package core

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/miekg/dns"
)

var listenHosts = []string{"127.0.0.1", "127.0.0.53", "127.0.53.1"}

func Serve(ctx context.Context, e *Engine, port string) (string, error) {
	var last error
	for _, host := range listenHosts {
		addr := net.JoinHostPort(host, port)
		udp, err := net.ListenPacket("udp4", addr)
		if err != nil {
			last = err
			continue
		}
		tcp, err := net.Listen("tcp4", udp.LocalAddr().String())
		if err != nil {
			udp.Close()
			last = err
			continue
		}
		handler := dns.HandlerFunc(func(w dns.ResponseWriter, q *dns.Msg) {
			ctx, cancel := context.WithTimeout(ctx, 9*time.Second)
			defer cancel()
			r := e.Resolve(ctx, q)
			if _, ok := w.RemoteAddr().(*net.UDPAddr); ok {
				size := dns.MinMsgSize
				if opt := q.IsEdns0(); opt != nil {
					size = int(max(opt.UDPSize(), dns.MinMsgSize))
				}
				r.Truncate(size)
			}
			w.WriteMsg(r)
		})
		servers := []*dns.Server{{PacketConn: udp, Handler: handler}, {Listener: tcp, Handler: handler}}
		for _, s := range servers {
			go s.ActivateAndServe()
		}
		go func() {
			<-ctx.Done()
			for _, s := range servers {
				s.Shutdown()
			}
		}()
		return udp.LocalAddr().String(), nil
	}
	return "", errors.Join(errors.New("Порт 53 занят другой программой"), last)
}
