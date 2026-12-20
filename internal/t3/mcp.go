package t3

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	Version  = "2026-07-28"
	Input    = "thread.needs_input"
	Resolved = "thread.input_resolved"
	Settled  = "thread.run_settled"
)

var Streams = []string{Resolved, Input, Settled}
var idPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_:.-]{0,511}$`)

func ValidID(id string) bool { return idPattern.MatchString(id) }

func ValidThreadID(id string) bool {
	return len(id) <= 512 && ValidID(strings.ReplaceAll(id, "%3A", ":"))
}

type Project struct {
	ID, Title, WorkspaceRoot string
	ArchivedAt, DeletedAt    *time.Time
}

type Thread struct {
	UpdatedAt                                                                                       time.Time
	ThreadID, ProjectID, Title, Link, LatestRunID, ProviderInstanceID, Status, RelationshipToParent string
	WaitingForInput                                                                                 bool
}

func (t Thread) Environment() string {
	const prefix = "https://app.t3.codes/threads/"
	env, tail, ok := strings.Cut(strings.TrimPrefix(t.Link, prefix), "/")
	id, e := url.PathUnescape(tail)
	if !strings.HasPrefix(t.Link, prefix) || !ok || !ValidID(env) || e != nil || id != t.ThreadID || !ValidThreadID(id) {
		return ""
	}
	return env
}

type Run struct {
	RunID, Status string
	CompletedAt   time.Time
}

type Event struct {
	ID, Type, ProjectID, ThreadID, RunID, Outcome, RequestID, Kind string
	OccurredAt                                                     time.Time
	IsSubagentChild                                                bool
}

type Batch struct {
	Events             []Event
	Cursor             string
	HasMore, Truncated bool
}

type args = map[string]any

func readOnlyRPC(method, name string) bool {
	switch method {
	case "events/list":
		return name == ""
	case "events/poll", "events/stream":
		return slices.Contains(Streams, name)
	case "tools/call":
		return name == "t3_project_list" || name == "t3_thread_list" || name == "t3_thread_read"
	default:
		return false
	}
}

func (s Session) rpc(method, name string, a args, cursor string) (args, http.Header, error) {
	if !readOnlyRPC(method, name) {
		return nil, nil, ErrAuth
	}
	if _, err := Origin(s.URL, "/mcp"); err != nil || s.Scope != Scope || !validToken(s.Token) || !s.Expires.After(time.Now()) {
		return nil, nil, ErrAuth
	}
	p := args{"_meta": args{"io.modelcontextprotocol/protocolVersion": Version, "io.modelcontextprotocol/clientCapabilities": args{"extensions": args{"io.modelcontextprotocol/events": args{}}}}}
	h := make(http.Header)
	h.Set("Authorization", "Bearer "+s.Token)
	h.Set("Accept", "application/json, text/event-stream")
	h.Set("MCP-Protocol-Version", Version)
	h.Set("Mcp-Method", method)
	if name != "" {
		h.Set("Mcp-Name", name)
		p["name"] = name
		p["arguments"] = a
	}
	if cursor != "" {
		p["cursor"] = cursor
	}
	if method == "events/stream" {
		p["heartbeatMs"] = 10000
	}
	return args{"jsonrpc": "2.0", "id": 1, "method": method, "params": p}, h, nil
}

func (s Session) call(ctx context.Context, method, name string, a args, cursor string, out any) error {
	body, h, err := s.rpc(method, name, a, cursor)
	if err != nil {
		return err
	}
	var r struct{ Result json.RawMessage }
	if err = request(ctx, s.URL, body, h, &r); err != nil {
		return err
	}
	if method == "tools/call" {
		var v struct {
			StructuredContent json.RawMessage
			IsError           bool
		}
		if json.Unmarshal(r.Result, &v) != nil || v.IsError {
			return ErrResponse
		}
		r.Result = v.StructuredContent
	}
	if string(r.Result) == "null" || json.Unmarshal(r.Result, out) != nil {
		return ErrResponse
	}
	return nil
}

func (s Session) Check(ctx context.Context) error {
	var r struct {
		Events []struct {
			Name     string
			Delivery []string
		}
	}
	if err := s.call(ctx, "events/list", "", nil, "", &r); err != nil {
		return err
	}
	for _, name := range Streams {
		if !slices.ContainsFunc(r.Events, func(e struct {
			Name     string
			Delivery []string
		}) bool {
			return e.Name == name && slices.Contains(e.Delivery, "poll")
		}) {
			return ErrResponse
		}
	}
	return nil
}

func pages[T any](ctx context.Context, s Session, tool, key string, a args) ([]T, error) {
	var rows []T
	a["limit"] = 100
	for offset := 0; ; {
		var r map[string]json.RawMessage
		if err := s.call(ctx, "tools/call", tool, a, "", &r); err != nil {
			return nil, err
		}
		var page []T
		if json.Unmarshal(r[key], &page) != nil || page == nil {
			return nil, ErrResponse
		}
		rows = append(rows, page...)
		if string(r["nextCursor"]) == "null" {
			return rows, nil
		}
		var next int
		if json.Unmarshal(r["nextCursor"], &next) != nil || next <= offset || len(page) == 0 || next > 100000 {
			return nil, ErrResponse
		}
		offset = next
		a["cursor"] = offset
	}
}

func (s Session) Projects(ctx context.Context) ([]Project, error) {
	return pages[Project](ctx, s, "t3_project_list", "projects", args{})
}

func (s Session) Threads(ctx context.Context) ([]Thread, error) {
	return pages[Thread](ctx, s, "t3_thread_list", "threads", args{"allProjects": true})
}

func (s Session) Latest(ctx context.Context, id string) (Run, error) {
	var r struct {
		RecentRuns []Run
		Items      []json.RawMessage
	}
	if err := s.call(ctx, "tools/call", "t3_thread_read", args{"threadId": id, "beforePosition": 0, "limit": 1, "runLimit": 1}, "", &r); err != nil {
		return Run{}, err
	}
	if len(r.Items) != 0 || len(r.RecentRuns) != 1 {
		return Run{}, ErrResponse
	}
	return r.RecentRuns[0], nil
}

func (s Session) Poll(ctx context.Context, name, cursor string) (Batch, error) {
	var b Batch
	var r struct {
		Events             []struct{ Data Event }
		Cursor             string
		HasMore, Truncated bool
	}
	if err := s.call(ctx, "events/poll", name, args{}, cursor, &r); err != nil {
		return b, err
	}
	if r.Cursor == "" || r.Events == nil || r.HasMore && r.Cursor == cursor {
		return b, ErrResponse
	}
	b.Cursor, b.HasMore, b.Truncated = r.Cursor, r.HasMore, r.Truncated
	for _, e := range r.Events {
		d := e.Data
		if d.Type != name || d.ID == "" || !ValidThreadID(d.ThreadID) || !ValidID(d.ProjectID) || d.OccurredAt.IsZero() || name == Settled && d.RunID == "" || name != Settled && d.RequestID == "" {
			return Batch{}, ErrResponse
		}
		b.Events = append(b.Events, d)
	}
	return b, nil
}

func (s Session) Watch(ctx context.Context, name, cursor string, wake func()) error {
	body, h, err := s.rpc("events/stream", name, args{}, cursor)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithDeadline(ctx, s.Expires)
	defer cancel()
	watchdog := time.AfterFunc(35*time.Second, cancel)
	defer watchdog.Stop()
	res, err := post(ctx, s.URL, body, h)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	scan := bufio.NewScanner(res.Body)
	for scan.Scan() {
		line, ok := strings.CutPrefix(scan.Text(), "data:")
		if !ok {
			continue
		}
		var msg struct {
			Method string
			Params struct{ Truncated bool }
		}
		if json.Unmarshal([]byte(line), &msg) != nil {
			return ErrResponse
		}
		watchdog.Reset(35 * time.Second)
		switch msg.Method {
		case "notifications/events/active":
			if msg.Params.Truncated {
				wake()
			}
		case "notifications/events/event":
			wake()
		case "notifications/events/heartbeat":
		default:
			return ErrResponse
		}
	}
	return ErrOffline
}
