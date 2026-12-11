package snow

import (
	"context"
	"net/http"
	"time"
)

// SwapQuoteRequest asks what a spot swap would give.
type SwapQuoteRequest struct {
	// AccountID is the account that pays.
	AccountID string `json:"account_id"`
	// From is the asset to swap and To the asset to receive.
	From AssetRef `json:"from"`
	To   AssetRef `json:"to"`
	// Amount of From, in whole units. Leave it empty with Max.
	Amount string `json:"amount,omitempty"`
	// Max swaps the most the account can.
	Max bool `json:"max,omitempty"`
	// ToAccountID is the account that receives. Empty: AccountID.
	ToAccountID string `json:"to_account_id,omitempty"`
	// ToAddress is an address outside the vault that receives, on To's
	// network, in place of an account. Only NEAR Intents delivers there.
	ToAddress string `json:"to_address,omitempty"`
}

// SwapOffer is one provider's offer for a swap.
type SwapOffer struct {
	Provider string `json:"provider"`
	// AmountOut is what is expected to arrive, in whole units.
	AmountOut string `json:"amount_out"`
	// In US dollars. Empty where Snow has no price.
	AmountInUSD  string `json:"amount_in_usd"`
	AmountOutUSD string `json:"amount_out_usd"`
	FeeUSD       string `json:"fee_usd"`
	// Seconds is how long the swap is expected to take.
	Seconds int `json:"seconds"`
	// Steps are what the vault signs, in order: transactions, or for a
	// swap by signed order, messages.
	Steps []string `json:"steps"`
	// NetworkFee is what the steps cost, in whole units of the source
	// network's coin. Empty where Snow doesn't know.
	NetworkFee string `json:"network_fee"`
	// NetworkFeeUSD is NetworkFee in US dollars: "0" for a swap the vault
	// only signs messages for. Empty where Snow has no price.
	NetworkFeeUSD string `json:"network_fee_usd"`
	// FeeShort: the account lacks the source network's coin to pay the
	// network fee.
	FeeShort bool `json:"fee_short"`
}

// SwapUnavailable is a provider that doesn't offer a swap, and why.
type SwapUnavailable struct {
	Provider string `json:"provider"`
	Reason   string `json:"reason"`
}

// SwapQuote is a quote for a swap. It makes the swap once, until it
// expires.
type SwapQuote struct {
	QuoteID         string `json:"quote_id"`
	ExpiresAtMillis int64  `json:"expires_at"`
	// Amount is the amount of the source asset the quote is for.
	Amount string `json:"amount"`
	// Offers are the providers that make the swap, the best first.
	Offers      []SwapOffer       `json:"offers"`
	Unavailable []SwapUnavailable `json:"unavailable"`
}

// ExpiresAt is when the quote expires.
func (q SwapQuote) ExpiresAt() time.Time { return time.UnixMilli(q.ExpiresAtMillis) }

// QuoteSwap quotes a swap: POST /v1/swaps/quote. Any role may call it.
// When no provider offers the swap the error's code is CodeNoRoute, and
// the *Error's Data is a SwapQuote whose Unavailable says why.
func (c *Client) QuoteSwap(ctx context.Context, r SwapQuoteRequest) (*SwapQuote, error) {
	out := &SwapQuote{}
	if err := c.Call(ctx, http.MethodPost, "/v1/swaps/quote", r, out); err != nil {
		return nil, err
	}
	return out, nil
}

// SwapRequest makes the swap a quote offered.
type SwapRequest struct {
	QuoteID string `json:"quote_id"`
	// Provider is one of the quote's offers. Empty: the best.
	Provider string `json:"provider,omitempty"`
	// SlippageBps is the slippage the swap tolerates, in basis points.
	SlippageBps int `json:"slippage_bps"`
	// OrderExpirySecs is how long a swap by signed order stays open to be
	// filled, in seconds (120 to 1800). Zero: 1800. Other swaps ignore it.
	OrderExpirySecs int `json:"order_expiry_secs,omitempty"`
}

// Swap is a swap that was made.
type Swap struct {
	Provider string `json:"provider"`
	// AmountOut is what the swap expects to arrive and MinOut the least
	// it accepts, in whole units.
	AmountOut string `json:"amount_out"`
	MinOut    string `json:"min_out"`
	// Requests are the swap's steps, in order: token approvals where it
	// needs them, then the swap.
	Requests []Request `json:"requests"`
}

// Swap makes a swap: POST /v1/swaps. The key needs the write role. When
// the price moved past the slippage nothing is made and the error's code
// is CodePriceMoved; the quote can be used again until it expires.
func (c *Client) Swap(ctx context.Context, r SwapRequest) (*Swap, error) {
	out := &Swap{}
	if err := c.Call(ctx, http.MethodPost, "/v1/swaps", r, out); err != nil {
		return nil, err
	}
	return out, nil
}
