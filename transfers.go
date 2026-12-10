package snow

import (
	"context"
	"net/http"
)

// PartyAccount is a transfer's source or destination that is an account
// of the vault.
const PartyAccount = "account"

// Party is where a transfer comes from or goes.
type Party struct {
	// Type is PartyAccount.
	Type string `json:"type"`
	// ID is the account's ID.
	ID string `json:"id"`
}

// AccountParty is the vault's account with this ID.
func AccountParty(id string) Party { return Party{Type: PartyAccount, ID: id} }

// Transfer asks for an asset to move between two accounts of the vault.
type Transfer struct {
	// Asset is what to transfer and Amount how much, in whole units, as
	// a decimal.
	Asset  AssetRef `json:"asset"`
	Amount string   `json:"amount"`
	// Source and Destination are accounts of the vault.
	Source      Party `json:"source"`
	Destination Party `json:"destination"`
	// Reference is your name for the transfer. A reference already used
	// answers with the transfer it made, and makes nothing.
	Reference string `json:"reference,omitempty"`
}

// Transfer makes a transfer: POST /v1/transfers. The key needs the write
// role.
func (c *Client) Transfer(ctx context.Context, t Transfer) (*Request, error) {
	out := &Request{}
	if err := c.Call(ctx, http.MethodPost, "/v1/transfers", t, out); err != nil {
		return nil, err
	}
	return out, nil
}
