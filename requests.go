package snow

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// The kinds of request.
const (
	RequestTransfer = "transfer"
	RequestApproval = "approval"
	RequestSwap     = "swap"
)

// The statuses of a request.
const (
	// StatusPending: waiting to start, for approvals, for a member's
	// device, or for the step before it.
	StatusPending = "pending"
	// StatusQueued: waiting behind another transaction from the same
	// address.
	StatusQueued = "queued"
	// StatusExecuting: being signed, or sent and not yet final.
	StatusExecuting = "executing"
	StatusCompleted = "completed"
	StatusFailed    = "failed"
	// StatusRejected: declined; it will not run.
	StatusRejected = "rejected"
)

// AssetRef names an asset: a network and, for a token, its contract.
type AssetRef struct {
	// Network is the network's name.
	Network string `json:"network"`
	// Contract is the token's contract, mint or denom. Nil for the
	// network's coin.
	Contract *string `json:"contract"`
}

// Coin is a network's own coin.
func Coin(network string) AssetRef { return AssetRef{Network: network} }

// Token is a token on a network, by its contract, mint or denom.
func Token(network, contract string) AssetRef {
	return AssetRef{Network: network, Contract: &contract}
}

// Request is a transfer, or one step of a swap, made over the API.
type Request struct {
	// ID is the request's ID.
	ID string `json:"id"`
	// Kind is RequestTransfer, RequestApproval or RequestSwap.
	Kind string `json:"kind"`
	// Status is one of the Status constants.
	Status string `json:"status"`
	// Summary says what the request does.
	Summary string `json:"summary"`
	// Network is the network its transaction is on.
	Network string `json:"network"`
	// Hash is the network transaction's hash. Empty until it was sent.
	Hash string `json:"hash"`
	// Error says why it failed.
	Error string `json:"error"`
	// Reference is the transfer's reference.
	Reference string `json:"reference"`
	// CreatedAtMillis and UpdatedAtMillis are in Unix milliseconds.
	CreatedAtMillis int64 `json:"created_at"`
	UpdatedAtMillis int64 `json:"updated_at"`
}

// CreatedAt is when the request was made.
func (r Request) CreatedAt() time.Time { return time.UnixMilli(r.CreatedAtMillis) }

// UpdatedAt is when the request last changed.
func (r Request) UpdatedAt() time.Time { return time.UnixMilli(r.UpdatedAtMillis) }

// Done reports whether the request will change no more.
func (r Request) Done() bool {
	return r.Status == StatusCompleted || r.Status == StatusFailed || r.Status == StatusRejected
}

// Request reads a request made over the API: GET
// /v1/requests/{request_id}. Any role may call it.
func (c *Client) Request(ctx context.Context, id string) (*Request, error) {
	out := &Request{}
	if err := c.Call(ctx, http.MethodGet, "/v1/requests/"+url.PathEscape(id), nil, out); err != nil {
		return nil, err
	}
	return out, nil
}
