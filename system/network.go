package system

import (
	"context"
	"log/slog"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const networkSettles = time.Second

func (r *Resolver) forget() {
	r.mu.Lock()
	r.read = time.Time{}
	r.mu.Unlock()
}

func watchNetwork(ctx context.Context, changed func()) {
	signal := make(chan struct{}, 1)
	tell := syscall.NewCallback(func(_, _, _ uintptr) uintptr {
		select {
		case signal <- struct{}{}:
		default:
		}
		return 0
	})
	var addresses, routes windows.Handle
	if err := windows.NotifyUnicastIpAddressChange(windows.AF_UNSPEC, tell, nil, false, &addresses); err != nil {
		slog.Error("network", "err", err)
		return
	}
	defer windows.CancelMibChangeNotify2(addresses)
	if err := windows.NotifyRouteChange2(windows.AF_UNSPEC, tell, nil, false, &routes); err != nil {
		slog.Error("network", "err", err)
		return
	}
	defer windows.CancelMibChangeNotify2(routes)
	for {
		select {
		case <-ctx.Done():
			return
		case <-signal:
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(networkSettles):
		}
		select {
		case <-signal:
		default:
		}
		changed()
	}
}
