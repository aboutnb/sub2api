//go:build integration

package repository

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/hex"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/regional"
	"github.com/Wei-Shaw/sub2api/internal/regional/control"
	"github.com/Wei-Shaw/sub2api/internal/regional/ledger"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func regionalAcceptanceTLS(t *testing.T) (*x509.CertPool, tls.Certificate, [2]tls.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	root := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature}
	raw, err := x509.CreateCertificate(rand.Reader, root, root, &key.PublicKey, key)
	require.NoError(t, err)
	ca, err := x509.ParseCertificate(raw)
	require.NoError(t, err)
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	leaf := func(serial int64, usage x509.ExtKeyUsage) tls.Certificate {
		private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		require.NoError(t, err)
		cert := &x509.Certificate{SerialNumber: big.NewInt(serial), NotBefore: root.NotBefore, NotAfter: root.NotAfter, KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}}
		der, err := x509.CreateCertificate(rand.Reader, cert, ca, &private.PublicKey, key)
		require.NoError(t, err)
		return tls.Certificate{Certificate: [][]byte{der, raw}, PrivateKey: private}
	}
	return roots, leaf(2, x509.ExtKeyUsageServerAuth), [2]tls.Certificate{leaf(3, x509.ExtKeyUsageClientAuth), leaf(4, x509.ExtKeyUsageClientAuth)}
}

func regionalAcceptancePin(cert tls.Certificate) string {
	sum := sha256.Sum256(cert.Certificate[0])
	return hex.EncodeToString(sum[:])
}

func regionalAcceptanceLocalDB(t *testing.T) *sql.DB {
	t.Helper()
	schema := "regional_fault_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, err := integrationDB.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = integrationDB.Exec("DROP SCHEMA " + schema + " CASCADE") })
	db := openGroupUsageRollupSchemaDB(t, schema, "UTC")
	for _, table := range []string{"regional_local_leases", "regional_local_requests", "regional_usage_outbox"} {
		_, err := db.Exec("CREATE TABLE " + table + " (LIKE public." + table + " INCLUDING ALL)")
		require.NoError(t, err)
	}
	return db
}

