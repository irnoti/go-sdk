package irnoti

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production API host; the client appends /v1.
const DefaultBaseURL = "https://api.irnoti.com"

// idempotentPaths are the only POST endpoints where the server deduplicates on Idempotency-Key.
var idempotentPaths = regexp.MustCompile(`/v1/(sms/(send|pattern|sos)|project-sms/(send|pattern)|email/send|botbuilder/bots/[^/]+/(send|otp)|number-banks/send|video/jobs)(\?.*)?$`)

// maxRetryAfter is the longest 429 Retry-After (seconds) the client waits for.
const maxRetryAfter = 10

// Object is a decoded JSON object.
type Object = map[string]any

// Option customises a Client.
type Option func(*config)

type config struct {
	baseURL string
	http    *http.Client
	retries int
	timeout time.Duration
}

// WithBaseURL points the client at another host (staging). The /v1 prefix is added for you.
func WithBaseURL(u string) Option { return func(c *config) { c.baseURL = strings.TrimRight(u, "/") } }

// WithHTTPClient replaces the default http.Client (its Timeout is then yours to set).
func WithHTTPClient(h *http.Client) Option { return func(c *config) { c.http = h } }

// WithRetries sets extra attempts for network errors and 5xx answers on calls that are safe to repeat:
// GETs and calls carrying an IdempotencyKey (default 1).
func WithRetries(n int) Option { return func(c *config) { c.retries = n } }

// WithTimeout sets the per-request timeout of the default http.Client (default 15s).
func WithTimeout(d time.Duration) Option { return func(c *config) { c.timeout = d } }

// File is an upload for multipart endpoints (phonebook CSV, email contacts, …).
type File struct {
	Name        string
	ContentType string // default application/octet-stream
	Data        []byte
}

// NewFile builds a File from a name and its contents.
func NewFile(name string, data []byte) *File { return &File{Name: name, Data: data} }

// Ptr returns a pointer to v: handy for the optional numeric and boolean fields of the params structs.
func Ptr[T any](v T) *T { return &v }

// Decode converts a call's result (a decoded JSON value) into your own type.
func Decode[T any](v any) (T, error) {
	var out T
	b, err := json.Marshal(v)
	if err != nil {
		return out, err
	}
	err = json.Unmarshal(b, &out)
	return out, err
}

// op is the static description of one endpoint; produced by the generator.
type op struct {
	method string
	path   string // with {placeholders}
	query  []string
	files  []string
}

type transport struct {
	apiKey string
	cfg    config
}

func newTransport(apiKey string, opts []Option) *transport {
	cfg := config{baseURL: DefaultBaseURL, retries: 1, timeout: 15 * time.Second}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.http == nil {
		cfg.http = &http.Client{Timeout: cfg.timeout}
	}
	return &transport{apiKey: apiKey, cfg: cfg}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// toMap turns a params struct into the generic map the request is built from (nil → empty).
func toMap(params any) (map[string]any, error) {
	out := map[string]any{}
	if params == nil {
		return out, nil
	}
	if v := reflect.ValueOf(params); v.Kind() == reflect.Pointer && v.IsNil() {
		return out, nil
	}
	b, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		return nil, err
	}
	return out, nil
}

func queryValue(v any) []string {
	switch x := v.(type) {
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			out = append(out, queryValue(e)...)
		}
		return out
	case map[string]any:
		b, _ := json.Marshal(x)
		return []string{string(b)}
	case json.Number:
		return []string{x.String()}
	default:
		return []string{fmt.Sprint(x)}
	}
}

