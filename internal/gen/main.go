// Command gen writes spec_gen.go from spec.json, the Snow API's
// specification: the response codes, header names, signature scheme, roles
// and limits. Run it from the repository's root (go generate does).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/format"
	"os"
	"strings"
)

type spec struct {
	Version string `json:"version"`
	Scheme  string `json:"scheme"`
	Headers struct {
		Vault, Key, Timestamp, Nonce, Signature string
		RequestID                               string `json:"request_id"`
		ServerTime                              string `json:"server_time"`
	} `json:"headers"`
	Limits struct {
		WindowSeconds int `json:"window_seconds"`
		MaxBodyBytes  int `json:"max_body_bytes"`
	} `json:"limits"`
	Roles []string `json:"roles"`
	Codes []struct {
		Code    int    `json:"code"`
		Name    string `json:"name"`
		Status  int    `json:"status"`
		Message string `json:"message"`
	} `json:"codes"`
}

// initialisms are written in capitals in Go names.
var initialisms = map[string]string{"ip": "IP", "api": "API", "id": "ID", "ok": "OK"}

func goName(snake string) string {
	var b strings.Builder
	for _, w := range strings.Split(snake, "_") {
		if up, ok := initialisms[w]; ok {
			b.WriteString(up)
		} else if w != "" {
			b.WriteString(strings.ToUpper(w[:1]) + w[1:])
		}
	}
	return b.String()
}

func main() {
	raw, err := os.ReadFile("spec.json")
	if err != nil {
		fail(err)
	}
	var s spec
	if err := json.Unmarshal(raw, &s); err != nil {
		fail(err)
	}
	if s.Scheme == "" || len(s.Codes) == 0 || s.Headers.Signature == "" {
		fail(fmt.Errorf("spec.json is incomplete"))
	}
	var b bytes.Buffer
	b.WriteString("// Code generated from spec.json by internal/gen. DO NOT EDIT.\n\npackage snow\n\n")
	fmt.Fprintf(&b, "// APIVersion is the API version this client speaks.\nconst APIVersion = %q\n\n", s.Version)
	fmt.Fprintf(&b, "// Scheme names the request signature scheme, the signing string's first line.\nconst Scheme = %q\n\n", s.Scheme)
	b.WriteString("// The request and response headers.\nconst (\n")
	for _, h := range [][2]string{
		{"HeaderVault", s.Headers.Vault}, {"HeaderKey", s.Headers.Key}, {"HeaderTimestamp", s.Headers.Timestamp},
		{"HeaderNonce", s.Headers.Nonce}, {"HeaderSignature", s.Headers.Signature},
		{"HeaderRequestID", s.Headers.RequestID}, {"HeaderServerTime", s.Headers.ServerTime},
	} {
		fmt.Fprintf(&b, "\t%s = %q\n", h[0], h[1])
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "// MaxBodyBytes is the largest request body Snow takes.\nconst MaxBodyBytes = %d\n\n", s.Limits.MaxBodyBytes)
	fmt.Fprintf(&b, "// TimestampWindowSeconds is how far a request's timestamp may be from Snow's time.\nconst TimestampWindowSeconds = %d\n\n", s.Limits.WindowSeconds)
	b.WriteString("// An API key's roles.\nconst (\n")
	for _, r := range s.Roles {
		fmt.Fprintf(&b, "\tRole%s = %q\n", goName(r), r)
	}
	b.WriteString(")\n\n// The response codes.\nconst (\n")
	for _, c := range s.Codes {
		doc := c.Message
		if doc == "" {
			doc = "The request succeeded."
		}
		fmt.Fprintf(&b, "\t// Code%s: %s (HTTP %d)\n\tCode%s Code = %d\n", goName(c.Name), doc, c.Status, goName(c.Name), c.Code)
	}
	b.WriteString(")\n\nvar codeNames = map[Code]string{\n")
	for _, c := range s.Codes {
		fmt.Fprintf(&b, "\tCode%s: %q,\n", goName(c.Name), c.Name)
	}
	b.WriteString("}\n")
	out, err := format.Source(b.Bytes())
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile("spec_gen.go", out, 0o644); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gen:", err)
	os.Exit(1)
}
