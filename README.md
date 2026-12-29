# github.com/irnoti/go-sdk

[![Go Reference](https://pkg.go.dev/badge/github.com/irnoti/go-sdk.svg)](https://pkg.go.dev/github.com/irnoti/go-sdk) [![tests](https://github.com/irnoti/go-sdk/actions/workflows/tests.yml/badge.svg)](https://github.com/irnoti/go-sdk/actions/workflows/tests.yml) [![license](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE.md)

Go SDK for the irnoti API (all services). Standard library only, context-first, typed params.

```bash
go get github.com/irnoti/go-sdk
```

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	irnoti "github.com/irnoti/go-sdk"
)

func main() {
	ctx := context.Background()
	c := irnoti.New(os.Getenv("IRNOTI_API_KEY")) // options: WithBaseURL, WithHTTPClient, WithRetries, WithTimeout

	// Exact price, no send:
	quote, err := c.SMS.Quote(ctx, &irnoti.SMSQuoteParams{To: "09121234567", Text: "Hi"})
	// Send; the same IdempotencyKey never sends twice:
	res, err := c.SMS.Send(ctx, &irnoti.SMSSendParams{To: "09121234567", Text: "Hi", IdempotencyKey: "order-42"})
	// Approved OTP template, email, OTP verification, AI:
	_, _ = c.SMS.Pattern(ctx, &irnoti.SMSPatternParams{Code: "k3f9a2", To: "09121234567", Params: map[string]any{"code": "4821"}})
	_, _ = c.Email.Send(ctx, &irnoti.EmailSendParams{From: "noreply@example.com", To: "ali@example.com", Subject: "Hi", Text: "Hello"})
	_, _ = c.Verify.Create(ctx, &irnoti.VerifyCreateParams{To: "09121234567"})
	_, _ = c.AI.Chat(ctx, &irnoti.AIChatParams{Messages: []irnoti.ChatMessage{{Role: "user", Content: "Hello"}}})

	var apiErr *irnoti.APIError
	if errors.As(err, &apiErr) && apiErr.IsInsufficientBalance() {
		// top up
	}
	fmt.Println(quote, res)
}
```

Results are the decoded JSON (`any`); turn one into your own type with `irnoti.Decode[MyType](res)`. Text answers (CSV) come back as `string` and binary ones (audio, video) as `[]byte`. Optional numbers and booleans in the params structs are pointers: `irnoti.Ptr(5)`. Multi-tenant: `c.WithAPIKey(customerKey)`. A call the SDK does not wrap yet: `c.Request(ctx, "POST", "/path", irnoti.RequestOptions{Body: ...})`.

Webhooks: `irnoti.ParseWebhook(rawBody, r.Header.Get("X-Irnoti-Signature"), secret, 0)`.

## Quickstart

New here? Follow **[QUICKSTART.md](QUICKSTART.md)**: install, get a key, send your first (free, sandbox) SMS in 5 minutes.

## What can this SDK do?

One client covers the whole irnoti API: **318 operations in 25 resources**. Each resource below maps to a section of the API docs at [irnoti.com/docs](https://irnoti.com/docs).

| Resource | Calls | Examples |
|---|---|---|
| `c.SMS` | 12 | `sos`, `send`, `quote`, `pattern`, … |
| `c.Phonebook` | 16 | `listGroups`, `createGroup`, `addContacts`, `getGroup`, … |
| `c.Broker` | 13 | `list`, `get`, `create`, `rename`, … |
| `c.Wallet` | 2 | `get`, `transactions` |
| `c.Email` | 65 | `send`, `getStatus`, `listOutbound`, `cancel`, … |
| `c.TTS` | 3 | `getSay`, `sayPost`, `info` |
| `c.AI` | 10 | `models`, `balance`, `chat`, `images`, … |
| `c.Video` | 6 | `models`, `create`, `list`, `get`, … |
| `c.Verify` | 9 | `info`, `create`, `list`, `get`, … |
| `c.Services` | 13 | `availability`, `prices`, `intlRates`, `voicefiles`, … |
| `c.Voip` | 5 | `price`, `call`, `calls`, `otp`, … |
| `c.LinkTracker` | 5 | `send`, `holdouts`, `holdoutNow`, `campaigns`, … |
| `c.NumberBanks` | 4 | `list`, `facets`, `quote`, `send` |
| `c.ProjectSMS` | 5 | `send`, `pattern`, `quote`, `messages`, … |
| `c.Bots` | 11 | `info`, `list`, `get`, `customers`, … |
| `c.Push` | 41 | `listApps`, `getApp`, `createApp`, `updateApp`, … |
| `c.VoipRouting` | 20 | `listRoutes`, `putRoute`, `deleteRoute`, `routePreview`, … |
| `c.VoipSIP` | 9 | `list`, `create`, `update`, `config`, … |
| `c.VoipLive` | 8 | `hangup`, `hold`, `transfer`, `spy`, … |
| `c.VoipCampaign` | 12 | `list`, `create`, `get`, `targets`, … |
| `c.VoipRecords` | 5 | `list`, `get`, `link`, `transcribe`, … |
| `c.VoipReports` | 7 | `summary`, `calls`, `csv`, `listBlock`, … |
| `c.VoipFlow` | 11 | `list`, `get`, `save`, `delete`, … |
| `c.VoipNotify` | 8 | `listSecrets`, `createSecret`, `deleteSecret`, `notifyJobs`, … |
| `c.VoipWorkspaces` | 18 | `list`, `create`, `get`, `rename`, … |

The complete list (every call with its HTTP route, scope and sandbox support) is in **[docs/API.md](docs/API.md)**. Every call is a thin wrapper over one HTTP endpoint and returns the API's JSON.

> Typical flow: list your lines → `sms.quote` → `sms.send` (with an `idempotencyKey`) → read the message or receive the webhook. Use an `irn_test_…` key and line `sandbox` while experimenting: nothing is sent or charged.

## Behaviour shared by all irnoti SDKs

- **Auth:** `Authorization: Bearer irn_live_…`. Use an `irn_test_…` key (with `lineId: "sandbox"` for SMS) to try the API for free. Keys carry scopes (`sms.send`, `sms.read`, `wallet.read`, `phonebook.read|write`, `bot.send|read`, `broker.read|write|request`, `verify.send|read`, `email.send|read|manage`, `tts.say`, `ai.*`, `video.create|read`, …); a missing scope is a `403`.
- **Money** is integer **Rial** returned as a **string** (`"1960"`): never parse it into a float.
- **Idempotency:** sends take an `idempotencyKey`; retrying with the same key never sends twice (`replayed: true`). Automatic retry rules: [docs/RELIABILITY.md](docs/RELIABILITY.md).
- **Errors:** one error type carrying the HTTP `status`, the API's machine `code` (`insufficient_balance`, `invalid_recipients`, `no_price`, … — empty for plain 401/403/404) and `details`, with helpers such as "insufficient balance", "rate limited" and "unauthenticated".
- **Limits:** SMS send 600 req/min, pattern 1200 req/min per IP (`429` when exceeded); other services have their own limits. See [docs/RELIABILITY.md](docs/RELIABILITY.md).
- **Webhooks:** verify the **raw** body against `X-Irnoti-Signature: t=<unix>,v1=<hex>` (HMAC-SHA256 of `"<t>.<body>"` with your `whsec_…` key); signatures older than 5 minutes are rejected.
- **Files and binary answers:** upload endpoints (phonebook CSV, email contacts) take a file; endpoints that answer with CSV, audio or video return text or bytes instead of JSON.
- Bot-builder creation/configuration and verify settings are panel-only; Telegram broker bots can be managed through the API.

## Reliability and API guarantees

| Question | Today |
|---|---|
| Stable API versioning? | `/v1`. Breaking changes get at least 6 months' notice, with `Deprecation` and `Sunset` headers. |
| Automated API contract tests? | Yes on the platform: routes, request schemas and the answers of the main endpoints. |
| Are breaking changes managed? | Yes: 6 months' notice. Pin the SDK version. |
| Same retry policy everywhere? | One rule for the server SDKs; mobile SDKs and webhooks have their own. This SDK retries once: safe calls, and a short `429`. |
| Rate limits per account, key, IP, service? | By client IP and endpoint, plus an optional daily quota per account. **Not** per access key. |
| Webhook retry and replay? | Retry: yes, 6 attempts over about 8.5 hours. Replay: yes, from the panel. |
| Published SLA / response time? | No. Live status: [irnoti.com/server-status](https://irnoti.com/server-status). |

Details: **[docs/RELIABILITY.md](docs/RELIABILITY.md)**.

Sibling SDKs: [Node.js](https://github.com/irnoti/node-sdk) · [Python](https://github.com/irnoti/python-sdk) · [PHP](https://github.com/irnoti/php-sdk) · [Laravel](https://github.com/irnoti/laravel-sdk) · [.NET](https://github.com/irnoti/dotnet-sdk) · [Rust](https://github.com/irnoti/rust-sdk). API reference: [irnoti.com/docs](https://irnoti.com/docs).

MIT licensed.
