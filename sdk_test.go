package irnoti

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type seen struct {
	method, url, auth, idem, ctype string
	body                           []byte
}

func server(t *testing.T, handler func(n int, w http.ResponseWriter)) (*httptest.Server, *[]seen) {
	t.Helper()
	var calls []seen
	var n int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, seen{r.Method, r.URL.RequestURI(), r.Header.Get("Authorization"), r.Header.Get("Idempotency-Key"), r.Header.Get("Content-Type"), b})
		handler(int(atomic.AddInt32(&n, 1)), w)
	}))
	t.Cleanup(srv.Close)
	return srv, &calls
}

func jsonReply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func TestSendBuildsTheRequest(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) {
		jsonReply(w, 200, `{"batchId":"1","count":1,"totalPrice":"1960","replayed":false}`)
	})
	c := New("irn_test_k", WithBaseURL(srv.URL))
	when := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	res, err := c.SMS.Send(context.Background(), &SMSSendParams{To: "0912", Text: "Hi", ScheduledAt: &when, IdempotencyKey: "k1"})
	if err != nil {
		t.Fatal(err)
	}
	if res.(map[string]any)["totalPrice"] != "1960" {
		t.Fatalf("unexpected result %v", res)
	}
	got := (*calls)[0]
	if got.method != "POST" || got.url != "/v1/sms/send" || got.auth != "Bearer irn_test_k" || got.idem != "k1" {
		t.Fatalf("bad request %+v", got)
	}
	var body map[string]any
	_ = json.Unmarshal(got.body, &body)
	if body["to"] != "0912" || body["text"] != "Hi" || body["scheduledAt"] != "2030-01-01T00:00:00Z" {
		t.Fatalf("bad body %s", got.body)
	}
	if _, leaked := body["idempotencyKey"]; leaked {
		t.Fatal("idempotencyKey must travel as a header only")
	}
	if _, sent := body["lineId"]; sent {
		t.Fatal("an unset lineId must be omitted")
	}
}

func TestGetParamsGoToTheQueryAndPathIsEscaped(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) { jsonReply(w, 200, `[]`) })
	c := New("k", WithBaseURL(srv.URL))
	ctx := context.Background()
	if _, err := c.SMS.ListMessages(ctx, &SMSListMessagesParams{Take: Ptr(5), Before: "a b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SMS.GetMessage(ctx, "x/y"); err != nil {
		t.Fatal(err)
	}
	if (*calls)[0].url != "/v1/sms/messages?before=a+b&take=5" {
		t.Fatalf("query: %s", (*calls)[0].url)
	}
	if (*calls)[1].url != "/v1/sms/messages/x%2Fy" {
		t.Fatalf("path: %s", (*calls)[1].url)
	}
}

func TestIdempotencyKeyMakesASendRetryable(t *testing.T) {
	srv, calls := server(t, func(n int, w http.ResponseWriter) {
		if n == 1 {
			jsonReply(w, 503, `{"message":"boom"}`)
			return
		}
		jsonReply(w, 200, `{"batchId":"9"}`)
	})
	c := New("k", WithBaseURL(srv.URL))
	res, err := c.SMS.Send(context.Background(), &SMSSendParams{To: "0912", Text: "x", IdempotencyKey: "k1"})
	if err != nil || res.(map[string]any)["batchId"] != "9" || len(*calls) != 2 {
		t.Fatalf("res=%v err=%v calls=%d", res, err, len(*calls))
	}
}

func TestSendsWithoutAKeyAreNeverRetried(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) { jsonReply(w, 503, `{"message":"boom"}`) })
	c := New("k", WithBaseURL(srv.URL))
	_, err := c.SMS.Send(context.Background(), &SMSSendParams{To: "0912", Text: "x"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !apiErr.IsServerError() || len(*calls) != 1 {
		t.Fatalf("err=%v calls=%d", err, len(*calls))
	}
}

func TestGetRetriesOnServerErrors(t *testing.T) {
	srv, calls := server(t, func(n int, w http.ResponseWriter) {
		if n == 1 {
			jsonReply(w, 502, `{}`)
			return
		}
		jsonReply(w, 200, `{"balance":"5"}`)
	})
	c := New("k", WithBaseURL(srv.URL))
	res, err := c.Wallet.Get(context.Background())
	if err != nil || res.(map[string]any)["balance"] != "5" || len(*calls) != 2 {
		t.Fatalf("res=%v err=%v calls=%d", res, err, len(*calls))
	}
}

func TestErrorMapping(t *testing.T) {
	srv, _ := server(t, func(n int, w http.ResponseWriter) {
		if n == 1 {
			jsonReply(w, 422, `{"code":"invalid_recipients","message":["bad number"],"details":["0912"]}`)
			return
		}
		jsonReply(w, 402, ``)
	})
	c := New("k", WithBaseURL(srv.URL))
	_, err := c.SMS.Send(context.Background(), &SMSSendParams{To: "0912", Text: "x"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != 422 || apiErr.Code != "invalid_recipients" || apiErr.Message != "bad number" ||
		!apiErr.IsValidationError() || !apiErr.IsInvalidRecipients() || fmt.Sprint(apiErr.Details) != "[0912]" {
		t.Fatalf("bad error %+v", apiErr)
	}
	_, err = c.SMS.Send(context.Background(), &SMSSendParams{To: "1", Text: "x"})
	if !errors.As(err, &apiErr) || !apiErr.IsInsufficientBalance() {
		t.Fatalf("expected insufficient balance, got %v", err)
	}
}

func TestMultipartUpload(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) { jsonReply(w, 200, `{"added":1}`) })
	c := New("k", WithBaseURL(srv.URL))
	_, err := c.Phonebook.ImportContacts(context.Background(), "12", &PhonebookImportContactsParams{File: NewFile("c.csv", []byte("0912,Ali"))})
	if err != nil {
		t.Fatal(err)
	}
	got := (*calls)[0]
	if !strings.HasPrefix(got.ctype, "multipart/form-data") || !strings.Contains(string(got.body), `filename="c.csv"`) || !strings.Contains(string(got.body), "0912,Ali") {
		t.Fatalf("bad upload %q %s", got.ctype, got.body)
	}
}

func TestNonJSONAnswersComeBackAsTextOrBytes(t *testing.T) {
	srv, _ := server(t, func(n int, w http.ResponseWriter) {
		if n == 1 {
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("a,b\n1,2"))
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte{1, 2, 3})
	})
	c := New("k", WithBaseURL(srv.URL))
	csv, _ := c.Email.OutboundCSV(context.Background(), nil)
	if csv != "a,b\n1,2" {
		t.Fatalf("csv: %v", csv)
	}
	audio, _ := c.TTS.SayPost(context.Background(), &TTSSayPostParams{Text: "hi"})
	if b, ok := audio.([]byte); !ok || len(b) != 3 {
		t.Fatalf("audio: %v", audio)
	}
}

