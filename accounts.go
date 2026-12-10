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
// ones: GET /v1/accounts, every page. Any role may call it.
func (c *Client) Accounts(ctx context.Context) ([]Account, error) {
	var all []Account
	page := Page{}
	for {
		got, next, err := c.AccountsPage(ctx, page)
		if err != nil {
			return nil, err
		}
		all = append(all, got...)
		if next == "" {
			return all, nil
		}
		page.Cursor = next
	}
}

// AccountsPage reads one page of the vault's accounts and the cursor of
// the page after it, empty on the last page.
func (c *Client) AccountsPage(ctx context.Context, page Page) ([]Account, string, error) {
	var out struct {
		Accounts   []Account `json:"accounts"`
		NextCursor string    `json:"next_cursor"`
	}
	if err := c.Call(ctx, http.MethodGet, page.on("/v1/accounts"), nil, &out); err != nil {
		return nil, "", err
	}
	return out.Accounts, out.NextCursor, nil
}
