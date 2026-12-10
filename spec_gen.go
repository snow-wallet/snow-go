// Code generated from spec.json by internal/gen. DO NOT EDIT.

package snow

// APIVersion is the API version this client speaks.
const APIVersion = "v1"

// Scheme names the request signature scheme, the signing string's first line.
const Scheme = "SNOW1-ECDSA-P384-SHA384"

// The request and response headers.
const (
	HeaderVault      = "Snow-Vault-Id"
	HeaderKey        = "Snow-Key-Id"
	HeaderTimestamp  = "Snow-Timestamp"
	HeaderNonce      = "Snow-Nonce"
	HeaderSignature  = "Snow-Signature"
	HeaderRequestID  = "Snow-Request-Id"
	HeaderServerTime = "Snow-Server-Time"
)

// MaxBodyBytes is the largest request body Snow takes.
const MaxBodyBytes = 1048576

// TimestampWindowSeconds is how far a request's timestamp may be from Snow's time.
const TimestampWindowSeconds = 30

// An API key's roles.
const (
	RoleRead  = "read"
	RoleWrite = "write"
)

// The response codes.
const (
	// CodeOK: The request succeeded. (HTTP 200)
	CodeOK Code = 0
	// CodeInvalidRequest: The request is not valid. (HTTP 400)
	CodeInvalidRequest Code = 1000
	// CodeNotFound: No such endpoint. (HTTP 404)
	CodeNotFound Code = 1001
	// CodeMethodNotAllowed: This endpoint does not take this method. (HTTP 405)
	CodeMethodNotAllowed Code = 1002
	// CodeRateLimited: Too many requests. (HTTP 429)
	CodeRateLimited Code = 1003
	// CodeBodyTooLarge: The request body is too large. (HTTP 413)
	CodeBodyTooLarge Code = 1004
	// CodeAuthHeaders: An authentication header is missing or malformed. (HTTP 401)
	CodeAuthHeaders Code = 2000
	// CodeAuthFailed: The key, vault or signature is wrong. (HTTP 401)
	CodeAuthFailed Code = 2001
	// CodeTimestampOutOfWindow: The timestamp is too far from Snow's time. (HTTP 401)
	CodeTimestampOutOfWindow Code = 2002
	// CodeNonceReused: This nonce was already used. (HTTP 401)
	CodeNonceReused Code = 2003
	// CodeKeyRevoked: This API key is revoked. (HTTP 401)
	CodeKeyRevoked Code = 2004
	// CodeIPNotAllowed: This address is not on the key's allowlist. (HTTP 403)
	CodeIPNotAllowed Code = 2005
	// CodeAPIAccessOff: API access is off for this vault. (HTTP 403)
	CodeAPIAccessOff Code = 2006
	// CodeRoleNotAllowed: This key's role does not allow this. (HTTP 403)
	CodeRoleNotAllowed Code = 2007
	// CodeVaultUnavailable: This vault is not available. (HTTP 403)
	CodeVaultUnavailable Code = 2008
	// CodeKeyPending: This API key is waiting for the owner's approval. (HTTP 401)
	CodeKeyPending Code = 2009
	// CodeKeyMemberGone: The member who added this key can no longer sign in the vault. (HTTP 403)
	CodeKeyMemberGone Code = 2010
	// CodeAccountNotFound: No such account. (HTTP 404)
	CodeAccountNotFound Code = 3000
	// CodeTransactionNotFound: No such transaction. (HTTP 404)
	CodeTransactionNotFound Code = 3001
	// CodeQuoteNotFound: No such quote. (HTTP 404)
	CodeQuoteNotFound Code = 3002
	// CodeQuoteExpired: This quote expired. (HTTP 409)
	CodeQuoteExpired Code = 3003
	// CodeQuoteUsed: This quote was already used. (HTTP 409)
	CodeQuoteUsed Code = 3004
	// CodeRequestNotFound: No such request. (HTTP 404)
	CodeRequestNotFound Code = 3005
	// CodeUnprocessable: The request can't be done. (HTTP 422)
	CodeUnprocessable Code = 4000
	// CodePriceMoved: The price moved past the slippage. (HTTP 409)
	CodePriceMoved Code = 4001
	// CodePolicyRefused: The vault's policy refused this. (HTTP 403)
	CodePolicyRefused Code = 4002
	// CodeVaultFrozen: The vault is frozen. (HTTP 403)
	CodeVaultFrozen Code = 4003
	// CodeNoRoute: No provider offers this swap. (HTTP 422)
	CodeNoRoute Code = 4004
	// CodeInternal: Something went wrong. Try again. (HTTP 500)
	CodeInternal Code = 9000
	// CodeUnavailable: A service Snow depends on failed. Try again. (HTTP 503)
	CodeUnavailable Code = 9001
)

var codeNames = map[Code]string{
	CodeOK:                   "ok",
	CodeInvalidRequest:       "invalid_request",
	CodeNotFound:             "not_found",
	CodeMethodNotAllowed:     "method_not_allowed",
	CodeRateLimited:          "rate_limited",
	CodeBodyTooLarge:         "body_too_large",
	CodeAuthHeaders:          "auth_headers",
	CodeAuthFailed:           "auth_failed",
	CodeTimestampOutOfWindow: "timestamp_out_of_window",
	CodeNonceReused:          "nonce_reused",
	CodeKeyRevoked:           "key_revoked",
	CodeIPNotAllowed:         "ip_not_allowed",
	CodeAPIAccessOff:         "api_access_off",
	CodeRoleNotAllowed:       "role_not_allowed",
	CodeVaultUnavailable:     "vault_unavailable",
	CodeKeyPending:           "key_pending",
	CodeKeyMemberGone:        "key_member_gone",
	CodeAccountNotFound:      "account_not_found",
	CodeTransactionNotFound:  "transaction_not_found",
	CodeQuoteNotFound:        "quote_not_found",
	CodeQuoteExpired:         "quote_expired",
	CodeQuoteUsed:            "quote_used",
	CodeRequestNotFound:      "request_not_found",
	CodeUnprocessable:        "unprocessable",
	CodePriceMoved:           "price_moved",
	CodePolicyRefused:        "policy_refused",
	CodeVaultFrozen:          "vault_frozen",
	CodeNoRoute:              "no_route",
	CodeInternal:             "internal",
	CodeUnavailable:          "unavailable",
}