func TestWithAPIKeyAndRawRequestAndDecode(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) { jsonReply(w, 200, `{"balance":"7","currency":"IRR"}`) })
	c := New("irn_test_a", WithBaseURL(srv.URL))
	other := c.WithAPIKey("irn_live_b")
	res, err := other.Request(context.Background(), "post", "/future/thing", RequestOptions{Body: map[string]any{"a": 1}})
	if err != nil {
		t.Fatal(err)
	}
	got := (*calls)[0]
	if got.auth != "Bearer irn_live_b" || got.url != "/v1/future/thing" || got.method != "POST" {
		t.Fatalf("bad request %+v", got)
	}
	type wallet struct{ Balance, Currency string }
	w, err := Decode[wallet](res)
	if err != nil || w.Balance != "7" || w.Currency != "IRR" {
		t.Fatalf("decode: %+v %v", w, err)
	}
}

func TestContextCancellationIsNotRetried(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) { jsonReply(w, 200, `{}`) })
	c := New("k", WithBaseURL(srv.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Wallet.Get(ctx); err == nil || len(*calls) != 0 {
		t.Fatalf("err=%v calls=%d", err, len(*calls))
	}
}

func sign(body string, t int64, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", t, body)))
	return fmt.Sprintf("t=%d,v1=%s", t, hex.EncodeToString(mac.Sum(nil)))
}

func TestWebhookVerification(t *testing.T) {
	body := `{"id":"e1","event":"message.delivered","createdAt":"now","data":{}}`
	now := time.Now().Unix()
	if !VerifyWebhook([]byte(body), sign(body, now, "whsec_test"), "whsec_test", 0) {
		t.Fatal("valid signature rejected")
	}
	if VerifyWebhook([]byte(body+" "), sign(body, now, "whsec_test"), "whsec_test", 0) ||
		VerifyWebhook([]byte(body), sign(body, 1, "whsec_test"), "whsec_test", 0) ||
		VerifyWebhook([]byte(body), "garbage", "whsec_test", 0) {
		t.Fatal("bad signature accepted")
	}
	ev, err := ParseWebhook([]byte(body), sign(body, now, "whsec_test"), "whsec_test", 0)
	if err != nil || ev.Event != "message.delivered" {
		t.Fatalf("parse: %v %v", ev, err)
	}
	if _, err := ParseWebhook([]byte(body), "garbage", "whsec_test", 0); err == nil {
		t.Fatal("expected an error")
	}
}

func TestShortRateLimitIsWaitedOutEvenWithoutAKey(t *testing.T) {
	srv, calls := server(t, func(n int, w http.ResponseWriter) {
		if n == 1 {
			w.Header().Set("Retry-After", "0")
			jsonReply(w, 429, `{}`)
			return
		}
		jsonReply(w, 200, `{"batchId":"9"}`)
	})
	c := New("k", WithBaseURL(srv.URL))
	res, err := c.SMS.Send(context.Background(), &SMSSendParams{To: "0912", Text: "x"})
	if err != nil || res.(map[string]any)["batchId"] != "9" || len(*calls) != 2 {
		t.Fatalf("res=%v err=%v calls=%d", res, err, len(*calls))
	}
}

func TestLongRateLimitIsReturnedAtOnce(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) {
		w.Header().Set("Retry-After", "3600")
		jsonReply(w, 429, `{}`)
	})
	c := New("k", WithBaseURL(srv.URL))
	_, err := c.SMS.Send(context.Background(), &SMSSendParams{To: "0912", Text: "x", IdempotencyKey: "k1"})
	if err == nil || len(*calls) != 1 {
		t.Fatalf("err=%v calls=%d", err, len(*calls))
	}
}

func TestKeyDoesNotMakeAnIgnoringEndpointRetryable(t *testing.T) {
	srv, calls := server(t, func(_ int, w http.ResponseWriter) { jsonReply(w, 503, `{}`) })
	c := New("k", WithBaseURL(srv.URL))
	_, err := c.Request(context.Background(), "POST", "/phonebook/groups", RequestOptions{Headers: map[string]string{"Idempotency-Key": "k1"}})
	if err == nil || len(*calls) != 1 {
		t.Fatalf("err=%v calls=%d", err, len(*calls))
	}
}