func TestRegionalTwoNodesLostAcknowledgementAndIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	entClient := testEntClient(t)
	user := mustCreateUser(t, entClient, &service.User{Email: uuid.NewString() + "@test.example", Balance: 10})
	group := mustCreateGroup(t, entClient, &service.Group{Name: uuid.NewString(), Platform: service.PlatformOpenAI, RateMultiplier: 1})
	key := &service.APIKey{Name: "regional-fault", UserID: user.ID, GroupID: &group.ID, Key: "sk-" + uuid.NewString(), Status: service.StatusActive}
	require.NoError(t, NewAPIKeyRepository(entClient, integrationDB).Create(ctx, key))
	account := mustCreateAccount(t, entClient, &service.Account{Name: uuid.NewString(), Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey, Status: service.StatusActive, Schedulable: true})
	_, err := integrationDB.ExecContext(ctx, "INSERT INTO account_groups(account_id,group_id) VALUES($1,$2)", account.ID, group.ID)
	require.NoError(t, err)
	primary, _, verify := NewRegionalFundsAuthorities(integrationDB, func(context.Context, *sql.Tx) error { return nil })
	price := ledger.Price{Model: "regional-acceptance", Input: 1_000_000_000, Output: 2_000_000_000, MaxInput: 1000, MaxOutput: 100}
	require.NoError(t, ledger.InstallPrice(ctx, integrationDB, price))
	roots, serverCert, certificates := regionalAcceptanceTLS(t)
	locals := [2]*ledger.Local{}
	clients := [2]*control.Client{}
	leases := [2]regional.Lease{}
	servers := [2]*httptest.Server{}
	dropAck := [2]*atomic.Bool{new(atomic.Bool), new(atomic.Bool)}
	for i := range locals {
		region := []string{"acceptance-east", "acceptance-west"}[i]
		locals[i] = &ledger.Local{DB: regionalAcceptanceLocalDB(t), Region: region}
		scope := control.Scope{Region: region, CertificateSHA256: regionalAcceptancePin(certificates[i]), UserIDs: []int64{user.ID}, APIKeyIDs: []int64{key.ID}, AccountIDs: []int64{account.ID}, MaximumGrant: 1_000_000_000, MaximumSlots: 2, MaximumLifetime: time.Hour}
		handler, err := control.NewHandler(scope, primary, NewRegionalSlotAuthority(integrationDB), verify)
		require.NoError(t, err)
		fault := dropAck[i]
		server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/quota/settle") && fault.CompareAndSwap(true, false) {
				// Commit through the real authority, then lose the network reply.
				recorder := httptest.NewRecorder()
				handler.ServeHTTP(recorder, r)
				if recorder.Code != http.StatusNoContent {
					w.WriteHeader(recorder.Code)
					return
				}
				conn, _, err := w.(http.Hijacker).Hijack()
				if err == nil {
					_ = conn.Close()
				}
				return
			}
			handler.ServeHTTP(w, r)
		}))
		server.TLS = &tls.Config{MinVersion: tls.VersionTLS13, ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: roots, Certificates: []tls.Certificate{serverCert}}
		server.StartTLS()
		t.Cleanup(server.Close)
		servers[i] = server
		clients[i], err = control.NewClient(server.URL, roots, certificates[i], regionalAcceptancePin(serverCert))
		require.NoError(t, err)
		t.Cleanup(clients[i].Close)
		var now time.Time
		require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now))
		leases[i] = regional.Lease{SchemaVersion: regional.SchemaVersion, LeaseID: uuid.NewString(), RegionID: region, UserID: user.ID, APIKeyID: key.ID, AccountID: account.ID, Granted: 1_000_000_000, IssuedAt: now, ExpiresAt: now.Add(time.Hour)}
		if err := clients[i].IssueQuota(ctx, leases[i]); err != nil {
			t.Fatalf("issue over control: %v; authority diagnostic: %v", err, primary.Issue(ctx, leases[i]))
		}
		require.NoError(t, clients[i].IssueQuota(ctx, leases[i]))
		require.NoError(t, locals[i].Install(ctx, leases[i]))
	}
	wrong, err := control.NewClient(servers[0].URL, roots, certificates[1], regionalAcceptancePin(serverCert))
	require.NoError(t, err)
	defer wrong.Close()
	require.Error(t, wrong.IssueQuota(ctx, leases[0]))
	require.Error(t, clients[1].IssueQuota(ctx, leases[0]))
	require.Error(t, locals[1].Install(ctx, leases[0]))
	for i, local := range locals {
		maximum, err := price.Maximum(100)
		require.NoError(t, err)
		var admitted time.Time
		require.NoError(t, local.DB.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&admitted))
		r := ledger.Reservation{RequestID: uuid.NewString(), LeaseID: leases[i].LeaseID, RegionID: local.Region, UserID: user.ID, APIKeyID: key.ID, AccountID: account.ID, Model: price.Model, PricingVersion: price.Version(), PayloadSHA256: strings.Repeat("a", 64), Maximum: maximum, AdmittedAt: admitted}
		fresh, err := local.Reserve(ctx, r)
		require.NoError(t, err)
		require.True(t, fresh)
		require.NoError(t, local.Start(ctx, r.RequestID))
		charge, err := price.Charge(10, 5, 0, 0)
		require.NoError(t, err)
		event := ledger.Event{Usage: regional.UsageEvent{SchemaVersion: regional.SchemaVersion, EventID: r.RequestID, LeaseID: r.LeaseID, RegionID: r.RegionID, UserID: r.UserID, APIKeyID: r.APIKeyID, AccountID: r.AccountID, Charge: charge, AdmittedAt: r.AdmittedAt, CompletedAt: time.Now().UTC().Truncate(time.Microsecond)}, Model: r.Model, PricingVersion: r.PricingVersion, PayloadSHA256: r.PayloadSHA256, InputTokens: 10, OutputTokens: 5}
		require.NoError(t, local.Complete(ctx, event))
		dropAck[i].Store(true)
		count, err := local.Flush(ctx, clients[i], 100)
		require.Error(t, err)
		require.Zero(t, count)
		local = &ledger.Local{DB: local.DB, Region: local.Region}
		pending, err := local.Pending(ctx, 100)
		require.NoError(t, err)
		require.Equal(t, []ledger.Event{event}, pending)
		count, err = local.Flush(ctx, clients[i], 100)
		if err != nil {
			_, diagnostic := primary.Settle(ctx, local.Region, event, verify)
			t.Fatalf("settle over control: %v; authority diagnostic: %v", err, diagnostic)
		}
		require.Equal(t, 1, count)
		bad := event
		bad.Usage.Charge += 10
		require.Error(t, clients[i].Settle(ctx, bad))
		require.Error(t, clients[1-i].Settle(ctx, event))
		require.NoError(t, local.Drain(ctx, r.LeaseID))
		receipt, err := local.Close(ctx, r.LeaseID)
		require.NoError(t, err)
		require.NoError(t, clients[i].CloseQuota(ctx, receipt))
		require.NoError(t, clients[i].CloseQuota(ctx, receipt))
		var countRows int
		require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT count(*) FROM usage_logs WHERE request_id=$1", r.RequestID).Scan(&countRows))
		require.Equal(t, 1, countRows)
	}
	var balance, used float64
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance FROM users WHERE id=$1", user.ID).Scan(&balance))
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT quota_used FROM api_keys WHERE id=$1", key.ID).Scan(&used))
	require.InDelta(t, 9.99996, balance, 0.000000001)
	require.InDelta(t, 0.00004, used, 0.000000001)
	// Competing regions cannot reserve more than the same remaining balance.
	var wg sync.WaitGroup
	var accepted atomic.Int32
	for index := 0; index < 12; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			var now time.Time
			if err := integrationDB.QueryRowContext(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
				return
			}
			lease := leases[index%2]
			lease.LeaseID, lease.IssuedAt, lease.ExpiresAt = uuid.NewString(), now, now.Add(time.Hour)
			if clients[index%2].IssueQuota(ctx, lease) == nil {
				accepted.Add(1)
			}
		}(index)
	}
	wg.Wait()
	require.EqualValues(t, 9, accepted.Load())
	require.NoError(t, integrationDB.QueryRowContext(ctx, "SELECT balance FROM users WHERE id=$1", user.ID).Scan(&balance))
	require.InDelta(t, 0.99996, balance, 0.000000001)
}
