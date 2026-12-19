# App replay

Build: `/harness/run-rust.sh`

Passed: 80/83

Fallback rate: not reported by this build

## Distinct differences

| Cases | Id | Where | Kind |
| ---: | --- | --- | --- |
| 3 | `6b521040` | `body` | text |
| 1 | `5292d578` | `status` | 200→501 |
| 1 | `9f91c5a6` | `header cache-control` | missing key |
| 1 | `0da8054c` | `header content-type` | text |
| 1 | `7bcd38ab` | `status` | 404→501 |
| 1 | `7d1c7cd4` | `status` | 415→501 |
| 1 | `082b7342` | `header x-scan-id` | missing key |

## Failing cases

### 035-auth-api-price-card-id-swsh7-215

Arguments: `GET '/api/cards/price?id=swsh7-215'`

at status (200→501)

status:

```diff
expected 200, got 501
```

at header cache-control (missing key)

header cache-control:

```diff
- no-store
(missing)
```

at header content-type, line 1, column 1, char 0: expected "⟨a⟩pplication/json", got "⟨t⟩ext/plain; chars…"

header content-type:

```diff
- application/json
+ text/plain; charset=utf-8
```

at body, line 1, column 1, char 0: expected "⟨{⟩\"cached\":false,\"…", got "⟨N⟩ot implemented"

body:

```diff
- {"cached":false,"currency":"EUR","eur":600,"id":"swsh7-215","price":600,"unavailable":false,"usd":650}
+ Not implemented
```

### 036-auth-api-price-card-id-missing

Arguments: `GET '/api/cards/price?id=missing'`

at status (404→501)

status:

```diff
expected 404, got 501
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard not found", got "⟨N⟩ot implemented"

body:

```diff
- Card not found
+ Not implemented
```

### 059-scan-empty

Arguments: `POST /api/scan`

at status (415→501)

status:

```diff
expected 415, got 501
```

at header x-scan-id (missing key)

header x-scan-id:

```diff
- [..]
(missing)
```

at body, line 1, column 1, char 0: expected "⟨C⟩ard scan require…", got "⟨N⟩ot implemented"

body:

```diff
- Card scan requires multipart form data
+ Not implemented
```
