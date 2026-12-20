package bridge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"t3pulse/internal/t3"
)

type Publisher struct {
	minimal             bool
	origin, token, lang string
	client              *http.Client
}

func NewPublisher(c Config) (*Publisher, error) {
	origin, err := t3.Origin(c.Ntfy.URL, "")
	if err != nil {
		return nil, err
	}
	token, err := c.Token()
	if err != nil {
		return nil, err
	}
	return &Publisher{minimal: c.Notifications.Content == "minimal", origin: origin, token: token, lang: c.Notifications.Language, client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

var errNtfy = errors.New("ntfy unavailable or unauthorized")

func (p *Publisher) request(ctx context.Context, method, path string, data []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, p.origin+path, bytes.NewReader(data))
	if err != nil {
		return nil, errNtfy
	}
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return p.client.Do(req)
}

func decodeResponse(body io.Reader, limit int64, dst any) bool {
	data, err := io.ReadAll(io.LimitReader(body, limit+1))
	return err == nil && int64(len(data)) <= limit && json.Unmarshal(data, dst) == nil
}

func (p *Publisher) Health(ctx context.Context) error {
	r, err := p.request(ctx, "GET", "/v1/health", nil)
	if err != nil {
		return errNtfy
	}
	defer r.Body.Close()
	var health struct{ Healthy bool }
	if r.StatusCode != 200 || !decodeResponse(r.Body, 4096, &health) || !health.Healthy {
		return errNtfy
	}
	return nil
}

func retryAfter(value string) time.Duration {
	const capDelay = 10 * time.Minute
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		return time.Duration(min(seconds, uint64(600))) * time.Second
	}
	if at, err := http.ParseTime(value); err == nil {
		return min(capDelay, max(0, time.Until(at)))
	}
	return 0
}

func (p *Publisher) send(ctx context.Context, m message) Outcome {
	data, err := json.Marshal(m)
	if err != nil || len(data) > 8192 || len(m.Title) > 512 || len(m.Body) > 3000 {
		return Outcome{Reject: true}
	}
	r, err := p.request(ctx, "POST", "/", data)
	if err != nil {
		return Outcome{Retry: true}
	}
	defer r.Body.Close()
	if r.StatusCode == 400 || r.StatusCode == 413 {
		return Outcome{Reject: true}
	}
	if r.StatusCode >= 200 && r.StatusCode < 300 {
		var ack struct{ ID, Topic string }
		if decodeResponse(r.Body, 16<<10, &ack) && ack.ID != "" && ack.Topic == m.Topic {
			return Outcome{}
		}
	}
	return Outcome{Retry: true, After: retryAfter(r.Header.Get("Retry-After"))}
}

func (p *Publisher) Publish(ctx context.Context, n Notice) Outcome {
	n.Minimal = p.minimal
	messages, err := format(n, p.lang)
	if err != nil {
		return Outcome{Reject: true}
	}
	for _, m := range messages {
		result := p.send(ctx, m)
		if result.Retry || result.Reject {
			return result
		}
	}
	return Outcome{}
}
