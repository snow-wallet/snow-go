package snow

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

const (
	testVault = "0b7d1c9e-6f0a-4a53-9d0e-3c1f6a2b8e41"
	testKey   = "5e2f8a34-1c7b-4d9e-8f60-2a9b7c4d1e03"
)

// server checks a request the way the API's reference describes it and
// answers with reply, or an auth_failed envelope.
func server(t *testing.T, pub *ecdsa.PublicKey, reply func(w http.ResponseWriter, r *http.Request, body []byte)) *httptest.Server {
	t.Helper()
	nonceForm := regexp.MustCompile(`^[A-Za-z0-9_-]{16,64}$`)
	tsForm := regexp.MustCompile(`^[0-9]{13}$`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		w.Header().Set(HeaderRequestID, "req-1")
		h := r.Header
		text := SigningString(h.Get(HeaderVault), h.Get(HeaderKey), h.Get(HeaderTimestamp), h.Get(HeaderNonce), r.Method, r.URL.RequestURI(), body)
		digest := sha512.Sum384([]byte(text))
		sig, err := base64.StdEncoding.DecodeString(h.Get(HeaderSignature))
		ok := err == nil && h.Get(HeaderVault) == testVault && h.Get(HeaderKey) == testKey &&
			nonceForm.MatchString(h.Get(HeaderNonce)) && tsForm.MatchString(h.Get(HeaderTimestamp)) &&
			ecdsa.VerifyASN1(pub, digest[:], sig)
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"success":false,"code":2001,"error":"The key, vault or signature is wrong."}`))
			return
		}
		reply(w, r, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestPing(t *testing.T) {
	key := newKey(t)
	srv := server(t, &key.PublicKey, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/ping" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		if !strings.Contains(r.Header.Get("User-Agent"), "snow-go/"+Version) {
			t.Errorf("User-Agent %q", r.Header.Get("User-Agent"))
		}
		_, _ = w.Write([]byte(`{"success":true,"code":0,"data":{"message":"pong","vault_id":"` + testVault + `","key_id":"` + testKey + `","role":"read","time":1796840030726}}`))
	})
	c, err := New(testVault, testKey, key, WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	pong, err := c.Ping(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if pong.Message != "pong" || pong.VaultID != testVault || pong.KeyID != testKey || pong.Role != RoleRead || pong.Time().UnixMilli() != 1796840030726 {
		t.Fatalf("pong %+v", pong)
	}
}

func TestCallSignsQueryAndBody(t *testing.T) {
	key := newKey(t)
	srv := server(t, &key.PublicKey, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.RequestURI() != "/v1/things?a=1&b=x%20y" || string(body) != `{"n":1}` || r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("got %s %q %q", r.URL.RequestURI(), body, r.Header.Get("Content-Type"))
		}
		_, _ = w.Write([]byte(`{"success":true,"code":0,"data":{"ok":true}}`))
	})
	c, _ := New(testVault, testKey, key, WithBaseURL(srv.URL))
	var out struct {
		OK bool `json:"ok"`
	}
	if err := c.Call(context.Background(), http.MethodPost, "/v1/things?a=1&b=x%20y", map[string]int{"n": 1}, &out); err != nil || !out.OK {
		t.Fatalf("call: %v %+v", err, out)
	}
}

func TestErrors(t *testing.T) {
	key := newKey(t)
	srv := server(t, &key.PublicKey, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		switch r.URL.Path {
		case "/v1/limited":
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"success":false,"code":1003,"error":"Too many requests."}`))
		case "/v1/newer":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"success":false,"code":4321,"error":"Something new."}`))
		default:
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`<html>bad gateway</html>`))
		}
	})
	c, _ := New(testVault, testKey, key, WithBaseURL(srv.URL))
	ctx := context.Background()

	err := c.Call(ctx, http.MethodGet, "/v1/limited", nil, nil)
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeRateLimited || e.Status != 429 || e.RequestID != "req-1" || e.Message != "Too many requests." {
		t.Fatalf("rate limited: %v", err)
	}
	if !errors.Is(err, CodeRateLimited) || errors.Is(err, CodeAuthFailed) || CodeOf(err) != CodeRateLimited {
		t.Fatalf("errors.Is on %v", err)
	}
	if got := err.Error(); !strings.Contains(got, "rate_limited (1003)") {
		t.Fatalf("text %q", got)
	}

	err = c.Call(ctx, http.MethodGet, "/v1/newer", nil, nil)
	if CodeOf(err) != Code(4321) || !strings.Contains(err.Error(), "code_4321") {
		t.Fatalf("newer code: %v", err)
	}
	err = c.Call(ctx, http.MethodGet, "/v1/proxy", nil, nil)
	if !errors.As(err, &e) || e.Code != CodeUnknown || e.Status != 502 {
		t.Fatalf("not an envelope: %v", err)
	}

	// Another key's signature is refused.
	other, _ := New(testVault, testKey, newKey(t), WithBaseURL(srv.URL))
	if _, err := other.Ping(ctx); !errors.Is(err, CodeAuthFailed) {
		t.Fatalf("wrong key: %v", err)
	}
}

func TestNewRefuses(t *testing.T) {
	key := newKey(t)
	p256, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	for name, f := range map[string]func() error{
		"uppercase vault": func() error { _, err := New(strings.ToUpper(testVault), testKey, key); return err },
		"key not a uuid":  func() error { _, err := New(testVault, "key", key); return err },
		"nil key":         func() error { _, err := New(testVault, testKey, nil); return err },
		"P-256 key":       func() error { _, err := New(testVault, testKey, p256); return err },
		"base with path": func() error {
			_, err := New(testVault, testKey, key, WithBaseURL("https://api.snowsign.io/v1"))
			return err
		},
		"base no scheme": func() error { _, err := New(testVault, testKey, key, WithBaseURL("api.snowsign.io")); return err },
	} {
		if f() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	c, _ := New(testVault, testKey, key)
	if err := c.Call(context.Background(), http.MethodPost, "/v1/x", strings.Repeat("a", MaxBodyBytes), nil); err == nil {
		t.Error("an oversized body was sent")
	}
	if err := c.Call(context.Background(), http.MethodGet, "v1/ping", nil, nil); err == nil {
		t.Error("a target without / was sent")
	}
}

func TestParsePrivateKey(t *testing.T) {
	key := newKey(t)
	sec1, _ := x509.MarshalECPrivateKey(key)
	pkcs8, _ := x509.MarshalPKCS8PrivateKey(key)
	for name, block := range map[string]*pem.Block{
		"SEC 1":   {Type: "EC PRIVATE KEY", Bytes: sec1},
		"PKCS #8": {Type: "PRIVATE KEY", Bytes: pkcs8},
	} {
		got, err := ParsePrivateKey(pem.EncodeToMemory(block))
		if err != nil || !got.Equal(key) {
			t.Errorf("%s: %v", name, err)
		}
	}
	p256, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	small, _ := x509.MarshalECPrivateKey(p256)
	pub, _ := x509.MarshalPKIXPublicKey(&key.PublicKey)
	for name, in := range map[string][]byte{
		"P-256":      pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: small}),
		"public key": pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pub}),
		"encrypted":  pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: pkcs8}),
		"not PEM":    []byte("hello"),
	} {
		if _, err := ParsePrivateKey(in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A key made with the documented openssl commands loads, and openssl
// verifies what the client signs.
func TestOpenSSL(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("no openssl")
	}
	dir := t.TempDir()
	priv, pub := filepath.Join(dir, "snow-api-key.pem"), filepath.Join(dir, "snow-api-key.pub")
	run := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("openssl", args...).CombinedOutput(); err != nil {
			t.Fatalf("openssl %v: %v\n%s", args, err, out)
		}
	}
	run("ecparam", "-name", "secp384r1", "-genkey", "-noout", "-out", priv)
	run("ec", "-in", priv, "-pubout", "-out", pub)
	key, err := LoadPrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := New(testVault, testKey, key)
	req, _ := http.NewRequest(http.MethodGet, "https://api.snowsign.io/v1/ping", nil)
	if err := c.sign(req, http.MethodGet, "/v1/ping", nil); err != nil {
		t.Fatal(err)
	}
	text := SigningString(testVault, testKey, req.Header.Get(HeaderTimestamp), req.Header.Get(HeaderNonce), http.MethodGet, "/v1/ping", nil)
	sig, _ := base64.StdEncoding.DecodeString(req.Header.Get(HeaderSignature))
	textFile, sigFile := filepath.Join(dir, "text"), filepath.Join(dir, "sig")
	_ = os.WriteFile(textFile, []byte(text), 0o600)
	_ = os.WriteFile(sigFile, sig, 0o600)
	run("dgst", "-sha384", "-verify", pub, "-signature", sigFile, textFile)
}

// spec_gen.go is what internal/gen writes from spec.json.
func TestGeneratedIsCurrent(t *testing.T) {
	before, err := os.ReadFile("spec_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.WriteFile("spec_gen.go", before, 0o644) })
	if out, err := exec.Command("go", "run", "./internal/gen").CombinedOutput(); err != nil {
		t.Fatalf("gen: %v\n%s", err, out)
	}
	after, _ := os.ReadFile("spec_gen.go")
	if string(before) != string(after) {
		t.Fatal("spec_gen.go is stale: run go generate")
	}
	var s struct {
		Codes []struct {
			Code int
			Name string
		}
	}
	raw, _ := os.ReadFile("spec.json")
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	for _, c := range s.Codes {
		if Code(c.Code).String() != c.Name {
			t.Errorf("code %d is %q, want %q", c.Code, Code(c.Code), c.Name)
		}
	}
}

func TestAccounts(t *testing.T) {
	key := newKey(t)
	// Three pages: the client follows next_cursor to the last.
	pages := map[string]string{
		"/v1/accounts":                     `{"accounts":[{"id":"7c1e5b2a-9d43-4f0e-8a6b-2f3c4d5e6f70","label":"Main","created_at":1765300000000}],"next_cursor":"b25l"}`,
		"/v1/accounts?cursor=b25l":         `{"accounts":[{"id":"8d2f6c3b-0e54-4a1f-9b7c-3a4d5e6f7081","label":"Desk","created_at":1765300001500}],"next_cursor":"dHdv"}`,
		"/v1/accounts?cursor=dHdv":         `{"accounts":[],"next_cursor":null}`,
		"/v1/accounts?limit=1":             `{"accounts":[{"id":"7c1e5b2a-9d43-4f0e-8a6b-2f3c4d5e6f70","label":"Main","created_at":1765300000000}],"next_cursor":"b25l"}`,
		"/v1/accounts?cursor=b25l&limit=1": `{"accounts":[{"id":"8d2f6c3b-0e54-4a1f-9b7c-3a4d5e6f7081","label":"Desk","created_at":1765300001500}]}`,
	}
	var asked []string
	srv := server(t, &key.PublicKey, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		data, ok := pages[r.URL.RequestURI()]
		if r.Method != http.MethodGet || !ok {
			t.Errorf("got %s %s", r.Method, r.URL.RequestURI())
		}
		asked = append(asked, r.URL.RequestURI())
		_, _ = w.Write([]byte(`{"success":true,"code":0,"data":` + data + `}`))
	})
	c, _ := New(testVault, testKey, key, WithBaseURL(srv.URL))
	got, err := c.Accounts(context.Background())
	if err != nil || len(got) != 2 || len(asked) != 3 {
		t.Fatalf("accounts: %v %+v from %v", err, got, asked)
	}
	if got[0].ID != "7c1e5b2a-9d43-4f0e-8a6b-2f3c4d5e6f70" || got[0].Label != "Main" || got[0].CreatedAtMillis != 1765300000000 ||
		got[1].Label != "Desk" || got[1].CreatedAt().UnixMilli() != 1765300001500 {
		t.Fatalf("accounts %+v", got)
	}

	one, next, err := c.AccountsPage(context.Background(), Page{Limit: 1})
	if err != nil || len(one) != 1 || one[0].Label != "Main" || next != "b25l" {
		t.Fatalf("first page: %v %+v %q", err, one, next)
	}
	one, next, err = c.AccountsPage(context.Background(), Page{Limit: 1, Cursor: next})
	if err != nil || len(one) != 1 || one[0].Label != "Desk" || next != "" {
		t.Fatalf("last page: %v %+v %q", err, one, next)
	}
}

// pagesServer answers each request with its page's data, and notes what
// was asked.
func pagesServer(t *testing.T, pages map[string]string) (*Client, *[]string) {
	t.Helper()
	key := newKey(t)
	asked := &[]string{}
	srv := server(t, &key.PublicKey, func(w http.ResponseWriter, r *http.Request, _ []byte) {
		data, ok := pages[r.URL.RequestURI()]
		if r.Method != http.MethodGet || !ok {
			t.Errorf("got %s %s", r.Method, r.URL.RequestURI())
		}
		*asked = append(*asked, r.URL.RequestURI())
		_, _ = w.Write([]byte(`{"success":true,"code":0,"data":` + data + `}`))
	})
	c, err := New(testVault, testKey, key, WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	return c, asked
}

func TestBalances(t *testing.T) {
	const account = "7c1e5b2a-9d43-4f0e-8a6b-2f3c4d5e6f70"
	eth := `{"account_id":"` + account + `","network":"Ethereum","asset":"ETH","contract":null,"amount":"1.25","as_of":1765300000000}`
	usdt := `{"account_id":"` + account + `","network":"Ethereum","asset":"USDT","contract":"0xdAC17F958D2ee523a2206206994597C13D831ec7","amount":"250","as_of":1765300001500}`
	ton := `{"account_id":"` + account + `","network":"Ton"}`
	c, asked := pagesServer(t, map[string]string{
		"/v1/balances":             `{"balances":[` + eth + `],"unavailable":[` + ton + `],"next_cursor":"b25l"}`,
		"/v1/balances?cursor=b25l": `{"balances":[` + usdt + `],"unavailable":[` + ton + `],"next_cursor":null}`,
		"/v1/accounts/" + account + "/balances?asset=USDT&limit=5&network=Ethereum": `{"balances":[` + usdt + `],"unavailable":[],"next_cursor":null}`,
	})
	all, err := c.Balances(context.Background(), BalanceFilter{})
	if err != nil || len(all.Balances) != 2 || len(all.Unavailable) != 1 || all.Unavailable[0] != (UnreadBalance{account, "Ton"}) || len(*asked) != 2 {
		t.Fatalf("balances: %v %+v from %v", err, all, *asked)
	}
	if b := all.Balances; b[0] != (Balance{account, "Ethereum", "ETH", "", "1.25", 1765300000000}) || b[1].Contract != "0xdAC17F958D2ee523a2206206994597C13D831ec7" ||
		b[1].AsOf().UnixMilli() != 1765300001500 {
		t.Fatalf("balances %+v", b)
	}
	one, err := c.BalancesPage(context.Background(), BalanceFilter{AccountID: account, Network: "Ethereum", Asset: "USDT"}, Page{Limit: 5})
	if err != nil || len(one.Balances) != 1 || one.Balances[0].Amount != "250" || one.NextCursor != "" {
		t.Fatalf("an account's page: %v %+v", err, one)
	}
}

func TestTransactions(t *testing.T) {
	const account = "7c1e5b2a-9d43-4f0e-8a6b-2f3c4d5e6f70"
	tx := func(id, asset, contract string) string {
		return `{"id":"` + id + `","account_id":"` + account + `","network":"Ethereum","hash":"0xabc","direction":"in","asset":"` + asset + `","contract":` + contract +
			`,"amount":"250","address":"0x8ba1","counterparty":null,"failed":false,"flagged":true,"time":1765300000000}`
	}
	c, asked := pagesServer(t, map[string]string{
		"/v1/transactions":             `{"transactions":[` + tx("b", "USDT", `"0xdAC1"`) + `],"next_cursor":"b25l"}`,
		"/v1/transactions?cursor=b25l": `{"transactions":[` + tx("a", "ETH", "null") + `],"next_cursor":null}`,
		"/v1/accounts/" + account + "/transactions?after=a&asset=USDT&direction=in&from=1765300000000&limit=1&network=Ethereum&to=1765300060000": `{"transactions":[` + tx("b", "USDT", `"0xdAC1"`) + `],"next_cursor":"dHdv"}`,
	})
	all, err := c.Transactions(context.Background(), TransactionFilter{})
	if err != nil || len(all) != 2 || len(*asked) != 2 {
		t.Fatalf("transactions: %v %+v from %v", err, all, *asked)
	}
	if all[0] != (Transaction{"b", account, "Ethereum", "0xabc", DirectionIn, "USDT", "0xdAC1", "250", "0x8ba1", "", false, true, 1765300000000}) ||
		all[1].Contract != "" || all[1].Time().UnixMilli() != 1765300000000 {
		t.Fatalf("transactions %+v", all)
	}
	from := time.UnixMilli(1765300000000)
	one, next, err := c.TransactionsPage(context.Background(), TransactionFilter{AccountID: account, Direction: DirectionIn, Network: "Ethereum", Asset: "USDT",
		From: from, To: from.Add(time.Minute), After: "a"}, Page{Limit: 1})
	if err != nil || len(one) != 1 || one[0].ID != "b" || next != "dHdv" {
		t.Fatalf("an account's page: %v %+v %q", err, one, next)
	}
}

func TestMoney(t *testing.T) {
	const account, other = "7c1e5b2a-9d43-4f0e-8a6b-2f3c4d5e6f70", "1f2e3d4c-5b6a-4978-8695-a4b3c2d1e0f9"
	request := `{"id":"3c4d5e6f-7a8b-4c9d-8e0f-1a2b3c4d5e6f","kind":"transfer","status":"executing","summary":"0.002 BNB","network":"BSC","hash":null,"error":null,"reference":"float-1","created_at":1765300010000,"updated_at":1765300011000}`
	replies := map[string]string{
		"POST /v1/transfers": request,
		"GET /v1/requests/3c4d5e6f-7a8b-4c9d-8e0f-1a2b3c4d5e6f": strings.Replace(request, `"executing"`, `"completed"`, 1),
		"POST /v1/swaps/quote": `{"quote_id":"q1","expires_at":1765300300000,"amount":"250","offers":[{"provider":"kyber","amount_out":"249.31","amount_in_usd":"250","amount_out_usd":null,"fee_usd":null,"seconds":40,"steps":["Approve","Swap"],"network_fee":"0.00021","fee_short":true}],"unavailable":[{"provider":"near","reason":"no"}]}`,
		"POST /v1/swaps":       `{"provider":"kyber","amount_out":"249.31","min_out":"246.81","requests":[` + strings.Replace(request, `"transfer"`, `"swap"`, 1) + `]}`,
	}
	key := newKey(t)
	bodies := map[string]string{}
	srv := server(t, &key.PublicKey, func(w http.ResponseWriter, r *http.Request, body []byte) {
		data, ok := replies[r.Method+" "+r.URL.RequestURI()]
		if !ok {
			t.Errorf("got %s %s", r.Method, r.URL.RequestURI())
		}
		bodies[r.URL.RequestURI()] = string(body)
		if data == "" {
			w.WriteHeader(422)
			_, _ = w.Write([]byte(`{"success":false,"code":4004,"error":"No provider offers this swap.","data":{"unavailable":[{"provider":"near","reason":"too small"}]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"code":0,"data":` + data + `}`))
	})
	c, err := New(testVault, testKey, key, WithBaseURL(srv.URL))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	sent, err := c.Transfer(ctx, Transfer{Asset: Coin("BSC"), Amount: "0.002", Source: AccountParty(account), Destination: AccountParty(other), Reference: "float-1"})
	if err != nil || sent.Kind != RequestTransfer || sent.Status != StatusExecuting || sent.Done() || sent.Hash != "" || sent.Reference != "float-1" || sent.CreatedAt().UnixMilli() != 1765300010000 {
		t.Fatalf("transfer: %v %+v", err, sent)
	}
	if want := `{"asset":{"network":"BSC","contract":null},"amount":"0.002","source":{"type":"account","id":"` + account + `"},"destination":{"type":"account","id":"` + other + `"},"reference":"float-1"}`; bodies["/v1/transfers"] != want {
		t.Fatalf("transfer body %s", bodies["/v1/transfers"])
	}
	read, err := c.Request(ctx, sent.ID)
	if err != nil || !read.Done() || read.Status != StatusCompleted {
		t.Fatalf("request: %v %+v", err, read)
	}

	q, err := c.QuoteSwap(ctx, SwapQuoteRequest{AccountID: account, From: Token("BSC", "0xabc"), To: Coin("BSC"), Max: true})
	if err != nil || q.QuoteID != "q1" || len(q.Offers) != 1 || !q.Offers[0].FeeShort || q.Offers[0].NetworkFee != "0.00021" || q.Offers[0].FeeUSD != "" ||
		len(q.Unavailable) != 1 || q.ExpiresAt().UnixMilli() != 1765300300000 {
		t.Fatalf("quote: %v %+v", err, q)
	}
	if want := `{"account_id":"` + account + `","from":{"network":"BSC","contract":"0xabc"},"to":{"network":"BSC","contract":null},"max":true}`; bodies["/v1/swaps/quote"] != want {
		t.Fatalf("quote body %s", bodies["/v1/swaps/quote"])
	}
	made, err := c.Swap(ctx, SwapRequest{QuoteID: q.QuoteID, SlippageBps: 100})
	if err != nil || made.MinOut != "246.81" || len(made.Requests) != 1 || made.Requests[0].Kind != RequestSwap {
		t.Fatalf("swap: %v %+v", err, made)
	}
	if want := `{"quote_id":"q1","slippage_bps":100}`; bodies["/v1/swaps"] != want {
		t.Fatalf("swap body %s", bodies["/v1/swaps"])
	}
	// No route: the reasons come with the error.
	replies["POST /v1/swaps/quote"] = ""
	_, err = c.QuoteSwap(ctx, SwapQuoteRequest{AccountID: account, From: Coin("Ripple"), To: Coin("BSC"), Max: true})
	var e *Error
	var why SwapQuote
	if !errors.As(err, &e) || e.Code != CodeNoRoute || json.Unmarshal(e.Data, &why) != nil || len(why.Unavailable) != 1 || why.Unavailable[0].Reason != "too small" {
		t.Fatalf("no route: %v %+v", err, why)
	}
}
