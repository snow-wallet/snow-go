package snow

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// The directions of a transfer.
const (
	DirectionIn  = "in"
	DirectionOut = "out"
)

// Transaction is one transfer of an asset into or out of an account, as
// Snow recorded it from the network. A network transaction that moves
// two assets is two of them with the same Hash.
type Transaction struct {
	// ID is the transfer's ID.
	ID string `json:"id"`
	// AccountID is the account's ID.
	AccountID string `json:"account_id"`
	// Network is the network's name.
	Network string `json:"network"`
	// Hash is the network transaction's hash.
	Hash string `json:"hash"`
	// Direction is DirectionIn or DirectionOut.
	Direction string `json:"direction"`
	// Asset is the asset's ticker, as the token reports it.
	Asset string `json:"asset"`
	// Contract is the token's contract or mint. Empty for the network's
	// coin.
	Contract string `json:"contract"`
	// Amount is in whole units, as a decimal.
	Amount string `json:"amount"`
	// Address is the account's address.
	Address string `json:"address"`
	// Counterparty is the other side's address. Empty when the network
	// names none.
	Counterparty string `json:"counterparty"`
	// Failed: the network transaction failed, and nothing moved.
	Failed bool `json:"failed"`
	// Flagged: Snow doesn't trust the transfer (a token it doesn't list
	// or holds for spam, a zero amount, a look-alike sender).
	Flagged bool `json:"flagged"`
	// TimeMillis is the network's time for the transaction, in Unix
	// milliseconds.
	TimeMillis int64 `json:"time"`
}

// Time is the network's time for the transaction.
func (t Transaction) Time() time.Time { return time.UnixMilli(t.TimeMillis) }

// TransactionFilter narrows a list of transactions. The zero value asks
// for every transfer of the vault, the latest recorded first.
type TransactionFilter struct {
	// AccountID asks for one account's transfers.
	AccountID string
	// Direction asks for DirectionIn or DirectionOut.
	Direction string
	// Network asks for one network's.
	Network string
	// Asset asks for the assets with this ticker.
	Asset string
	// From and To bound the network's time: at or after From, before To.
	From, To time.Time
	// After is a transaction's ID: only the transfers Snow recorded
	// after it, the earliest first.
	After string
}

// Transactions lists the transfers into and out of the vault's accounts,
// or with filter.AccountID one account's: GET /v1/transactions or
// GET /v1/accounts/{account_id}/transactions, every page. Any role may
// call it.
func (c *Client) Transactions(ctx context.Context, filter TransactionFilter) ([]Transaction, error) {
	var all []Transaction
	page := Page{}
	for {
		got, next, err := c.TransactionsPage(ctx, filter, page)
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

// TransactionsPage reads one page of transactions and the cursor of the
// page after it, empty on the last page.
func (c *Client) TransactionsPage(ctx context.Context, filter TransactionFilter, page Page) ([]Transaction, string, error) {
	target, q := "/v1/transactions", url.Values{}
	if filter.AccountID != "" {
		target = "/v1/accounts/" + url.PathEscape(filter.AccountID) + "/transactions"
	}
	for name, value := range map[string]string{"direction": filter.Direction, "network": filter.Network, "asset": filter.Asset, "after": filter.After} {
		if value != "" {
			q.Set(name, value)
		}
	}
	if !filter.From.IsZero() {
		q.Set("from", strconv.FormatInt(filter.From.UnixMilli(), 10))
	}
	if !filter.To.IsZero() {
		q.Set("to", strconv.FormatInt(filter.To.UnixMilli(), 10))
	}
	var out struct {
		Transactions []Transaction `json:"transactions"`
		NextCursor   string        `json:"next_cursor"`
	}
	if err := c.Call(ctx, http.MethodGet, page.with(target, q), nil, &out); err != nil {
		return nil, "", err
	}
	return out.Transactions, out.NextCursor, nil
}
