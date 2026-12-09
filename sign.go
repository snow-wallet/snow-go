package snow

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
)

// SigningString is the text a request's signature covers: eight lines
// joined by "\n". timestamp is Unix time in milliseconds, target the path
// and query as sent, body the bytes sent (nil for none).
func SigningString(vaultID, keyID, timestamp, nonce, method, target string, body []byte) string {
	sum := sha512.Sum384(body)
	return strings.Join([]string{
		Scheme, vaultID, keyID, timestamp, nonce, method, target, hex.EncodeToString(sum[:]),
	}, "\n")
}

// sign sets the request's authentication headers.
func (c *Client) sign(req *http.Request, method, target string, body []byte) error {
	n := make([]byte, 16)
	if _, err := rand.Read(n); err != nil {
		return fmt.Errorf("snow: make a nonce: %w", err)
	}
	nonce := hex.EncodeToString(n)
	timestamp := strconv.FormatInt(c.now().UnixMilli(), 10)
	digest := sha512.Sum384([]byte(SigningString(c.vault, c.key, timestamp, nonce, method, target, body)))
	sig, err := ecdsa.SignASN1(rand.Reader, c.priv, digest[:])
	if err != nil {
		return fmt.Errorf("snow: sign the request: %w", err)
	}
	req.Header.Set(HeaderVault, c.vault)
	req.Header.Set(HeaderKey, c.key)
	req.Header.Set(HeaderTimestamp, timestamp)
	req.Header.Set(HeaderNonce, nonce)
	req.Header.Set(HeaderSignature, base64.StdEncoding.EncodeToString(sig))
	return nil
}

// ParsePrivateKey reads an API key's private half from PEM, as openssl
// writes it ("EC PRIVATE KEY", or PKCS #8 "PRIVATE KEY"). The key must be
// an unencrypted ECDSA P-384 key.
func ParsePrivateKey(pemBytes []byte) (*ecdsa.PrivateKey, error) {
	var block *pem.Block
	for rest := pemBytes; ; {
		block, rest = pem.Decode(rest)
		if block == nil {
			return nil, errors.New("snow: no private key in the PEM")
		}
		// openssl ecparam -genkey writes the curve's parameters first
		// unless -noout is given.
		if block.Type != "EC PARAMETERS" {
			break
		}
	}
	var key *ecdsa.PrivateKey
	switch block.Type {
	case "EC PRIVATE KEY":
		k, err := x509.ParseECPrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("snow: parse the private key: %w", err)
		}
		key = k
	case "PRIVATE KEY":
		k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("snow: parse the private key: %w", err)
		}
		ec, ok := k.(*ecdsa.PrivateKey)
		if !ok {
			return nil, errors.New("snow: the private key must be an ECDSA P-384 key")
		}
		key = ec
	case "ENCRYPTED PRIVATE KEY":
		return nil, errors.New("snow: the private key is encrypted; decrypt it first")
	default:
		return nil, fmt.Errorf("snow: the PEM holds a %q, not a private key", block.Type)
	}
	if key.Curve != elliptic.P384() {
		return nil, errors.New("snow: the private key must be an ECDSA P-384 key")
	}
	return key, nil
}

// LoadPrivateKey reads an API key's private half from a PEM file.
func LoadPrivateKey(path string) (*ecdsa.PrivateKey, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("snow: %w", err)
	}
	return ParsePrivateKey(raw)
}
