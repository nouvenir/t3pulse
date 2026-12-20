package bridge

import (
	"context"
	"errors"
	"maps"
	"path/filepath"
	"reflect"
	"time"

	"t3pulse/internal/t3"
)

func SessionPath(dir string) string { return filepath.Join(dir, "session.json") }

func watch(parent context.Context, s t3.Session, wake chan<- struct{}) context.CancelFunc {
	ctx, stop := context.WithCancel(parent)
	signal := func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}
	for _, name := range t3.Streams {
		go func() {
			for ctx.Err() == nil {
				err := s.Watch(ctx, name, "", signal)
				signal()
				if errors.Is(err, t3.ErrAuth) {
					return
				}
				select {
				case <-ctx.Done():
					return
				case <-time.After(10 * time.Second):
				}
			}
		}()
	}
	return stop
}

type service struct {
	cfg                  Config
	dir                  string
	session              t3.Session
	state                *State
	publish              Publish
	report               func(string)
	offline, renew, scan time.Time
}

func (v *service) authorize(ctx context.Context, now time.Time) error {
	ttl := v.session.Expires.Sub(now)
	if ttl <= 0 {
		return t3.ErrAuth
	}
	if ttl > t3.RenewWindow {
		v.state.incident("expiry", false, now)
		return nil
	}
	if v.cfg.T3.CLI == "" {
		v.state.incident("expiry", true, now)
		return nil
	}
	if now.Before(v.renew) {
		return nil
	}
	next, err := v.cfg.T3.Renew(ctx, v.session)
	if err != nil {
		if check := v.session.Check(ctx); errors.Is(check, t3.ErrAuth) {
			return t3.ErrAuth
		}
		v.state.incident("expiry", true, now)
		v.renew = now.Add(15 * time.Minute)
		return nil
	}
	if err = next.Save(SessionPath(v.dir)); err != nil {
		return err
	}
	v.session = next
	v.state.incident("expiry", false, now)
	return nil
}

func (v *service) connection(now time.Time, err error) {
	if err == nil {
		v.state.incident("binding", false, now)
		if !v.offline.IsZero() {
			v.report("T3 connection restored")
		}
		v.offline = time.Time{}
		v.state.incident("offline", false, now)
		v.state.incident("auth", false, now)
		return
	}
	if errors.Is(err, t3.ErrAuth) {
		v.state.incident("auth", true, now)
		return
	}
	if errors.Is(err, ErrEnvironment) || errors.Is(err, ErrScratch) {
		v.state.incident("binding", true, now)
		return
	}
	if v.offline.IsZero() {
		v.report("T3 sync failed")
		v.offline = now
	}
	if now.Sub(v.offline) >= time.Minute {
		v.state.incident("offline", true, now)
	}
}

func (v *service) cycle(ctx context.Context, now time.Time) error {
	prev := *v.state
	// Keep the last durable snapshot for write elision on idle polls.
	next := prev
	next.Pending = maps.Clone(prev.Pending)
	next.Seen = maps.Clone(prev.Seen)
	next.Incidents = maps.Clone(prev.Incidents)
	v.state = &next
	err := v.authorize(ctx, now)
	if err != nil && !errors.Is(err, t3.ErrAuth) {
		return err
	}
	var threads snapshot
	if err == nil {
		beforeScan := next
		beforeScan.Pending = maps.Clone(next.Pending)
		beforeScan.Incidents = maps.Clone(next.Incidents)
		scan := !now.Before(v.scan)
		threads, err = v.state.sync(ctx, v.session, v.cfg, now, scan)
		if err != nil {
			next = beforeScan
		}
		if err == nil && next.Strategy == "per-project" && next.Allocation == "reserved" && (v.scan.IsZero() || !maps.Equal(prev.Active, next.Active)) {
			for id := range next.Active {
				if next.Topics[id] == "" {
					v.report("some projects have no reserved topic. Run t3pulse projects")
					break
				}
			}
		}
		if err == nil && scan {
			v.scan = now.Add(time.Minute)
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	v.connection(now, err)
	if !reflect.DeepEqual(&prev, v.state) {
		if e := v.state.Save(v.dir); e != nil {
			return e
		}
	}
	if e := v.state.dispatch(ctx, v.cfg, v.dir, threads, now, v.publish, v.report); e != nil {
		return e
	}
	if errors.Is(err, t3.ErrAuth) || errors.Is(err, ErrEnvironment) || errors.Is(err, ErrScratch) {
		return err
	}
	return nil
}

func Serve(ctx context.Context, c Config, dir string, publish Publish, report func(string)) error {
	lock, err := Lock(dir)
	if err != nil {
		return err
	}
	defer lock.Close()
	session, err := t3.Load(SessionPath(dir), c.T3)
	if err != nil {
		return err
	}
	c, err = c.Bind(session)
	if err != nil {
		return err
	}
	s, err := ReadState(dir, c)
	if err != nil {
		return err
	}
	if err = s.activate(c, dir); err != nil {
		return err
	}
	v := service{cfg: c, dir: dir, session: session, state: s, publish: publish, report: report}
	wake := make(chan struct{}, 1)
	var token string
	var stop context.CancelFunc
	defer func() {
		if stop != nil {
			stop()
		}
	}()
	for ctx.Err() == nil {
		now := time.Now()
		if err = v.cycle(ctx, now); err != nil {
			return err
		}
		if token != v.session.Token {
			if stop != nil {
				stop()
			}
			token = v.session.Token
			stop = watch(ctx, v.session, wake)
		}
		delay := 15 * time.Second
		if v.offline.IsZero() {
			for _, d := range v.state.Pending {
				delay = min(delay, time.Until(d.Due))
			}
			delay = min(delay, time.Until(v.session.Expires), time.Until(v.scan))
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wake:
		case <-time.After(max(delay, 250*time.Millisecond)):
		}
	}
	return ctx.Err()
}
