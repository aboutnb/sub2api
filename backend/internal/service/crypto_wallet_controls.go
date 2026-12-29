package service

import (
	"context"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func forwarderOperatorKey() (*ecdsa.PrivateKey, common.Address, error) {
	raw := strings.TrimPrefix(strings.TrimSpace(os.Getenv("CRYPTO_FORWARDER_OPERATOR_KEY")), "0x")
	key, err := crypto.HexToECDSA(raw)
	if err != nil {
		return nil, common.Address{}, errors.New("independent forwarder operator unavailable")
	}
	return key, crypto.PubkeyToAddress(key.PublicKey), nil
}

// Called only after successful verification. One code cannot authorize two
// different operations, even on distinct replicas of the service.
func (s *PaymentService) ConsumeCryptoStepUp(ctx context.Context, actor int64, code string) (bool, error) {
	if s == nil || s.entClient == nil || s.cryptoConfigService == nil || len(s.cryptoConfigService.key) != 32 || actor <= 0 || len(code) != 6 {
		return false, errors.New("wallet verification unavailable")
	}
	mac := hmac.New(sha256.New, s.cryptoConfigService.key)
	fmt.Fprintf(mac, "wallet-stepup:%d:%s", actor, code)
	res, err := s.entClient.ExecContext(ctx, `WITH purge AS (
 DELETE FROM crypto_admin_stepups WHERE expires_at<now()-interval '5 minutes' AND (actor_id<>$1 OR fingerprint<>$2))
 INSERT INTO crypto_admin_stepups(actor_id,fingerprint,expires_at) VALUES($1,$2,now()+interval '3 minutes')
 ON CONFLICT(actor_id,fingerprint) DO UPDATE SET expires_at=excluded.expires_at
 WHERE crypto_admin_stepups.expires_at<now()`, actor, mac.Sum(nil))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
