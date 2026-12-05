package repository

import (
	"context"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAppendBlockedIP(t *testing.T) {
	for _, missing := range []bool{false, true} {
		db, mock, err := sqlmock.New()
		require.NoError(t, err)
		t.Cleanup(func() { _ = db.Close() })
		rows := sqlmock.NewRows([]string{"key"})
		if !missing {
			rows.AddRow("secret")
		}
		mock.ExpectQuery(`UPDATE api_keys.*SET ip_blacklist = CASE.*WHERE id = \$1 AND deleted_at IS NULL.*RETURNING key`).WithArgs(int64(42), "2001:db8::1", service.ImageStudioKeyPurpose).WillReturnRows(rows)
		repo := newAPIKeyRepositoryWithSQL(nil, db)
		key, err := repo.AppendBlockedIP(context.Background(), 42, "2001:db8::1")
		if missing {
			require.ErrorIs(t, err, service.ErrAPIKeyNotFound)
		} else {
			require.NoError(t, err)
			require.Equal(t, "secret", key)
		}
		require.NoError(t, mock.ExpectationsWereMet())
	}
}
