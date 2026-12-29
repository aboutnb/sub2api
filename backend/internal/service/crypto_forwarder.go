package service

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"strings"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// Only locally pinned contracts can receive deposits or operator calls.
// The first entry is current. Remaining generations are for recovery only.
type forwarderPin struct {
	Treasuries     map[string]common.Address `json:"treasuries,omitempty"`
	retired        bool
	Hub            common.Address `json:"hub"`
	Init           common.Hash    `json:"init_code_hash"`
	Runtime        common.Hash    `json:"runtime_hash"`
	Version        int            `json:"version"`
	Implementation common.Hash    `json:"implementation_hash"`
}

type forwarderPolicy struct {
	pins   []forwarderPin
	rotate bool
}

func loadForwarderPolicy() (forwarderPolicy, error) {
	var p forwarderPolicy
	switch strings.ToLower(strings.TrimSpace(os.Getenv("AIVOZA_CRYPTO_EVM_AUTO_ROTATE"))) {
	case "true":
		p.rotate = true
	case "", "false":
	default:
		return p, errors.New("invalid EVM address rotation flag")
	}
	raw := strings.TrimSpace(os.Getenv("AIVOZA_CRYPTO_EVM_FORWARDERS"))
	if raw == "" && !p.rotate {
		return p, nil
	}
	if json.Unmarshal([]byte(raw), &p.pins) != nil || len(p.pins) == 0 {
		return forwarderPolicy{}, errors.New("missing or invalid EVM forwarder pins")
	}
	for i, pin := range p.pins {
		p.pins[i].retired = i > 0
		for chain, target := range pin.Treasuries {
			if !isCryptoEVMSweepChain(chain) || target == (common.Address{}) || target == pin.Hub {
				return forwarderPolicy{}, errors.New("invalid treasury pin")
			}
		}
		if pin.Hub == (common.Address{}) || pin.Init == (common.Hash{}) || pin.Runtime == (common.Hash{}) ||
			(pin.Version != 1 && pin.Version != 2) || (pin.Version == 2) != (pin.Implementation != (common.Hash{})) {
			return forwarderPolicy{}, errors.New("incomplete EVM forwarder pin")
		}
		for _, previous := range p.pins[:i] {
			if previous.Hub == pin.Hub && previous.Init == pin.Init {
				return forwarderPolicy{}, errors.New("duplicate EVM forwarder pin")
			}
		}
	}
	return p, nil
}

func (p forwarderPolicy) lookup(hub, init string) *forwarderPin {
	for i, pin := range p.pins {
		if strings.EqualFold(pin.Hub.Hex(), hub) && strings.EqualFold(pin.Init.Hex(), init) {
			return &p.pins[i]
		}
	}
	return nil
}

// An existing generation cannot be silently downgraded or unpinned.
func (p forwarderPolicy) target(found bool, hub, init string) (*forwarderPin, error) {
	current := p.lookup(hub, init)
	if hub != "" && current == nil {
		return nil, errors.New("existing EVM forwarder generation missing from pins")
	}
	if len(p.pins) > 0 && (!found || p.rotate) {
		return &p.pins[0], nil
	}
	return current, nil
}

func forwarderSalt(index uint32) common.Hash {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(index))
	return crypto.Keccak256Hash([]byte("kedaya:deposit:v1:"), b[:])
}

func (p forwarderPin) address(index uint32) common.Address {
	return crypto.CreateAddress2(p.Hub, forwarderSalt(index), p.Init.Bytes())
}

