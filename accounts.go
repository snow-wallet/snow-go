package snow

import (
	"context"
	"net/http"
	"time"
)

// Account is one account of the vault.
type Account struct {
	// ID is the account's ID.
	ID string `json:"id"`
	// Label is the account's name in Snow.
	Label string `json:"label"`
	// CreatedAtMillis is when the account was created, in Unix
	// milliseconds.
	CreatedAtMillis int64 `json:"created_at"`
}

// CreatedAt is when the account was created.
func (a Account) CreatedAt() time.Time { return time.UnixMilli(a.CreatedAtMillis) }

// Accounts lists the vault's accounts, oldest first, without the archived
// ones: GET /v1/accounts. Any role may call it.
func (c *Client) Accounts(ctx context.Context) ([]Account, error) {
	var out struct {
		Accounts []Account `json:"accounts"`
	}
	if err := c.Call(ctx, http.MethodGet, "/v1/accounts", nil, &out); err != nil {
		return nil, err
	}
	return out.Accounts, nil
}
