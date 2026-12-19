package t3

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	ErrAuth     = errors.New("T3 authorization required")
	ErrResponse = errors.New("invalid T3 response")
	ErrOffline  = errors.New("T3 unreachable")
)
var transport = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func Origin(endpoint, path string) (string, error) {
	u, err := url.Parse(endpoint)
	if err == nil && u.Hostname() != "" && u.User == nil && u.EscapedPath() == path && endpoint == u.Scheme+"://"+u.Host+path {
		local := u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()
		if u.Scheme == "https" || local && u.Scheme == "http" {
			return u.Scheme + "://" + u.Host, nil
		}
	}
	return "", errors.New("expected HTTPS or loopback URL without credentials or query")
}

func post(ctx context.Context, endpoint string, body any, headers http.Header) (*http.Response, error) {
	var data []byte
	if form, ok := body.(url.Values); ok {
		headers.Set("Content-Type", "application/x-www-form-urlencoded")
		data = []byte(form.Encode())
	} else {
		headers.Set("Content-Type", "application/json")
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return nil, ErrResponse
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, ErrResponse
	}
	req.Header = headers
	res, err := transport.Do(req)
	if err != nil {
		return nil, ErrOffline
	}
	if res.StatusCode == 200 || res.StatusCode == 201 {
		return res, nil
	}
	res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return nil, ErrAuth
	}
	return nil, fmt.Errorf("T3 HTTP %d", res.StatusCode)
}

func request(ctx context.Context, endpoint string, body any, h http.Header, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := post(ctx, endpoint, body, h)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil || json.Unmarshal(b, out) != nil {
		return ErrResponse
	}
	return nil
}

func values(m map[string]string) url.Values {
	v := make(url.Values)
	for k, s := range m {
		v.Set(k, s)
	}
	return v
}

func validToken(s string) bool {
	return len(s) > 0 && len(s) < 16384 && !strings.ContainsAny(s, " \r\n\t")
}