// call runs a generated operation: it fills the path, then sorts params into query / header / files / JSON body.
func (t *transport) call(ctx context.Context, o op, pathArgs []string, params any, files map[string]*File) (any, error) {
	path := o.path
	for _, a := range pathArgs {
		i := strings.Index(path, "{")
		j := strings.Index(path, "}")
		if i < 0 || j < i {
			break
		}
		path = path[:i] + url.PathEscape(a) + path[j+1:]
	}
	m, err := toMap(params)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	body := map[string]any{}
	headers := map[string]string{}
	readOnly := o.method == http.MethodGet || o.method == http.MethodHead
	for k, v := range m {
		switch {
		case v == nil:
		case k == "idempotencyKey":
			if s, ok := v.(string); ok && s != "" {
				headers["Idempotency-Key"] = s
			}
		case contains(o.files, k):
		case readOnly || contains(o.query, k):
			for _, s := range queryValue(v) {
				query.Add(k, s)
			}
		default:
			body[k] = v
		}
	}
	u := t.cfg.baseURL + "/v1" + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	var payload []byte
	contentType := ""
	var hasFile bool
	for _, f := range files {
		if f != nil {
			hasFile = true
		}
	}
	switch {
	case hasFile:
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for k, v := range body {
			s := ""
			switch x := v.(type) {
			case string:
				s = x
			case json.Number:
				s = x.String()
			default:
				b, _ := json.Marshal(x)
				s = string(b)
			}
			_ = w.WriteField(k, s)
		}
		for field, f := range files {
			if f == nil {
				continue
			}
			ct := f.ContentType
			if ct == "" {
				ct = "application/octet-stream"
			}
			h := textproto.MIMEHeader{}
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, field, f.Name))
			h.Set("Content-Type", ct)
			part, err := w.CreatePart(h)
			if err != nil {
				return nil, err
			}
			_, _ = part.Write(f.Data)
		}
		_ = w.Close()
		payload, contentType = buf.Bytes(), w.FormDataContentType()
	case o.method == http.MethodPost || o.method == http.MethodPut || o.method == http.MethodPatch || len(body) > 0:
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		payload, contentType = b, "application/json"
	}
	return t.send(ctx, o.method, u, headers, contentType, payload)
}

// RequestOptions describes a raw call for an endpoint this SDK version does not wrap yet.
type RequestOptions struct {
	Query   url.Values
	Body    any
	Headers map[string]string
}

func (t *transport) request(ctx context.Context, method, path string, o RequestOptions) (any, error) {
	u := t.cfg.baseURL + "/v1" + path
	if len(o.Query) > 0 {
		u += "?" + o.Query.Encode()
	}
	var payload []byte
	contentType := ""
	if o.Body != nil {
		b, err := json.Marshal(o.Body)
		if err != nil {
			return nil, err
		}
		payload, contentType = b, "application/json"
	}
	return t.send(ctx, strings.ToUpper(method), u, o.Headers, contentType, payload)
}

func (t *transport) send(ctx context.Context, method, u string, headers map[string]string, contentType string, payload []byte) (any, error) {
	// A network error or 5xx leaves the outcome unknown: only calls safe to repeat are sent again.
	_, idem := headers["Idempotency-Key"]
	repeatable := method == http.MethodGet || method == http.MethodHead || (idem && idempotentPaths.MatchString(u))
	attempts := 1 + t.cfg.retries
	var lastErr error
	for i := 0; i < attempts; i++ {
		req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(payload))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+t.apiKey)
		req.Header.Set("Accept", "application/json")
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		res, err := t.cfg.http.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return nil, err
			}
			if !repeatable {
				return nil, err
			}
			lastErr = err
			continue
		}
		raw, _ := io.ReadAll(res.Body)
		res.Body.Close()
		// A rate-limited request never ran, so any method may be sent again.
		if after, err := strconv.Atoi(res.Header.Get("Retry-After")); err == nil && res.StatusCode == http.StatusTooManyRequests && after >= 0 && after <= maxRetryAfter && i < attempts-1 {
			lastErr = parseError(res.StatusCode, raw)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(after) * time.Second):
			}
			continue
		}
		if res.StatusCode >= 500 && repeatable && i < attempts-1 {
			lastErr = parseError(res.StatusCode, raw)
			continue
		}
		if res.StatusCode >= 300 {
			return nil, parseError(res.StatusCode, raw)
		}
		return parseBody(res.Header.Get("Content-Type"), raw)
	}
	return nil, lastErr
}

func parseBody(contentType string, raw []byte) (any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	ct := strings.ToLower(contentType)
	if ct == "" || strings.Contains(ct, "json") {
		var out any
		if err := json.Unmarshal(raw, &out); err != nil {
			return string(raw), nil
		}
		return out, nil
	}
	if strings.HasPrefix(ct, "text/") {
		return string(raw), nil
	}
	return raw, nil // audio, video, other binary
}

func parseError(status int, raw []byte) error {
	var body struct {
		Code    string `json:"code"`
		Message any    `json:"message"`
		Details any    `json:"details"`
	}
	_ = json.Unmarshal(raw, &body)
	msg := fmt.Sprintf("irnoti API error (HTTP %d)", status)
	switch m := body.Message.(type) {
	case string:
		if m != "" {
			msg = m
		}
	case []any:
		parts := make([]string, 0, len(m))
		for _, p := range m {
			parts = append(parts, fmt.Sprint(p))
		}
		msg = strings.Join(parts, " ")
	}
	return &APIError{Status: status, Code: body.Code, Message: msg, Details: body.Details}
}
