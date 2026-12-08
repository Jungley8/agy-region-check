# Antigravity region check

When a request fails with `FAILED_PRECONDITION (code 400): User location is not supported for the API use.`, use the `agy-region-check` skill. The proxy exit is in an unsupported region. Do not guess the region from the node name.

The skill uses the `agycheck` CLI:

```sh
agycheck --deep --json
```

`--deep` does not run a model and does not use Gemini or Antigravity tokens.
