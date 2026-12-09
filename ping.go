package snow

import (
	"context"
	"net/http"
	"time"
)

// Pong is the answer to Ping.
type Pong struct {
	// Message is "pong".
	Message string `json:"message"`
	// VaultID and KeyID are the vault and key the request was signed for.
	VaultID string `json:"vault_id"`
	KeyID   string `json:"key_id"`
	// Role is the key's role: RoleRead or RoleWrite.
	Role string `json:"role"`
	// TimeMillis is Snow's time, in Unix milliseconds.
	TimeMillis int64 `json:"time"`
}

// Time is Snow's time when it answered.
func (p *Pong) Time() time.Time { return time.UnixMilli(p.TimeMillis) }

// Ping checks that the key works: GET /v1/ping. Any role may call it.
func (c *Client) Ping(ctx context.Context) (*Pong, error) {
	var out Pong
	if err := c.Call(ctx, http.MethodGet, "/v1/ping", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
