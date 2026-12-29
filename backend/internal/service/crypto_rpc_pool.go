package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"log/slog"

	"encoding/json"
	"errors"
	"fmt"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"
)

type cryptoRPCPool struct {
	db        *dbent.Client
	chain     cryptoChainConfig
	client    *http.Client
	endpoints []string
	mu        sync.Mutex
	healthy   []string
	until     time.Time
}

func cryptoEndpoints(primary string, backups []string, strict bool) ([]string, error) {
	if len(backups) > 2 || strict && len(backups) == 0 {
		return nil, errors.New("use at most two backup RPCs and at least one for dual verification")
	}
	seen := map[string]bool{}
	all := append([]string{primary}, backups...)
	for i, raw := range all {
		raw = strings.TrimSpace(raw)
		u, e := url.Parse(raw)
		if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || len(raw) > 4096 || strings.ContainsAny(raw, " \t\r\n") {
			return nil, errors.New("invalid HTTPS RPC endpoint")
		}
		key := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
		if seen[key] {
			return nil, errors.New("RPC endpoints must have different hosts")
		}
		seen[key] = true
		all[i] = raw
	}
	return all, nil
}

func newCryptoPool(chain cryptoChainConfig) *cryptoRPCPool {
	return &cryptoRPCPool{chain: chain, endpoints: append([]string{chain.RPC}, chain.Backups...), client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Provider URLs may contain credentials. Do not propagate transport or RPC
// messages to callers or logs.
func (p *cryptoRPCPool) request(ctx context.Context, endpoint, method string, params []any) (json.RawMessage, error) {
	body, e := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	if e != nil {
		return nil, errors.New("invalid RPC parameters")
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if e != nil {
		return nil, errors.New("invalid RPC endpoint")
	}
	req.Header.Set("Content-Type", "application/json")
	resp, e := p.client.Do(req)
	if e != nil {
		return nil, errors.New("RPC transport unavailable")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		return nil, errors.New("RPC HTTP failure")
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, (8<<20)+1))
	var envelope struct {
		ID     int
		Result json.RawMessage
		Error  *struct{ Code int }
	}
	if e != nil || len(data) > 8<<20 || json.Unmarshal(data, &envelope) != nil || envelope.ID != 1 || envelope.Error != nil || len(envelope.Result) == 0 {
		return nil, errors.New("invalid RPC response")
	}
	return envelope.Result, nil
}

func (p *cryptoRPCPool) probe(ctx context.Context, endpoint string) bool {
	chain := p.chain
	chain.RPC, chain.pool, chain.Backups, chain.DualRPC = endpoint, nil, nil, false
	chain.pool = newCryptoPool(chain)
	chain.pool.client = p.client
	if chain.Chain == cryptoChainSolana {
		_, e := solanaCryptoChain(chain).finalizedSlotFresh(ctx, chain.MaxHeadAge)
		return e == nil
	}
	_, e := newCryptoRPCClient(chain).chainHead(ctx, "latest")
	return e == nil
}

// One short-lived pool is shared by the clients in a single scan/config load.
// Probe chain identity and freshness before admitting any fallback endpoint.
func (p *cryptoRPCPool) nodes(ctx context.Context) []string {
	if len(p.endpoints) == 1 {
		return p.endpoints
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if time.Now().Before(p.until) {
		return append([]string(nil), p.healthy...)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	ch := make(chan string, len(p.endpoints))
	for _, endpoint := range p.endpoints {
		go func() {
			if p.probe(probeCtx, endpoint) {
				ch <- endpoint
			} else {
				ch <- ""
			}
		}()
	}
	p.healthy = nil
	for range p.endpoints {
		if endpoint := <-ch; endpoint != "" {
			p.healthy = append(p.healthy, endpoint)
		}
	}
	p.until = time.Now().Add(15 * time.Second)
	return append([]string(nil), p.healthy...)
}

func (p *cryptoRPCPool) drop(endpoint string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, v := range p.healthy {
		if v == endpoint {
			p.healthy = append(p.healthy[:i], p.healthy[i+1:]...)
			break
		}
	}
	if len(p.healthy) < 2 {
		p.until = time.Time{}
	}
}

func cryptoProofMethod(method string) bool {
	switch method {
	case "eth_chainId", "getGenesisHash", "eth_getLogs", "eth_getBlockByNumber", "eth_getTransactionReceipt", "eth_call", "eth_getCode", "eth_getTransactionCount", "eth_getBalance", "getBlock", "getTransaction", "getSignaturesForAddress", "getSignatureStatuses", "getAccountInfo", "getBalance", "getSlot", "getBlockHeight", "getBlockTime":
		return true
	}
	return false
}

type cryptoRPCReply struct {
	endpoint string
	raw      json.RawMessage
	proof    string
	height   int64
}

// Compare the fields consumed by our typed parsers, ignoring irrelevant
// vendor extensions. Keep exact integer precision and case-sensitive Solana keys.
func cryptoProof(raw json.RawMessage, method string, params []any, dest any) (cryptoRPCReply, error) {
	reply := cryptoRPCReply{raw: raw}
	if string(raw) == "null" {
		reply.proof = "null"
		return reply, nil
	}
	obj := reflect.New(reflect.TypeOf(dest).Elem()).Interface()
	if err := json.Unmarshal(raw, obj); err != nil {
		return reply, err
	}
	if method == "getSlot" || method == "getBlockHeight" {
		if err := json.Unmarshal(raw, &reply.height); err != nil || reply.height < 1 {
			return reply, errors.New("invalid height")
		}
	}
	if method == "eth_getBlockByNumber" && len(params) > 0 && (params[0] == "latest" || params[0] == "finalized") {
		var h struct{ Number, Hash string }
		if json.Unmarshal(raw, &h) != nil || !cryptoHex(h.Hash, 32) {
			return reply, errors.New("invalid block")
		}
		n, e := cryptoQuantity(h.Number)
		if e != nil || n < 1 {
			return reply, errors.New("invalid block height")
		}
		reply.height = n
		reply.proof = strings.ToLower(h.Hash)
		return reply, nil
	}
	b, e := json.Marshal(obj)
	if e != nil {
		return reply, e
	}
	reply.proof = string(b)
	if method == "eth_getLogs" || method == "eth_getTransactionReceipt" || method == "eth_getBlockByNumber" {
		reply.proof = strings.ToLower(reply.proof)
	}
	return reply, nil
}

func (p *cryptoRPCPool) call(ctx context.Context, method string, params []any, dest any, allowNull bool) (bool, error) {
	nodes := p.nodes(ctx)
	strict := p.chain.DualRPC && cryptoProofMethod(method)
	write := method == "eth_sendRawTransaction" || method == "sendTransaction"
	if p.chain.DualRPC && len(nodes) < 2 {
		return false, errors.New("insufficient healthy RPC nodes")
	}
	if len(nodes) == 0 {
		return false, errors.New("no healthy RPC node")
	}
	var replies []cryptoRPCReply
	for _, endpoint := range nodes {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		raw, e := p.request(ctx, endpoint, method, params)
		if e == nil && string(raw) == "null" && !allowNull {
			e = errors.New("missing RPC result")
		}
		if e == nil && !strict {
			if string(raw) == "null" {
				return false, nil
			}
			if dest == nil {
				return true, nil
			}
			value := reflect.New(reflect.TypeOf(dest).Elem())
			if json.Unmarshal(raw, value.Interface()) == nil {
				captureRPC(ctx, method, cryptoRPCReply{endpoint: endpoint, raw: raw})
				reflect.ValueOf(dest).Elem().Set(value.Elem())
				return true, nil
			}
			e = errors.New("invalid RPC method result")
		}
		if e == nil {
			var r cryptoRPCReply
			r, e = cryptoProof(raw, method, params, dest)
			if e == nil {
				r.endpoint = endpoint
				replies = append(replies, r)
				if len(replies) == 2 {
					break
				}
				continue
			}
		}
		p.drop(endpoint)
		// Never fan out a signed write. Reconciliation owns same-payload retries.
		if write {
			break
		}
	}
	if len(replies) != 2 {
		return false, fmt.Errorf("%s %s RPC unavailable", p.chain.Chain, method)
	}
	a, b := replies[0], replies[1]
	if a.height > 0 && b.height > 0 && a.height != b.height {
		if b.height < a.height {
			a, b = b, a
		}
		// Different tips are common. Confirm the lower block on the taller
		// chain instead of accepting a height from a competing branch.
		if method == "eth_getBlockByNumber" {
			raw, err := p.request(ctx, b.endpoint, method, []any{fmt.Sprintf("0x%x", a.height), false})
			var block struct{ Number, Hash string }
			if err != nil || json.Unmarshal(raw, &block) != nil {
				return false, errors.New("common RPC block unavailable")
			}
			n, err := cryptoQuantity(block.Number)
			if err != nil || n != a.height || !strings.EqualFold(block.Hash, a.proof) {
				b.raw = raw
				p.disagreement(ctx, method, a, b)
				return false, errors.New("common RPC block disagreement")
			}
		}
	} else if a.proof != b.proof {
		p.disagreement(ctx, method, a, b)
		return false, fmt.Errorf("%s %s RPC disagreement", p.chain.Chain, method)
	}
	captureRPC(ctx, method, a, b)
	if string(a.raw) == "null" {
		return false, nil
	}
	value := reflect.New(reflect.TypeOf(dest).Elem())
	if err := json.Unmarshal(a.raw, value.Interface()); err != nil {
		return false, errors.New("invalid verified RPC result")
	}
	reflect.ValueOf(dest).Elem().Set(value.Elem())
	return true, nil
}

// Scope evidence to one receipt read, never to the shared pool or an address.
type rpcProofKey struct{}
type rpcObservation struct {
	Method  string    `json:"method"`
	Nodes   []string  `json:"nodes"`
	Digests []string  `json:"digests"`
	At      time.Time `json:"at"`
}

func rpcEvidence(ctx context.Context, method string) (context.Context, *rpcObservation) {
	proof := &rpcObservation{Method: method}
	return context.WithValue(ctx, rpcProofKey{}, proof), proof
}

func captureRPC(ctx context.Context, method string, replies ...cryptoRPCReply) {
	proof, _ := ctx.Value(rpcProofKey{}).(*rpcObservation)
	if proof == nil || proof.Method != method {
		return
	}
	proof.At = time.Now().UTC()
	for _, r := range replies {
		u, err := url.Parse(r.endpoint)
		if err != nil {
			continue
		}
		proof.Nodes = append(proof.Nodes, fmt.Sprintf("%.12x", sha256.Sum256([]byte(strings.ToLower(u.Hostname())))))
		proof.Digests = append(proof.Digests, fmt.Sprintf("%x", sha256.Sum256(r.raw)))
	}
}

func (o *rpcObservation) json() any {
	if o == nil || len(o.Nodes) == 0 {
		return nil
	}
	b, _ := json.Marshal(o)
	return string(b)
}

func (p *cryptoRPCPool) disagreement(ctx context.Context, method string, a, b cryptoRPCReply) {
	ctx, o := rpcEvidence(ctx, method)
	captureRPC(ctx, method, a, b)
	slog.Warn("crypto RPC disagreement", "chain", p.chain.Chain, "method", method, "nodes", o.Nodes)
	if p.db == nil {
		return
	}
	_, err := p.db.ExecContext(ctx, `INSERT INTO crypto_rpc_conflicts(chain,method,evidence) VALUES($1,$2,$3::jsonb)
 ON CONFLICT(chain,method) DO UPDATE SET evidence=EXCLUDED.evidence,occurrences=crypto_rpc_conflicts.occurrences+1,updated_at=NOW()`, p.chain.Chain, method, o.json())
	if err != nil {
		slog.Warn("crypto RPC disagreement persistence failed", "chain", p.chain.Chain)
	}
}
