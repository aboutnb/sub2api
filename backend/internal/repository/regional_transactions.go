package repository

import (
	"context"
	"database/sql"

	"github.com/Wei-Shaw/sub2api/internal/regional/slots"
)

func (c *regionalConcurrencyCache) database() *sql.DB {
	if c.primary != nil {
		return c.primary.DB
	}
	return c.local.DB
}

func (c *regionalConcurrencyCache) region() string {
	if c.local != nil {
		return c.local.Region
	}
	return ""
}

func (c *regionalConcurrencyCache) acquireTx(ctx context.Context, tx *sql.Tx, r slots.Resource, id string) (bool, error) {
	if c.primary != nil {
		return c.primary.AcquireTx(ctx, tx, r, id)
	}
	return c.local.AcquireResourceTx(ctx, tx, r, id)
}

func (c *regionalConcurrencyCache) releaseTx(ctx context.Context, tx *sql.Tx, r slots.Resource, id string) error {
	if c.primary != nil {
		return c.primary.ReleaseTx(ctx, tx, r, id)
	}
	return c.local.ReleaseResourceTx(ctx, tx, r, id)
}
