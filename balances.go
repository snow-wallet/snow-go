package snow

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// Balance is what an account holds of one asset on one network, added up
// over the account's addresses there.
type Balance struct {
	// AccountID is the account's ID.
	AccountID string `json:"account_id"`
	// Network is the network's name.
	Network string `json:"network"`
	// Asset is the asset's ticker.
	Asset string `json:"asset"`
	// Contract is the token's contract, mint or denom. Empty for the
	// network's coin.
	Contract string `json:"contract"`
	// Amount is the amount held, in whole units, as a decimal.
	Amount string `json:"amount"`
	// AsOfMillis is when Snow read the balance, in Unix milliseconds.
	AsOfMillis int64 `json:"as_of"`
}

// AsOf is when Snow read the balance.
func (b Balance) AsOf() time.Time { return time.UnixMilli(b.AsOfMillis) }

// UnreadBalance names a network Snow couldn't read for an account. What
// the account holds there is not among the balances.
type UnreadBalance struct {
	AccountID string `json:"account_id"`
	Network   string `json:"network"`
}

// BalanceFilter narrows a list of balances. The zero value asks for
// every balance of the vault.
type BalanceFilter struct {
	// AccountID asks for one account's balances.
	AccountID string
	// Network asks for one network's.
	Network string
	// Asset asks for the assets with this ticker.
	Asset string
}

// Balances is a list of balances.
type Balances struct {
	// Balances are ordered by account (oldest first), then network, then
	// asset. Zero balances are left out.
	Balances []Balance `json:"balances"`
	// Unavailable are the networks Snow couldn't read.
	Unavailable []UnreadBalance `json:"unavailable"`
	// NextCursor is the cursor of the page after, empty on the last page.
	NextCursor string `json:"next_cursor"`
}

// Balances lists what the vault's accounts hold, or with
// filter.AccountID one account: GET /v1/balances or
// GET /v1/accounts/{account_id}/balances, every page. Any role may call
// it.
func (c *Client) Balances(ctx context.Context, filter BalanceFilter) (*Balances, error) {
	all := &Balances{}
	seen := map[UnreadBalance]bool{}
	page := Page{}
	for {
		got, err := c.BalancesPage(ctx, filter, page)
		if err != nil {
			return nil, err
		}
		all.Balances = append(all.Balances, got.Balances...)
		for _, u := range got.Unavailable {
			if !seen[u] {
				seen[u] = true
				all.Unavailable = append(all.Unavailable, u)
			}
		}
		if got.NextCursor == "" {
			return all, nil
		}
		page.Cursor = got.NextCursor
	}
}

// BalancesPage reads one page of balances. A page can hold fewer than
// its limit, or none, and still have a next page.
func (c *Client) BalancesPage(ctx context.Context, filter BalanceFilter, page Page) (*Balances, error) {
	target, q := "/v1/balances", url.Values{}
	if filter.AccountID != "" {
		target = "/v1/accounts/" + url.PathEscape(filter.AccountID) + "/balances"
	}
	if filter.Network != "" {
		q.Set("network", filter.Network)
	}
	if filter.Asset != "" {
		q.Set("asset", filter.Asset)
	}
	out := &Balances{}
	if err := c.Call(ctx, http.MethodGet, page.with(target, q), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
