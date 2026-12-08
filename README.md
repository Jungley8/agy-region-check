# agy-region-check

Check whether your current proxy exit is in a region that Google Antigravity (`agy`) accepts.

`agy` fails with this error when Google rejects the request location:

```
FAILED_PRECONDITION (code 400): User location is not supported for the API use.
```

The check uses the egress IP. A node name does not prove its exit. A node named `Japan` can exit in Hong Kong or mainland China. The `google.com.hk` redirect is also returned for mainland China exits, so the redirect alone is not proof of Hong Kong.

Antigravity's FAQ added Hong Kong and Macau on 2026-12-03. Mainland China is not listed. This tool uses the FAQ list for the quick check and the real `aicode.googleapis.com` API for the exact check.

## Install

With Go:

```sh
go install github.com/Jungley8/agy-region-check/cmd/agycheck@latest
```

Prebuilt binaries are on the Releases page.

As a zsh plugin:

```sh
zinit light Jungley8/agy-region-check
```

Or source `agy-region-check.plugin.zsh`.

## Use inside agy

Install the plugin so agy can diagnose the error itself:

```sh
agy plugin install https://github.com/Jungley8/agy-region-check/tree/main/agy-plugin
```

Or from a clone:

```sh
agy plugin install ./agy-plugin
```

The plugin adds one rule and one skill. On a location error, agy runs `agycheck --deep`, reads `detected_location`, and tells you which region Google sees.

## Use

```sh
agycheck --deep
```

`--deep` is the exact check. It reads the local agy OAuth token and calls the same endpoint as agy. It does not run a model and does not use Gemini or Antigravity tokens.

Other commands:

```sh
agycheck                  # heuristic check: Google redirect + IP geolocation
agycheck --deep           # exact check with local agy credentials
agycheck --json           # machine-readable output
agycheck --short          # one line: OK, NO, or ?
agycheck --proxy socks5://127.0.0.1:1080
agycheck --direct
agycheck --list           # region table source and count
agycheck --version
```

Exit codes:

| Code | Meaning |
| --- | --- |
| 0 | supported |
| 1 | not supported |
| 2 | unknown or error |

## How it checks

1. Find the proxy: `--proxy`, then `HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY`, then the macOS system proxy, then direct.
2. Request `https://www.google.com/` and read the redirect country.
3. Request Cloudflare and ipinfo for the egress IP and country.
4. With `--deep`, read the local agy token and call `GET https://aicode.googleapis.com/v1alpha:fetchLicenses`.

The `--deep` result wins. It reports the same `detected_location` that agy receives.

The IP and redirect checks are heuristics. In a rule-based proxy such as Clash, `www.cloudflare.com` and `ipinfo.io` can match a DIRECT rule. The IP line can then show your home egress, not the agy route. The tool marks those results as uncertain. Use `--deep` when you need a definite answer.

## Region table

The table is `internal/regions/regions.json`.

- Source: https://antigravity.google/docs/faq
- Updated: 2026-12-03
- Hong Kong and Macau are supported.
- Mainland China, Russia, Belarus, Cuba, Iran, North Korea, and other unlisted regions are not supported.

The Gemini API and AI Studio list is different: it does not include Hong Kong or Macau. This tool follows the Antigravity FAQ because `agy` talks to the Antigravity backend.

## Deep check and privacy

On macOS the tool reads the Keychain item with service `gemini` and account `antigravity`. The item uses the `go-keyring-base64:` envelope. The tool falls back to `~/.gemini/oauth_creds.json`.

The token is sent only to `https://aicode.googleapis.com`. The tool does not log it, store it, or send it to any other host. macOS can ask you to allow Keychain access.

The deep endpoint returns license and configuration data. It is not a model request.

## Build and test

```sh
go build ./cmd/agycheck
go test ./...
```

## Limitations

- IP geolocation databases can disagree.
- A Google account can also have a country setting that affects eligibility.
- The FAQ list can change. Update `regions.json` when it does.
- `--deep` needs a logged-in agy installation. If the token is expired, run `agy` once to refresh it.

## 中文

用途：检查当前代理出口是否在 Google Antigravity（agy）支持的地区。

`agy` 的 `User location is not supported` 按出口 IP 判断，不按节点名称判断。节点叫“日本”也可能落地香港或中国大陆。`google.com.hk` 跳转对中国大陆出口也会出现，不能单独作为香港的证据。

2026-12-03 的 Antigravity FAQ 已加入香港、澳门；中国大陆仍不在名单。

```sh
agycheck --deep
```

`--deep` 会读取本机 agy 的 OAuth 凭证，调用与 agy 相同的 `aicode.googleapis.com` 接口。它不跑模型，不消耗 Gemini/Antigravity 额度。凭证只发给 Google。

退出码：0 支持，1 不支持，2 未知或出错。

也可以装成 agy 插件，让 agy 自己诊断：

```sh
agy plugin install https://github.com/Jungley8/agy-region-check/tree/main/agy-plugin
```

插件包含一条 rule 和一个 skill。遇到 location 报错时，agy 会运行 `agycheck --deep`，读取 `detected_location`，并说明 Google 看到的地区。

## License

MIT. See `LICENSE`.
