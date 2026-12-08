---
name: agy-region-check
description: |
  Diagnose the Antigravity location error and check the proxy exit region. Use when a request fails with FAILED_PRECONDITION "User location is not supported", when the user asks whether the current proxy works with Antigravity, or before switching proxy nodes.
---

# Check the Antigravity region

## When to use

- A request fails with `FAILED_PRECONDITION (code 400): User location is not supported for the API use.`
- The user asks whether the current proxy exit supports Antigravity.
- The user changes the proxy node or subscription and wants to confirm the exit.

## Run the check

Run:

```sh
agycheck --deep --json
```

`--deep` reads the local agy OAuth token and calls the same endpoint as agy. It does not run a model. It does not use Gemini or Antigravity tokens.

If `agycheck` is missing, install it:

```sh
go install github.com/Jungley8/agy-region-check/cmd/agycheck@latest
```

Exit codes: 0 supported, 1 not supported, 2 unknown or error.

## Read the result

- `deep.detected_location` is the country Google sees. This value decides the result.
- `deep.http_status` 200 means Google accepts the request.
- If `deep` is empty, read `verdict` and `notes`. The IP check can show the home exit when the proxy routes the check hosts directly.

Never trust the node name. A node named "Japan" can exit in another country.

The `google.com.hk` redirect is not proof of Hong Kong. Mainland China exits can also redirect there.

## Supported regions

The region table comes from https://antigravity.google/docs/faq.

- Supported: Hong Kong, Macau, Japan, Singapore, Taiwan, United States, and other listed regions.
- Not supported: mainland China, Russia, Belarus, Cuba, Iran, North Korea, and other unlisted regions.
- Hong Kong and Macau became supported on 2026-12-03.

## If the region is not supported

1. Tell the user the detected country.
2. Open Clash Verge and select a node in the group that routes `aicode.googleapis.com`. This group is often named `🅰️ Google`.
3. Close old connections to the Google API hosts, or wait for them to expire.
4. Run `agycheck --deep` again.
5. When the check passes, tell the user to save the node selection in the Clash Verge UI. A selection made through the mihomo API does not persist.

Do not print the OAuth token. Do not send it to any other host.