// Called under the EVM family advisory lock. Only retire the selected
// network's row: each chain has its own head, health check and scan cursor.
func assignForwarderAddress(ctx context.Context, tx *dbent.Tx, userID int64, chain string, next int64, pin forwarderPin) (string, error) {
	hub, initHash := strings.ToLower(pin.Hub.Hex()), pin.Init.Hex()
	rows, err := tx.QueryContext(ctx, `SELECT
 COALESCE((SELECT derivation_index FROM crypto_deposit_addresses
   WHERE user_id=$1 AND forwarder_hub=$2 AND forwarder_init_hash=$3 ORDER BY assigned_at LIMIT 1),
   (SELECT COALESCE(MAX(derivation_index),0)+1 FROM crypto_deposit_addresses WHERE chain<>'solana')),
 EXISTS (SELECT 1 FROM crypto_deposit_addresses WHERE user_id=$1 AND forwarder_hub=$2
   AND forwarder_init_hash=$3 AND retired_at IS NOT NULL)`, userID, hub, initHash)
	if err != nil {
		return "", err
	}
	var index int64
	var retired bool
	if !rows.Next() {
		_ = rows.Close()
		return "", errors.New("cannot select EVM address index")
	}
	err = rows.Scan(&index, &retired)
	_ = rows.Close()
	if err != nil {
		return "", err
	}
	if retired || index < 1 || index >= 1<<31 {
		return "", errors.New("retired or invalid EVM address generation")
	}
	candidate := strings.ToLower(pin.address(uint32(index)).Hex())
	if _, err = tx.ExecContext(ctx, `UPDATE crypto_deposit_addresses SET retired_at=NOW()
 WHERE user_id=$1 AND chain=$2 AND retired_at IS NULL`, userID, chain); err != nil {
		return "", err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO crypto_deposit_addresses
 (user_id,chain,address,next_block,derivation_index,forwarder_hub,forwarder_init_hash)
 SELECT $1,$2,$3,$4,$5,$6,$7
 WHERE NOT EXISTS (SELECT 1 FROM bsc_usdt_addresses WHERE lower(address)=$3)
 AND NOT EXISTS (SELECT 1 FROM crypto_deposit_addresses WHERE chain<>'solana' AND
   (lower(address)=$3 OR derivation_index=$5) AND
   (user_id<>$1 OR lower(address)<>$3 OR forwarder_hub<>$6 OR forwarder_init_hash<>$7))`,
		userID, chain, candidate, next, index, hub, initHash)
	if err != nil {
		return "", err
	}
	if count, e := result.RowsAffected(); e != nil || count != 1 {
		return "", errors.New("EVM address already reserved")
	}
	return candidate, nil
}

func abiAddress(a common.Address) common.Hash { return common.BytesToHash(a.Bytes()) }

func forwarderCall(signature string, args ...common.Hash) []byte {
	data := crypto.Keccak256([]byte(signature))[:4:4]
	for _, arg := range args {
		data = append(data, arg[:]...)
	}
	return data
}

func (p forwarderPin) read(ctx context.Context, rpc *cryptoRPCClient, signature string, args ...common.Hash) (common.Hash, error) {
	var result common.Hash
	call := map[string]string{"to": p.Hub.Hex(), "data": hexutil.Encode(forwarderCall(signature, args...))}
	err := rpc.call(ctx, "eth_call", []any{call, "latest"}, &result)
	return result, err
}

func verifyForwarderCode(ctx context.Context, rpc *cryptoRPCClient, addr common.Address, want common.Hash) error {
	var raw hexutil.Bytes
	if err := rpc.call(ctx, "eth_getCode", []any{addr.Hex(), "latest"}, &raw); err != nil {
		return err
	}
	if len(raw) == 0 || crypto.Keccak256Hash(raw) != want {
		return errors.New("EVM contract runtime does not match pin")
	}
	return nil
}

// The caller has already checked network identity and head freshness. Never
// infer v1 from an RPC failure: version and bytecode are pinned independently.
func (p forwarderPin) samePin(q forwarderPin) bool {
	return p.Hub == q.Hub && p.Init == q.Init && p.Runtime == q.Runtime && p.Version == q.Version && p.Implementation == q.Implementation && p.retired == q.retired && maps.Equal(p.Treasuries, q.Treasuries)
}

func (p forwarderPin) destination(chain, current string) string {
	target, ok := p.Treasuries[chain]
	if !ok {
		if p.retired || len(p.Treasuries) > 0 {
			return ""
		}
		return current
	}
	if !p.retired && !strings.EqualFold(target.Hex(), current) {
		return ""
	}
	return strings.ToLower(target.Hex())
}

func (p forwarderPin) verify(ctx context.Context, rpc *cryptoRPCClient, wallet *CryptoWalletAdminStatus, assets []cryptoAsset) error {
	if !isCryptoEVMSweepChain(rpc.chain.Chain) || rpc.chain.ChainID != cryptoChainID(rpc.chain.Chain) ||
		wallet == nil || !wallet.Configured || !cryptoHex(wallet.HotEVMAddress, 20) || !cryptoHex(wallet.OperatorEVMAddress, 20) {
		return errors.New("missing EVM forwarder wallet or network")
	}
	if err := verifyForwarderCode(ctx, rpc, p.Hub, p.Runtime); err != nil {
		return err
	}
	treasury := common.HexToAddress(p.destination(rpc.chain.Chain, wallet.sweepDestination(rpc.chain.Chain)))
	operator := common.HexToAddress(wallet.OperatorEVMAddress)
	if treasury == (common.Address{}) || operator == (common.Address{}) || treasury == operator || treasury == p.Hub || operator == p.Hub || operator == common.HexToAddress(wallet.HotEVMAddress) {
		return errors.New("invalid EVM forwarder wallet roles")
	}
	zero, one := common.Hash{}, common.Hash{31: 1}
	check := func(signature string, want common.Hash, args ...common.Hash) error {
		got, err := p.read(ctx, rpc, signature, args...)
		if err != nil || got != want {
			return fmt.Errorf("EVM forwarder check failed: %s", signature)
		}
		return nil
	}
	if err := check("factory()", abiAddress(p.Hub)); err != nil {
		return err
	}
	if err := check("treasury()", abiAddress(treasury)); err != nil {
		return err
	}
	if err := check("initCodeHash()", p.Init); err != nil {
		return err
	}
	if err := check("paused()", zero); err != nil {
		return err
	}
	if err := check("isOperator(address)", one, abiAddress(operator)); err != nil {
		return err
	}
	if err := check("computeSalt(uint64)", forwarderSalt(1), one); err != nil {
		return err
	}
	if err := check("predictDepositAddress(bytes32)", abiAddress(p.address(1)), forwarderSalt(1)); err != nil {
		return err
	}
	if err := check("enforceTokenAllowlist()", one); err != nil {
		return err
	}
	for _, asset := range assets {
		if !asset.Native {
			if err := check("isTokenAllowed(address)", one, abiAddress(common.HexToAddress(asset.Contract))); err != nil {
				return err
			}
		}
	}
	if p.Version == 2 {
		if err := check("hubVersion()", common.Hash{31: 2}); err != nil {
			return err
		}
		impl, err := p.read(ctx, rpc, "implementation()")
		addr := common.BytesToAddress(impl[:])
		if err != nil || addr == (common.Address{}) || impl != abiAddress(addr) {
			return errors.New("invalid EVM forwarder implementation")
		}
		if err := verifyForwarderCode(ctx, rpc, addr, p.Implementation); err != nil {
			return err
		}
		delay, err := p.read(ctx, rpc, "governanceDelay()")
		if err != nil || !delay.Big().IsUint64() || delay == zero {
			return errors.New("invalid EVM governance delay")
		}
		for _, view := range []string{"pendingTreasury()", "pendingImplementation()", "treasuryEffectiveAt()", "upgradeEffectiveAt()"} {
			if err := check(view, zero); err != nil {
				return err
			}
		}
	}
	return nil
}
