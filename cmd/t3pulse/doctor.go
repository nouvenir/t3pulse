package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"t3pulse/internal/bridge"
	"t3pulse/internal/t3"
)

var errReported = errors.New("diagnostic failed")

type diagnostics struct {
	Version int    `json:"version"`
	Failure string `json:"failure"`
	Config  string `json:"config"`
	Expires string `json:"sessionExpires"`
	Routing string `json:"routing"`
	T3      string `json:"t3"`
	Ntfy    string `json:"ntfy"`
	Publish string `json:"publish"`
	Phone   string `json:"phone"`
}

func (d diagnostics) report(out io.Writer, err error) error {
	if err == nil {
		d.Failure = ""
	}
	if e := json.NewEncoder(out).Encode(d); e != nil {
		return e
	}
	if err != nil {
		return errReported
	}
	return nil
}

func (d *diagnostics) load(c bridge.Config, dir string) (t3.Session, *bridge.State, error) {
	d.Config, d.Failure = "ok", "session"
	session, err := t3.Load(bridge.SessionPath(dir), c.T3)
	if err != nil {
		return session, nil, errors.New("cannot load session, check permissions or run t3pulse login")
	}
	c, err = c.Bind(session)
	if err != nil {
		return session, nil, err
	}
	d.Expires = session.Expires.UTC().Format(time.RFC3339)
	d.Failure = "state"
	state, err := bridge.ReadState(dir, c)
	if err != nil {
		return session, nil, err
	}
	d.Routing = "current"
	if state.RoutingPending(c) {
		d.Routing = "pending"
	}
	return session, state, nil
}

func (d *diagnostics) check(ctx context.Context, out io.Writer, session t3.Session, publisher *bridge.Publisher, strategy string) error {
	d.T3, d.Failure = "failed", "t3"
	if err := session.Check(ctx); err != nil {
		return err
	}
	fmt.Fprintln(out, "T3 read-only access and streams available.")
	fmt.Fprintln(out, "Session expires", d.Expires)
	d.T3, d.Ntfy, d.Failure = "ok", "failed", "ntfy"
	if err := publisher.Health(ctx); err != nil {
		return err
	}
	d.Ntfy = "ok"
	fmt.Fprintln(out, "ntfy health check passed.\nPhone delivery unverified.")
	if d.Routing == "pending" {
		fmt.Fprintln(out, "Routing changes pending.\nRestart forwarding before listing or\ntesting topics.")
	} else if strategy == "single" {
		fmt.Fprintln(out, "Publish permission unchecked.\nRun t3pulse test.")
	} else {
		fmt.Fprintln(out, "Publish permission unchecked.\nRun t3pulse test TOPIC.")
	}
	return nil
}

func directoryAdvice(out io.Writer, c bridge.Config) {
	if !c.Routing.Directory {
		return
	}
	if c.SubscriptionURL() == "" {
		fmt.Fprintln(out, "Warning: Android directory disabled.\nSet ntfy.subscriptionUrl to the HTTPS\norigin your phones use for ntfy.")
	} else {
		fmt.Fprintln(out, "Protect both project directories,\nincluding the Android directory.")
	}
}

func reportDirectory(out io.Writer, c bridge.Config) {
	if !c.Routing.Directory {
		fmt.Fprintln(out, "Project directories disabled.")
		return
	}
	fmt.Fprintln(out, "Publish URL:", c.Ntfy.URL)
	origin := c.SubscriptionURL()
	if origin == "" {
		fmt.Fprintln(out, "Subscription URL: unavailable")
		directoryAdvice(out, c)
		return
	}
	source := "inherited"
	if c.Ntfy.SubscriptionURL != "" {
		source = "explicit"
	}
	fmt.Fprintf(out, "Subscription URL: %s (%s)\nAndroid directory enabled.\n", origin, source)
}
