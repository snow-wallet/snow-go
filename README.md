# snow-go

The Go client for the [Snow API](https://docs.snowsign.io).

```sh
go get github.com/snow-wallet/snow-go
```

## Use

A client acts for one vault with one API key. Generate the key, add its public half in the vault's Connections, and have the owner approve it in Snow Signer ([API keys](https://docs.snowsign.io/keys/)).

```go
package main

import (
	"context"
	"fmt"
	"log"

	snow "github.com/snow-wallet/snow-go"
)

func main() {
	key, err := snow.LoadPrivateKey("snow-api-key.pem")
	if err != nil {
		log.Fatal(err)
	}
	client, err := snow.New(
		"0b7d1c9e-6f0a-4a53-9d0e-3c1f6a2b8e41", // vault ID
		"5e2f8a34-1c7b-4d9e-8f60-2a9b7c4d1e03", // key ID
		key,
	)
	if err != nil {
		log.Fatal(err)
	}
	pong, err := client.Ping(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(pong.Message, pong.Role)
}
```

| Method | Endpoint |
|---|---|
| `client.Ping(ctx)` | [`GET /v1/ping`](https://docs.snowsign.io/reference/ping/) |
| `client.Accounts(ctx)` | [`GET /v1/accounts`](https://docs.snowsign.io/reference/accounts/), every page |
| `client.AccountsPage(ctx, page)` | [`GET /v1/accounts`](https://docs.snowsign.io/reference/accounts/), one page |
| `client.Balances(ctx, filter)` | [`GET /v1/balances`](https://docs.snowsign.io/reference/balances/), every page. With `filter.AccountID`, [one account's](https://docs.snowsign.io/reference/accounts/balances/) |
| `client.BalancesPage(ctx, filter, page)` | The same, one page |
| `client.Transactions(ctx, filter)` | [`GET /v1/transactions`](https://docs.snowsign.io/reference/transactions/), every page. With `filter.AccountID`, [one account's](https://docs.snowsign.io/reference/accounts/transactions/) |
| `client.TransactionsPage(ctx, filter, page)` | The same, one page |
| `client.QuoteSwap(ctx, request)` | [`POST /v1/swaps/quote`](https://docs.snowsign.io/reference/swaps/quote/) |
| `client.Swap(ctx, request)` | [`POST /v1/swaps`](https://docs.snowsign.io/reference/swaps/). Needs the write role |
| `client.Transfer(ctx, transfer)` | [`POST /v1/transfers`](https://docs.snowsign.io/reference/transfers/). Needs the write role |
| `client.Request(ctx, id)` | [`GET /v1/requests/{request_id}`](https://docs.snowsign.io/reference/requests/) |

A list comes in [pages](https://docs.snowsign.io/pagination/). The plain method reads them all; the `Page` one takes `snow.Page{Limit, Cursor}` and returns the next page's cursor, empty on the last.

Timestamps are Unix milliseconds (`CreatedAtMillis`), with a `time.Time` beside each (`CreatedAt()`).

Options: `snow.WithBaseURL`, `snow.WithHTTPClient`, `snow.WithUserAgent`.

## Errors

A request Snow refuses returns a `*snow.Error` with Snow's [response code](https://docs.snowsign.io/codes/), its message, the HTTP status and the request ID.

```go
_, err := client.Ping(ctx)
if errors.Is(err, snow.CodeRateLimited) {
	// wait and retry
}
var e *snow.Error
if errors.As(err, &e) {
	log.Printf("%s (request %s)", e.Message, e.RequestID)
}
```

## Endpoints without a method

`Call` sends any signed request, for an endpoint newer than this version:

```go
var out map[string]any
err := client.Call(ctx, http.MethodGet, "/v1/ping", nil, &out)
```

## Versions

This module has its own [semantic versions](https://semver.org), apart from Snow's releases. A Snow release that changes the API brings a new version here: a patch for wording, a minor version for additions. See [CHANGELOG.md](CHANGELOG.md).

`spec.json` is the API's specification as Snow publishes it; `spec_gen.go` is generated from it (`scripts/generate`). Run the tests with `scripts/test`.
