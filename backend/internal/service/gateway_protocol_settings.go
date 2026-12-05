package service

import (
	"context"
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service/basispoints"
)

type GatewayProtocolSettings struct {
	ExcelBPSEnabled    bool   `json:"excel_bps_enabled"`
	ExcelImageBaseURL  string `json:"excel_image_base_url"`
	PrismEnabled       bool   `json:"prism_enabled"`
	PrismBaseURL       string `json:"prism_base_url"`
	PrismAPIKey        string `json:"prism_api_key,omitempty"`
	PrismKeyConfigured bool   `json:"prism_key_configured"`
	Recover400         bool   `json:"recover_400"`
	Recover409         bool   `json:"recover_409"`
}

var gatewayProtocolSettingKeys = []string{SettingKeyExcelBPSEnabled, SettingKeyExcelBPSImageBaseURL,
	SettingKeyPrismBrowserEnabled, SettingKeyPrismBrowserBaseURL, SettingKeyPrismBrowserAPIKey,
	SettingKeyOpenAI400OmitEncryptedHistoryEnabled, SettingKeyOpenAI409OmitEncryptedHistoryEnabled}

func (s *SettingService) GetGatewayProtocolSettings(ctx context.Context) (*GatewayProtocolSettings, error) {
	values, err := s.settingRepo.GetMultiple(ctx, gatewayProtocolSettingKeys)
	if err != nil {
		return nil, err
	}
	return &GatewayProtocolSettings{
		ExcelBPSEnabled:    values[SettingKeyExcelBPSEnabled] == "" || values[SettingKeyExcelBPSEnabled] == "true",
		ExcelImageBaseURL:  values[SettingKeyExcelBPSImageBaseURL],
		PrismEnabled:       values[SettingKeyPrismBrowserEnabled] == "true",
		PrismBaseURL:       firstNonEmpty(values[SettingKeyPrismBrowserBaseURL], "http://127.0.0.1:8319/v1"),
		PrismKeyConfigured: strings.TrimSpace(values[SettingKeyPrismBrowserAPIKey]) != "",
		Recover400:         values[SettingKeyOpenAI400OmitEncryptedHistoryEnabled] == "true",
		Recover409:         values[SettingKeyOpenAI409OmitEncryptedHistoryEnabled] == "true",
	}, nil
}

func (s *SettingService) SaveGatewayProtocolSettings(ctx context.Context, v GatewayProtocolSettings) error {
	v.ExcelImageBaseURL = strings.TrimSpace(v.ExcelImageBaseURL)
	v.PrismBaseURL = firstNonEmpty(v.PrismBaseURL, "http://127.0.0.1:8319/v1")
	v.PrismAPIKey = strings.TrimSpace(v.PrismAPIKey)
	if v.ExcelImageBaseURL != "" {
		if err := basispoints.ValidateImageRelayOrigin(v.ExcelImageBaseURL); err != nil {
			return infraerrors.BadRequest("INVALID_IMAGE_ORIGIN", err.Error())
		}
	}
	if _, err := prismBrowserAdapterURL(v.PrismBaseURL); err != nil {
		return infraerrors.BadRequest("INVALID_PRISM_ENDPOINT", err.Error())
	}
	if v.PrismEnabled && v.PrismAPIKey == "" {
		current, err := s.GetGatewayProtocolSettings(ctx)
		if err != nil {
			return err
		}
		if !current.PrismKeyConfigured {
			return infraerrors.BadRequest("PRISM_KEY_REQUIRED", "Prism bridge key is required")
		}
	}
	values := map[string]string{
		SettingKeyExcelBPSEnabled:                      strconv.FormatBool(v.ExcelBPSEnabled),
		SettingKeyExcelBPSImageBaseURL:                 v.ExcelImageBaseURL,
		SettingKeyPrismBrowserEnabled:                  strconv.FormatBool(v.PrismEnabled),
		SettingKeyPrismBrowserBaseURL:                  v.PrismBaseURL,
		SettingKeyOpenAI400OmitEncryptedHistoryEnabled: strconv.FormatBool(v.Recover400),
		SettingKeyOpenAI409OmitEncryptedHistoryEnabled: strconv.FormatBool(v.Recover409),
	}
	// Empty means unchanged, so a redacted GET followed by PUT cannot erase it.
	if v.PrismAPIKey != "" {
		values[SettingKeyPrismBrowserAPIKey] = v.PrismAPIKey
	}
	return s.settingRepo.SetMultiple(ctx, values)
}
