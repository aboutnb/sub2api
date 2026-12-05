package service

import (
	"context"
	"encoding/json"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type ExcelGrantImporter interface {
	ImportExcelCredentials(context.Context, int64, map[string]any, string, string, ExcelBPSCredentialState) (bool, error)
}

// ImportExcelGrant keeps the primary Codex credentials intact. Claims are checked
// against that account; only encrypted Excel credentials enter the separate store.
func (s *OpenAIOAuthReauthService) ImportExcelGrant(ctx context.Context, id int64, credentials map[string]any) error {
	if s == nil || s.encryptor == nil {
		return infraerrors.ServiceUnavailable("EXCEL_ENCRYPTION_REQUIRED", "Configure the persistent encryption key before importing Excel authorization")
	}
	if err := s.ensureDurableEncryption(); err != nil {
		return err
	}
	account, err := s.accountFor(ctx, id)
	if err != nil {
		return err
	}
	info, err := excelOAuthTokenInfo(credentials)
	if err == nil {
		err = validateReauthToken(account, info)
	}
	if err != nil {
		return infraerrors.BadRequest("INVALID_EXCEL_GRANT", "Excel authorization does not match this account or is expired")
	}
	repo, ok := s.repo.(OpenAIExcelOAuthRepository)
	importer, supported := s.repo.(ExcelGrantImporter)
	if !ok || !supported {
		return infraerrors.ServiceUnavailable("EXCEL_STORAGE_UNAVAILABLE", "Independent Excel credential storage is unavailable")
	}
	expected, err := repo.GetExcelCredentials(ctx, id)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(s.oauth.BuildAccountCredentials(info))
	if err != nil {
		return err
	}
	ciphertext, err := s.encryptor.Encrypt(string(raw))
	if err != nil {
		return err
	}
	changed, err := importer.ImportExcelCredentials(ctx, id, account.Credentials, expected, ciphertext, ExcelBPSGrantState(info.ExpiresAt))
	if err != nil {
		return err
	}
	if !changed {
		return infraerrors.Conflict("EXCEL_GRANT_CHANGED", "Account or Excel authorization changed; reload before retrying")
	}
	return nil
}
