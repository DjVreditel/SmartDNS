package system

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows/svc"

	"smartdns-client/core"
)

type service struct{}

func RunService() error {
	if err := os.MkdirAll(DataDir(), 0o700); err != nil {
		return err
	}
	path := filepath.Join(DataDir(), "service.log")
	if info, err := os.Stat(path); err == nil && info.Size() > 1<<20 {
		os.Rename(path, path+".old")
	}
	if file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600); err == nil {
		defer file.Close()
		slog.SetDefault(slog.New(slog.NewTextHandler(file, nil)))
	}
	return svc.Run(ServiceName, service{})
}

func (service) Execute(_ []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	keeper, err := startKeeper(ctx)
	if err != nil {
		slog.Error("start", "err", err)
		return true, 1
	}
	const accepts = svc.AcceptStop | svc.AcceptShutdown | svc.AcceptPreShutdown
	status <- svc.Status{State: svc.Running, Accepts: accepts}
	slog.Info("running")
	for {
		select {
		case <-keeper.changed:
			keeper.apply()
		case <-time.After(10 * time.Second):
			keeper.apply()
		case r := <-requests:
			switch r.Cmd {
			case svc.Interrogate:
				status <- r.CurrentStatus
			case svc.Stop:
				status <- svc.Status{State: svc.StopPending}
				keeper.restore()
				slog.Info("stopped")
				return false, 0
			case svc.Shutdown, svc.PreShutdown:
				return false, 0
			}
		}
	}
}

type keeper struct {
	ctx      context.Context
	engine   *core.Engine
	firewall Firewall
	changed  chan struct{}
	listener string
	last     core.Policy
}

func startKeeper(ctx context.Context) (*keeper, error) {
	k := &keeper{ctx: ctx, changed: make(chan struct{}, 1)}
	resolver := &Resolver{}
	programs := &programs{}
	journal := newFileLog(programs)
	var err error
	k.engine, err = core.NewEngine(DataDir(), core.Network{Direct: resolver.Ask, Owned: resolver.Owned, Via: resolver.Via}, nil, func() {
		select {
		case k.changed <- struct{}{}:
		default:
		}
	}, journal.add)
	if err != nil {
		return nil, err
	}
	go journal.run(ctx, func() core.LogLevel { return k.engine.Settings().FileLog })
	go programs.run(ctx, k.engine.SetProgram)
	if err := serveAPI(ctx, k.engine, resolver); err != nil {
		return nil, err
	}
	go k.engine.Run(ctx)
	go watchNetwork(ctx, func() {
		resolver.forget()
		k.engine.NetworkChanged()
	})
	k.apply()
	return k, nil
}

func (k *keeper) listen() {
	addr, err := core.Serve(k.ctx, k.engine, "53")
	if err == nil {
		k.listener, _, err = net.SplitHostPort(addr)
	}
	if err != nil {
		slog.Error("listen", "err", err)
		k.engine.SetProblem(err.Error())
	}
}

func (k *keeper) apply() {
	if k.listener == "" {
		k.listen()
	}
	p := k.engine.Policy()
	capture := p.Active && k.listener != ""
	err := k.firewall.Apply(p)
	if capture {
		err = errors.Join(err, Capture(k.listener))
	} else {
		err = errors.Join(err, Release())
	}
	if p != k.last {
		slog.Info("policy", "active", p.Active, "mode", p.Mode, "healthy", p.Healthy)
		FlushDNS()
		k.last = p
	}
	switch {
	case err != nil:
		slog.Error("apply", "err", err)
		k.engine.SetProblem(fmt.Sprintf("Windows не применила настройки: %v", err))
	case k.listener != "":
		k.engine.SetProblem("")
	}
}

func (k *keeper) restore() {
	if err := errors.Join(Release(), k.firewall.Clear()); err != nil {
		slog.Error("restore", "err", err)
	}
}

func Restore() error {
	return errors.Join(Release(), (&Firewall{}).Clear())
}
