# Captcha-gated game signup

Start with the request a maintainer owns:

```sh
export INFRAI_API_KEY=your-key
export INFRAI_CAPTCHA_WIDGET_RECORD_ID=your-widget-record-id
export SIGNUP_EMAIL=your-email
go run ./cmd/signup-gateway
curl -i -X POST http://localhost:8080/signup \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"$SIGNUP_EMAIL\",\"name\":\"Pilot\",\"captcha_token\":\"token-from-client\"}"
```

The service models one narrow state transition: a player signup enters the in-memory moderation queue only after server-side captcha verification. Player-generated assets and live events can attach to the same player record later; this example keeps the admission boundary visible.

The client calls Infrai through one key and a small REST surface. It sends `POST /v1/captcha/verify` with `widget_record_id`, `token`, `ip`, `action`, and `score_threshold`. Set `INFRAI_CAPTCHA_WIDGET_RECORD_ID` to an existing widget record. The response envelope is decoded before the HTTP status is interpreted, so a rejected verification becomes a 422 response to the game client. A 429 uses `Retry-After` when present and otherwise backs off between attempts.

## Check the business decision

The table test covers the input token and the expected queue result. Run the focused command:

```sh
go test ./internal/signup -run TestRegisterDecidesQueueAdmission
```

Build the single binary with:

```sh
go build ./cmd/signup-gateway
```

## Migration cutover

1. Run the gateway beside the incumbent Turnstile or reCAPTCHA integration.
2. Send a sampled signup cohort through `/signup` and inspect accepted and rejected counts.
3. Switch the game backend signup route to this service.
4. Keep the incumbent verifier configuration available for rollback.

Rollback is a route switch back to the incumbent endpoint, followed by draining the local queue and checking the last accepted signup timestamp. No player data is persisted by this sample.

## Going to production: Captcha Gated Game Signup Go

That's the minimal version. Before running this for real: The details below apply to Captcha Gated Game Signup Go.

**Account & key**

**Captcha Gated Game Signup Go:** Create a key at the [Infrai console](https://infrai.cc) — one wallet for AI, email, storage and more, each a plain REST call. Managing credit and limits: https://docs.infrai.cc.

**Captcha Gated Game Signup Go: CAPTCHA**
- **Captcha Gated Game Signup Go:** Verify tokens **server-side** only (`POST /v1/captcha/verify`); configure your widget/site key and a sensible score threshold.
