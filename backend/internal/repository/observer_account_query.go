package repository

import (
	"context"
	dbent "github.com/Wei-Shaw/sub2api/ent"
	dbaccount "github.com/Wei-Shaw/sub2api/ent/account"
	dbaccountgroup "github.com/Wei-Shaw/sub2api/ent/accountgroup"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

func observerAccountQuery(ctx context.Context, query *dbent.AccountQuery) *dbent.AccountQuery {
	if ids, scoped := service.ObserverGroupIDs(ctx); scoped {
		query = query.Where(dbaccount.HasAccountGroupsWith(dbaccountgroup.GroupIDIn(ids...)))
	}
	return query
}
