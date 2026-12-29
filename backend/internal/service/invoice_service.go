package service

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/invoiceapplication"
	"github.com/Wei-Shaw/sub2api/ent/paymentorder"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/payment"
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/shopspring/decimal"
)

const (
	invoiceScope             = "invoice.apply"
	invoiceJSONBodyLimit     = 1 << 20
	invoicePDFBodyLimit      = 32 << 20
	invoiceRemotePageSize    = 100
	invoiceRemoteMaxPages    = 20
	invoiceTaxPollAttempts   = 3
	invoiceStatusDraft       = "draft"
	invoiceStatusAbandoned   = "abandoned"
	invoiceStatusSubmitting  = "submitting"
	invoiceStatusUnknown     = "submission_unknown"
	invoiceStatusAwaitingTax = "awaiting_tax_payment"
)

var invoiceClaimingStatuses = []string{
	invoiceStatusDraft,
	"failed",
	invoiceStatusSubmitting,
	invoiceStatusUnknown,
	invoiceStatusAwaitingTax,
	"pending",
	"approved",
	"completed",
}

type InvoiceService struct {
	entClient       *dbent.Client
	config          config.InvoiceIntegrationConfig
	settingsService *InvoiceSettingsService
	httpClient      *http.Client

	tokenMu        sync.Mutex
	accessToken    string
	tokenExpiry    time.Time
	tokenConfigKey string
	applyMu        sync.Mutex
	draftMu        sync.Mutex
}

type InvoiceConfigResponse struct {
	Enabled            bool   `json:"enabled"`
	SupportsTaxPayment bool   `json:"supports_tax_payment"`
	MaxOrders          int    `json:"max_orders"`
	FeePayer           string `json:"fee_payer"`
}

type InvoiceTaxCheckoutResponse struct {
	Application   *InvoiceApplicationResponse  `json:"application"`
	TaxPaidAmount string                       `json:"taxPaidAmount"`
	TaxDueAmount  string                       `json:"taxDueAmount"`
	TaxPayments   map[string]InvoiceTaxPayment `json:"taxPayments,omitempty"`
}

type InvoiceTaxPayment struct {
	TaxOrderNo string `json:"taxOrderNo"`
	PayURL     string `json:"payUrl"`
}

type InvoiceDraftResponse struct {
	DraftID     int64          `json:"draft_id"`
	OrderIDs    []int64        `json:"order_ids"`
	NeedPayTax  bool           `json:"need_pay_tax"`
	Validation  map[string]any `json:"validation"`
	TaxOrderNos []string       `json:"tax_order_nos"`
}

type InvoiceTaxStatusResponse struct {
	Paid        bool           `json:"paid"`
	Ready       bool           `json:"ready"`
	Validation  map[string]any `json:"validation,omitempty"`
	TaxOrderNos []string       `json:"tax_order_nos"`
}

type InvoiceApplyRequest struct {
	BuyerType        string `json:"buyer_type"`
	Title            string `json:"title"`
	TaxpayerID       string `json:"taxpayer_id"`
	BuyerAddress     string `json:"buyer_address"`
	BuyerPhone       string `json:"buyer_phone"`
	BuyerBank        string `json:"buyer_bank"`
	BuyerBankAccount string `json:"buyer_bank_account"`
	RecipientEmail   string `json:"recipient_email"`
}

type InvoiceApplicationResponse struct {
	ID             int64     `json:"id"`
	ExternalID     string    `json:"external_id,omitempty"`
	OrderIDs       []int64   `json:"order_ids"`
	OrderNos       []string  `json:"order_nos"`
	NeedPayTax     bool      `json:"need_pay_tax"`
	TaxOrderNos    []string  `json:"tax_order_nos"`
	Status         string    `json:"status"`
	Title          string    `json:"title,omitempty"`
	RecipientEmail string    `json:"recipient_email,omitempty"`
	TotalAmount    string    `json:"total_amount"`
	Currency       string    `json:"currency"`
	TaxAmount      string    `json:"tax_amount,omitempty"`
	TaxPaidAmount  string    `json:"tax_paid_amount,omitempty"`
	TaxDueAmount   string    `json:"tax_due_amount,omitempty"`
	RequestID      string    `json:"request_id,omitempty"`
	ErrorCode      string    `json:"error_code,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// InvoiceOrderStatuses returns the latest local invoice workflow status for the
// requested orders. Canceled and rejected applications are intentionally
// excluded because those orders are eligible for a new invoice request.
func (s *InvoiceService) InvoiceOrderStatuses(ctx context.Context, userID int64, orderIDs []int64) (map[int64]string, error) {
	statuses := make(map[int64]string)
	if s == nil || s.entClient == nil || userID <= 0 || len(orderIDs) == 0 {
		return statuses, nil
	}

	wanted := make(map[int64]struct{}, len(orderIDs))
	for _, orderID := range orderIDs {
		if orderID > 0 {
			wanted[orderID] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return statuses, nil
	}

	applications, err := s.entClient.InvoiceApplication.Query().
		Where(
			invoiceapplication.UserIDEQ(userID),
			invoiceapplication.StatusIn(invoiceClaimingStatuses...),
		).
		Order(dbent.Desc(invoiceapplication.FieldUpdatedAt)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query invoice order statuses: %w", err)
	}
	for _, application := range applications {
		for _, orderID := range application.OrderIds {
			if _, ok := wanted[orderID]; !ok {
				continue
			}
			// Applications are ordered newest first, so the first matching
			// application is the current state for an order.
			if _, exists := statuses[orderID]; !exists {
				statuses[orderID] = application.Status
			}
		}
	}
	return statuses, nil
}

type InvoicePDF struct {
	Body               io.ReadCloser
	ContentLength      int64
	ContentType        string
	ContentDisposition string
}

type invoiceTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
	Scope       string `json:"scope"`
}

type invoiceEnvelope struct {
	Code      any             `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"requestId"`
}

type invoiceUpstreamError struct {
	StatusCode int
	Code       string
	Message    string
	RequestID  string
}

func (e *invoiceUpstreamError) Error() string {
	return fmt.Sprintf("invoice upstream error: status=%d code=%s request_id=%s", e.StatusCode, e.Code, e.RequestID)
}

func NewInvoiceService(entClient *dbent.Client, cfg *config.Config) *InvoiceService {
	timeout := time.Duration(cfg.Invoice.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &InvoiceService{entClient: entClient, config: cfg.Invoice, httpClient: client}
}

func (s *InvoiceService) SetSettingsService(settings *InvoiceSettingsService) {
	s.settingsService = settings
}

func (s *InvoiceService) Config(ctx context.Context) (InvoiceConfigResponse, error) {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return InvoiceConfigResponse{}, err
	}
	feePayer, err := s.invoiceFeePayer(ctx)
	if err != nil {
		return InvoiceConfigResponse{}, err
	}
	return InvoiceConfigResponse{
		Enabled:            invoiceConfigEnabled(cfg),
		SupportsTaxPayment: true,
		// Zero communicates that the current upstream contract has no fixed cap.
		MaxOrders: 0,
		FeePayer:  feePayer,
	}, nil
}

// ResolveInvoiceNeedPayTax applies the server-owned fee policy. The caller's
// requested branch is honored only when an administrator allows user choice.
func (s *InvoiceService) ResolveInvoiceNeedPayTax(ctx context.Context, requested bool) (bool, error) {
	feePayer, err := s.invoiceFeePayer(ctx)
	if err != nil {
		return false, err
	}
	switch feePayer {
	case InvoiceFeePayerPlatform:
		return false, nil
	case InvoiceFeePayerUserChoice:
		return requested, nil
	default:
		return true, nil
	}
}

func (s *InvoiceService) ValidateOrders(ctx context.Context, userID int64, orderIDs []int64, needPayTax bool) (*InvoiceDraftResponse, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	s.draftMu.Lock()
	defer s.draftMu.Unlock()

	orders, normalizedIDs, orderNos, err := s.resolveOwnedCompletedOrders(ctx, userID, orderIDs)
	if err != nil {
		return nil, err
	}
	_ = orders
	activeDraft, err := s.currentDraft(ctx, userID)
	if err != nil {
		return nil, err
	}
	if activeDraft != nil {
		if sameInvoiceOrderIDs(activeDraft.OrderIds, normalizedIDs) && activeDraft.NeedPayTax == needPayTax {
			return invoiceDraftResponse(activeDraft), nil
		}
		return nil, infraerrors.Conflict("INVOICE_DRAFT_ACTIVE", "complete or resume the existing invoice draft before starting another")
	}
	if err := s.ensureOrdersNotClaimed(ctx, normalizedIDs, 0); err != nil {
		return nil, err
	}

	validation, err := s.validateRemoteOrders(ctx, orderNos, needPayTax, nil)
	if err != nil {
		return nil, invoicePublicError(err)
	}
	draft, err := s.entClient.InvoiceApplication.Create().
		SetUserID(userID).
		SetOrderIds(normalizedIDs).
		SetOrderNos(orderNos).
		SetNeedPayTax(needPayTax).
		SetValidationSnapshot(validation).
		SetTotalAmount(invoiceAmount(validation)).
		SetCurrency(defaultString(mapString(validation, "currency"), "CNY")).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("create invoice draft: %w", err)
	}
	return invoiceDraftResponse(draft), nil
}

// CurrentDraft returns the sole in-progress draft so a browser reload can resume it.
func (s *InvoiceService) CurrentDraft(ctx context.Context, userID int64) (*InvoiceDraftResponse, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	draft, err := s.currentDraft(ctx, userID)
	if err != nil || draft == nil {
		return nil, err
	}
	return invoiceDraftResponse(draft), nil
}

// AbandonDraft only releases a no-tax draft. A tax checkout can have been paid
// outside the browser, so it must remain recoverable until submitted.
func (s *InvoiceService) AbandonDraft(ctx context.Context, userID, draftID int64) error {
	if err := s.requireConfigured(ctx); err != nil {
		return err
	}
	draft, err := s.getOwnedApplication(ctx, userID, draftID)
	if err != nil {
		return err
	}
	if draft.Status != invoiceStatusDraft && draft.Status != "failed" {
		return infraerrors.Conflict("INVOICE_DRAFT_NOT_ACTIVE", "invoice draft is no longer active")
	}
	if draft.NeedPayTax {
		return infraerrors.Conflict("INVOICE_TAX_DRAFT_MUST_RESUME", "a tax invoice draft must be resumed to preserve any tax payment")
	}
	if _, err := draft.Update().SetStatus(invoiceStatusAbandoned).Save(ctx); err != nil {
		return fmt.Errorf("abandon invoice draft: %w", err)
	}
	return nil
}

func (s *InvoiceService) CheckTaxPayment(ctx context.Context, userID, draftID int64, taxOrderNo string) (*InvoiceTaxStatusResponse, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	draft, err := s.getOwnedApplication(ctx, userID, draftID)
	if err != nil {
		return nil, err
	}
	// Save-first applications are reconciled against the same remote record.
	// Their source orders are already claimed, so do not validate or submit a
	// second application after the payment callback.
	if draft.ExternalID != nil && *draft.ExternalID != "" && draft.Status == invoiceStatusAwaitingTax {
		taxOrderNo = strings.TrimSpace(taxOrderNo)
		if !containsString(draft.TaxOrderNos, taxOrderNo) {
			return nil, infraerrors.BadRequest("INVOICE_INVALID_TAX_ORDERS", "tax order does not belong to this invoice application")
		}
		_, paid, err := s.pollRemoteTaxPaymentStatus(ctx, taxOrderNo)
		if err != nil {
			return nil, invoicePublicError(err)
		}
		if !paid {
			return &InvoiceTaxStatusResponse{Paid: false, Ready: false, TaxOrderNos: append([]string(nil), draft.TaxOrderNos...)}, nil
		}
		checkout, err := s.GetTaxPayments(ctx, userID, draftID)
		if err != nil {
			return nil, err
		}
		ready := checkout.TaxDueAmount == "0.00" || checkout.Application.Status == "pending"
		return &InvoiceTaxStatusResponse{
			Paid: true, Ready: ready,
			Validation:  invoiceApplicationValidation(checkout.Application),
			TaxOrderNos: append([]string(nil), draft.TaxOrderNos...),
		}, nil
	}
	if !draft.NeedPayTax || draft.Status != invoiceStatusDraft {
		return nil, infraerrors.BadRequest("INVOICE_TAX_PAYMENT_NOT_REQUIRED", "invoice tax payment is not required")
	}
	taxOrderNo = strings.TrimSpace(taxOrderNo)
	if !taxOrderBelongsToValidation(draft.ValidationSnapshot, taxOrderNo) && !containsString(draft.TaxOrderNos, taxOrderNo) {
		return nil, infraerrors.BadRequest("INVOICE_INVALID_TAX_ORDERS", "tax order does not belong to this invoice draft")
	}

	_, paid, err := s.pollRemoteTaxPaymentStatus(ctx, taxOrderNo)
	if err != nil {
		return nil, invoicePublicError(err)
	}
	if !paid {
		return &InvoiceTaxStatusResponse{Paid: false, Ready: false, TaxOrderNos: append([]string(nil), draft.TaxOrderNos...)}, nil
	}

	taxOrderNos := appendUniqueString(draft.TaxOrderNos, taxOrderNo)
	validation, err := s.validateRemoteOrders(ctx, draft.OrderNos, true, taxOrderNos)
	if err != nil {
		return nil, invoicePublicError(err)
	}
	ready := mapString(validation, "taxDueAmount") == "0.00"
	_, err = draft.Update().
		SetTaxOrderNos(taxOrderNos).
		SetValidationSnapshot(validation).
		SetTotalAmount(invoiceAmount(validation)).
		SetCurrency(defaultString(mapString(validation, "currency"), draft.Currency)).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("update invoice tax reconciliation: %w", err)
	}
	return &InvoiceTaxStatusResponse{Paid: true, Ready: ready, Validation: validation, TaxOrderNos: taxOrderNos}, nil
}

func (s *InvoiceService) Apply(ctx context.Context, userID, draftID int64, input InvoiceApplyRequest) (*InvoiceApplicationResponse, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	input = normalizeInvoiceApplyRequest(input)
	if err := validateInvoiceApplyRequest(input); err != nil {
		return nil, err
	}

	s.applyMu.Lock()
	defer s.applyMu.Unlock()

	draft, err := s.getOwnedApplication(ctx, userID, draftID)
	if err != nil {
		return nil, err
	}
	if draft.ExternalID != nil && *draft.ExternalID != "" {
		return invoiceApplicationResponse(draft), nil
	}
	if draft.Status != invoiceStatusDraft && draft.Status != "failed" {
		return nil, infraerrors.Conflict("INVOICE_SUBMISSION_IN_PROGRESS", "invoice application is already being submitted")
	}
	if err := s.ensureOrdersNotClaimed(ctx, draft.OrderIds, draft.ID); err != nil {
		return nil, err
	}

	draft, err = draft.Update().
		SetStatus(invoiceStatusSubmitting).
		SetTitle(input.Title).
		SetRecipientEmail(input.RecipientEmail).
		ClearErrorCode().ClearErrorMessage().ClearRequestID().
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("mark invoice application submitting: %w", err)
	}

	payload := map[string]any{
		"orderNos":       draft.OrderNos,
		"buyerType":      input.BuyerType,
		"title":          input.Title,
		"taxpayerId":     input.TaxpayerID,
		"recipientEmail": input.RecipientEmail,
	}
	setNonEmpty(payload, "buyerAddress", input.BuyerAddress)
	setNonEmpty(payload, "buyerPhone", input.BuyerPhone)
	setNonEmpty(payload, "buyerBank", input.BuyerBank)
	setNonEmpty(payload, "buyerBankAccount", input.BuyerBankAccount)
	if draft.NeedPayTax {
		payload["needPayTax"] = true
		// New applications are saved before checkout. Keep genuine legacy paid
		// orders when resuming an old draft, but never manufacture a tax order.
		if len(draft.TaxOrderNos) > 0 {
			payload["taxOrderNos"] = draft.TaxOrderNos
		}
	}

	remote, err := s.createRemoteApplication(ctx, payload)
	if err != nil {
		status := "failed"
		var upstream *invoiceUpstreamError
		if !errors.As(err, &upstream) {
			status = invoiceStatusUnknown
		}
		update := draft.Update().SetStatus(status)
		if upstream != nil {
			update.SetNillableErrorCode(nonEmptyStringPtr(upstream.Code)).
				SetNillableErrorMessage(nonEmptyStringPtr(upstream.Message)).
				SetNillableRequestID(nonEmptyStringPtr(upstream.RequestID))
		} else {
			update.SetErrorCode("INVOICE_SUBMISSION_UNKNOWN").SetErrorMessage("invoice submission result is unknown")
		}
		_, _ = update.Save(ctx)
		return nil, invoicePublicError(err)
	}

	externalID := mapIdentifier(remote, "id")
	if externalID == "" {
		_, _ = draft.Update().SetStatus(invoiceStatusUnknown).SetErrorCode("INVOICE_INVALID_RESPONSE").SetErrorMessage("invoice application ID is missing").Save(ctx)
		return nil, infraerrors.ServiceUnavailable("INVOICE_INVALID_RESPONSE", "invoice service returned an invalid response")
	}
	status := defaultString(strings.ToLower(mapString(remote, "status")), "pending")
	validation := cloneInvoiceMap(draft.ValidationSnapshot)
	for _, key := range []string{"totalAmount", "currency", "taxAmount", "taxPaidAmount", "taxDueAmount"} {
		if value, ok := remote[key]; ok {
			validation[key] = value
		}
	}
	draft, err = draft.Update().
		SetExternalID(externalID).
		SetStatus(status).
		SetValidationSnapshot(validation).
		SetTotalAmount(defaultString(mapString(validation, "invoiceAmount"), defaultString(mapString(validation, "totalAmount"), draft.TotalAmount))).
		SetCurrency(defaultString(mapString(validation, "currency"), draft.Currency)).
		SetExternalSnapshot(remote).
		ClearErrorCode().ClearErrorMessage().ClearRequestID().
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("save invoice application result: %w", err)
	}
	return invoiceApplicationResponse(draft), nil
}

// GetTaxPayments creates or reuses the tax checkout for a saved application.
// The source orders are already claimed by the application and are never
// revalidated or submitted a second time after payment.
func (s *InvoiceService) GetTaxPayments(ctx context.Context, userID, applicationID int64) (*InvoiceTaxCheckoutResponse, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	application, err := s.getOwnedApplication(ctx, userID, applicationID)
	if err != nil {
		return nil, err
	}
	if application.ExternalID == nil || *application.ExternalID == "" {
		return nil, infraerrors.Conflict("INVOICE_TAX_PAYMENT_NOT_READY", "invoice application has not been saved remotely")
	}
	if !application.NeedPayTax || (application.Status != invoiceStatusAwaitingTax && application.Status != "pending") {
		return nil, infraerrors.Conflict("INVOICE_TAX_PAYMENT_NOT_REQUIRED", "invoice tax payment is not required")
	}
	path := "/api/v1/invoices/" + url.PathEscape(*application.ExternalID) + "/tax-payments"
	var result struct {
		Application   map[string]any               `json:"application"`
		TaxPaidAmount string                       `json:"taxPaidAmount"`
		TaxDueAmount  string                       `json:"taxDueAmount"`
		TaxPayments   map[string]InvoiceTaxPayment `json:"taxPayments"`
	}
	if err := s.doJSON(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, invoicePublicError(err)
	}
	status := strings.ToLower(mapString(result.Application, "status"))
	if status == "" {
		status = application.Status
	}
	validation := cloneInvoiceMap(application.ValidationSnapshot)
	for _, key := range []string{"taxAmount", "taxPaidAmount", "taxDueAmount", "totalAmount", "currency"} {
		if value, ok := result.Application[key]; ok {
			validation[key] = value
		}
	}
	if result.TaxPaidAmount != "" {
		validation["taxPaidAmount"] = result.TaxPaidAmount
	}
	if result.TaxDueAmount != "" {
		validation["taxDueAmount"] = result.TaxDueAmount
	}
	taxOrderNos := append([]string(nil), application.TaxOrderNos...)
	for _, payment := range result.TaxPayments {
		if payment.TaxOrderNo != "" {
			taxOrderNos = appendUniqueString(taxOrderNos, payment.TaxOrderNo)
		}
	}
	update := application.Update().SetStatus(status).SetExternalSnapshot(result.Application).
		SetValidationSnapshot(validation).SetTaxOrderNos(taxOrderNos)
	if id := mapIdentifier(result.Application, "id"); id != "" && (application.ExternalID == nil || *application.ExternalID == "") {
		update.SetExternalID(id)
	}
	if _, err := update.Save(ctx); err != nil {
		return nil, fmt.Errorf("save invoice tax checkout state: %w", err)
	}
	updated, err := s.getOwnedApplication(ctx, userID, applicationID)
	if err != nil {
		return nil, err
	}
	return &InvoiceTaxCheckoutResponse{
		Application:   invoiceApplicationResponse(updated),
		TaxPaidAmount: result.TaxPaidAmount,
		TaxDueAmount:  result.TaxDueAmount,
		TaxPayments:   result.TaxPayments,
	}, nil
}

func (s *InvoiceService) ListApplications(ctx context.Context, userID int64, page, pageSize int) ([]InvoiceApplicationResponse, int, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, 0, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	query := s.entClient.InvoiceApplication.Query().Where(
		invoiceapplication.UserIDEQ(userID),
		invoiceapplication.Or(
			invoiceapplication.ExternalIDNotNil(),
			invoiceapplication.StatusIn(invoiceStatusUnknown, invoiceStatusSubmitting, "failed"),
		),
	)
	total, err := query.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count invoice applications: %w", err)
	}
	items, err := query.Order(dbent.Desc(invoiceapplication.FieldCreatedAt)).Limit(pageSize).Offset((page - 1) * pageSize).All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list invoice applications: %w", err)
	}
	// A remote status refresh is best-effort. Locally persisted ownership and the
	// last known state remain useful when XZNOAuth is temporarily unavailable.
	_ = s.syncRemoteApplications(ctx, items)
	result := make([]InvoiceApplicationResponse, 0, len(items))
	for _, item := range items {
		result = append(result, *invoiceApplicationResponse(item))
	}
	return result, total, nil
}

func (s *InvoiceService) Cancel(ctx context.Context, userID, applicationID int64) (*InvoiceApplicationResponse, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	application, err := s.getOwnedApplication(ctx, userID, applicationID)
	if err != nil {
		return nil, err
	}
	if application.ExternalID == nil || *application.ExternalID == "" {
		return nil, infraerrors.Conflict("INVOICE_CANNOT_CANCEL", "invoice application has no confirmed remote record")
	}
	if application.Status != invoiceStatusAwaitingTax && application.Status != "pending" && application.Status != "approved" {
		return nil, infraerrors.Conflict("INVOICE_CANNOT_CANCEL", "invoice application cannot be canceled in its current status")
	}
	remote, err := s.cancelRemoteApplication(ctx, *application.ExternalID)
	if err != nil {
		return nil, invoicePublicError(err)
	}
	status := defaultString(strings.ToLower(mapString(remote, "status")), "canceled")
	application, err = application.Update().SetStatus(status).SetExternalSnapshot(remote).Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("save canceled invoice application: %w", err)
	}
	return invoiceApplicationResponse(application), nil
}

func (s *InvoiceService) DownloadPDF(ctx context.Context, userID, applicationID int64) (*InvoicePDF, error) {
	if err := s.requireConfigured(ctx); err != nil {
		return nil, err
	}
	application, err := s.getOwnedApplication(ctx, userID, applicationID)
	if err != nil {
		return nil, err
	}
	if application.ExternalID == nil || *application.ExternalID == "" || application.Status != "completed" {
		return nil, infraerrors.Conflict("INVOICE_PDF_NOT_READY", "invoice PDF is not ready")
	}
	return s.downloadRemotePDF(ctx, *application.ExternalID)
}

func (s *InvoiceService) requireConfigured(ctx context.Context) error {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return err
	}
	if !invoiceConfigEnabled(cfg) {
		return infraerrors.ServiceUnavailable("INVOICE_NOT_CONFIGURED", "invoice service is not configured")
	}
	return nil
}

func invoiceConfigEnabled(cfg config.InvoiceIntegrationConfig) bool {
	return cfg.Enabled && cfg.ClientID != "" && cfg.ClientSecret != "" && cfg.BaseURL != ""
}

func (s *InvoiceService) effectiveConfig(ctx context.Context) (config.InvoiceIntegrationConfig, error) {
	if s.settingsService != nil {
		return s.settingsService.EffectiveConfig(ctx)
	}
	return s.config, nil
}

func (s *InvoiceService) invoiceFeePayer(ctx context.Context) (string, error) {
	if s.settingsService == nil {
		return InvoiceFeePayerCustomer, nil
	}
	return s.settingsService.FeePayer(ctx)
}

func (s *InvoiceService) resolveOwnedCompletedOrders(ctx context.Context, userID int64, orderIDs []int64) ([]*dbent.PaymentOrder, []int64, []string, error) {
	normalized, err := normalizeInvoiceOrderIDs(orderIDs)
	if err != nil {
		return nil, nil, nil, err
	}
	orders, err := s.entClient.PaymentOrder.Query().Where(
		paymentorder.UserIDEQ(userID),
		paymentorder.IDIn(normalized...),
		paymentorder.StatusEQ(payment.OrderStatusCompleted),
		paymentorder.PaymentTypeNotIn("usdt", legacyBSCDepositPaymentType),
	).All(ctx)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("query invoice orders: %w", err)
	}
	if len(orders) != len(normalized) {
		return nil, nil, nil, infraerrors.BadRequest("INVOICE_ORDER_NOT_ELIGIBLE", "one or more orders are not eligible for invoicing")
	}
	byID := make(map[int64]*dbent.PaymentOrder, len(orders))
	for _, order := range orders {
		byID[order.ID] = order
	}
	ordered := make([]*dbent.PaymentOrder, 0, len(normalized))
	orderNos := make([]string, 0, len(normalized))
	for _, id := range normalized {
		order := byID[id]
		orderNo := strings.TrimSpace(order.OutTradeNo)
		if orderNo == "" {
			orderNo = strings.TrimSpace(order.PaymentTradeNo)
		}
		if orderNo == "" {
			return nil, nil, nil, infraerrors.BadRequest("INVOICE_ORDER_NOT_ELIGIBLE", "an order is missing a verifiable payment number")
		}
		ordered = append(ordered, order)
		orderNos = append(orderNos, orderNo)
	}
	return ordered, normalized, orderNos, nil
}

func (s *InvoiceService) ensureOrdersNotClaimed(ctx context.Context, orderIDs []int64, excludeID int64) error {
	query := s.entClient.InvoiceApplication.Query().Where(invoiceapplication.StatusIn(invoiceClaimingStatuses...))
	if excludeID > 0 {
		query = query.Where(invoiceapplication.IDNEQ(excludeID))
	}
	applications, err := query.All(ctx)
	if err != nil {
		return fmt.Errorf("query claimed invoice orders: %w", err)
	}
	wanted := make(map[int64]struct{}, len(orderIDs))
	for _, id := range orderIDs {
		wanted[id] = struct{}{}
	}
	for _, application := range applications {
		for _, id := range application.OrderIds {
			if _, ok := wanted[id]; ok {
				return infraerrors.Conflict("INVOICE_ORDER_ALREADY_CLAIMED", "one or more orders already belong to an invoice application")
			}
		}
	}
	return nil
}

func (s *InvoiceService) getOwnedApplication(ctx context.Context, userID, id int64) (*dbent.InvoiceApplication, error) {
	application, err := s.entClient.InvoiceApplication.Query().Where(
		invoiceapplication.IDEQ(id),
		invoiceapplication.UserIDEQ(userID),
	).Only(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, infraerrors.NotFound("NOT_FOUND", "invoice application not found")
		}
		return nil, fmt.Errorf("query invoice application: %w", err)
	}
	return application, nil
}

func (s *InvoiceService) currentDraft(ctx context.Context, userID int64) (*dbent.InvoiceApplication, error) {
	draft, err := s.entClient.InvoiceApplication.Query().Where(
		invoiceapplication.UserIDEQ(userID),
		invoiceapplication.StatusIn(invoiceStatusDraft, "failed"),
	).Order(dbent.Desc(invoiceapplication.FieldUpdatedAt)).First(ctx)
	if err == nil {
		return draft, nil
	}
	if dbent.IsNotFound(err) {
		return nil, nil
	}
	return nil, fmt.Errorf("query active invoice draft: %w", err)
}

func (s *InvoiceService) validateRemoteOrders(ctx context.Context, orderNos []string, needPayTax bool, taxOrderNos []string) (map[string]any, error) {
	payload := map[string]any{"orderNos": orderNos, "createTaxPayments": false}
	if needPayTax {
		payload["needPayTax"] = true
		if len(taxOrderNos) > 0 {
			payload["taxOrderNos"] = taxOrderNos
		}
	}
	var result map[string]any
	if err := s.doJSON(ctx, http.MethodPost, "/api/v1/invoice-orders/validate", payload, &result); err != nil {
		return nil, err
	}
	if err := setInvoiceAmount(result, needPayTax); err != nil {
		return nil, err
	}
	return result, nil
}

func setInvoiceAmount(validation map[string]any, needPayTax bool) error {
	if validation == nil {
		return &invoiceUpstreamError{StatusCode: http.StatusBadGateway, Code: "INVOICE_INVALID_RESPONSE", Message: "invoice validation response is empty"}
	}
	orderAmount, err := parseInvoiceMoney(validation, "totalAmount")
	if err != nil {
		return err
	}
	if !needPayTax {
		// Merchant-side fees must never change the amount shown or submitted as the user's invoice total.
		validation["invoiceAmount"] = orderAmount.StringFixed(2)
		return nil
	}

	taxAmount, err := parseInvoiceMoney(validation, "taxAmount")
	if err != nil {
		return err
	}
	taxPaidAmount, err := parseInvoiceMoney(validation, "taxPaidAmount")
	if err != nil {
		return err
	}
	taxDueAmount, err := parseInvoiceMoney(validation, "taxDueAmount")
	if err != nil {
		return err
	}
	if taxPaidAmount.GreaterThan(taxAmount) || !taxDueAmount.Equal(taxAmount.Sub(taxPaidAmount)) {
		return &invoiceUpstreamError{StatusCode: http.StatusBadGateway, Code: "INVOICE_INVALID_RESPONSE", Message: "invoice tax amounts are inconsistent"}
	}

	expectedInvoiceAmount := orderAmount.Add(taxAmount)
	if provided := mapString(validation, "invoiceAmount"); provided != "" {
		providedAmount, err := decimal.NewFromString(provided)
		if err != nil || !providedAmount.Equal(expectedInvoiceAmount) {
			return &invoiceUpstreamError{StatusCode: http.StatusBadGateway, Code: "INVOICE_INVALID_RESPONSE", Message: "invoice amount is inconsistent"}
		}
	}
	validation["taxAmount"] = taxAmount.StringFixed(2)
	validation["taxPaidAmount"] = taxPaidAmount.StringFixed(2)
	validation["taxDueAmount"] = taxDueAmount.StringFixed(2)
	validation["invoiceAmount"] = expectedInvoiceAmount.StringFixed(2)
	return nil
}

func parseInvoiceMoney(validation map[string]any, key string) (decimal.Decimal, error) {
	amount, err := decimal.NewFromString(mapString(validation, key))
	if err != nil || amount.IsNegative() {
		return decimal.Zero, &invoiceUpstreamError{StatusCode: http.StatusBadGateway, Code: "INVOICE_INVALID_RESPONSE", Message: "invoice " + key + " is invalid"}
	}
	return amount, nil
}

func invoiceAmount(validation map[string]any) string {
	return defaultString(mapString(validation, "invoiceAmount"), mapString(validation, "totalAmount"))
}

func (s *InvoiceService) checkRemoteTaxStatus(ctx context.Context, taxOrderNo string) (map[string]any, error) {
	var result map[string]any
	if err := s.doJSON(ctx, http.MethodPost, "/api/v1/invoice-tax-payments/status", map[string]string{"taxOrderNo": taxOrderNo}, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *InvoiceService) pollRemoteTaxPaymentStatus(ctx context.Context, taxOrderNo string) (map[string]any, bool, error) {
	var status map[string]any
	for attempt := 0; attempt < invoiceTaxPollAttempts; attempt++ {
		var err error
		status, err = s.checkRemoteTaxStatus(ctx, taxOrderNo)
		if err != nil {
			return nil, false, err
		}
		if mapBool(status, "paid") {
			return status, true, nil
		}
		if attempt == invoiceTaxPollAttempts-1 {
			break
		}
		backoff := time.Duration(1<<uint(attempt)) * time.Second
		timer := time.NewTimer(backoff)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return nil, false, ctx.Err()
		case <-timer.C:
		}
	}
	return status, false, nil
}

func (s *InvoiceService) createRemoteApplication(ctx context.Context, payload map[string]any) (map[string]any, error) {
	var result map[string]any
	if err := s.doJSON(ctx, http.MethodPost, "/api/v1/invoices", payload, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *InvoiceService) cancelRemoteApplication(ctx context.Context, externalID string) (map[string]any, error) {
	var result map[string]any
	path := "/api/v1/invoices/" + url.PathEscape(externalID) + "/cancel"
	if err := s.doJSON(ctx, http.MethodPost, path, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *InvoiceService) syncRemoteApplications(ctx context.Context, local []*dbent.InvoiceApplication) error {
	wanted := make(map[string]*dbent.InvoiceApplication)
	unconfirmed := make(map[string]*dbent.InvoiceApplication)
	for _, application := range local {
		if application.ExternalID != nil && *application.ExternalID != "" {
			wanted[*application.ExternalID] = application
		} else if application.Status == invoiceStatusUnknown || application.Status == invoiceStatusSubmitting {
			key := invoiceOrderSetKey(application.OrderNos)
			if key != "" {
				unconfirmed[key] = application
			}
		}
	}
	if len(wanted) == 0 && len(unconfirmed) == 0 {
		return nil
	}
	for page := 1; page <= invoiceRemoteMaxPages && (len(wanted) > 0 || len(unconfirmed) > 0); page++ {
		var data struct {
			Items    []map[string]any `json:"items"`
			Total    int              `json:"total"`
			Page     int              `json:"page"`
			PageSize int              `json:"pageSize"`
		}
		path := fmt.Sprintf("/api/v1/invoices?page=%d&pageSize=%d", page, invoiceRemotePageSize)
		if err := s.doJSON(ctx, http.MethodGet, path, nil, &data); err != nil {
			return err
		}
		for _, remote := range data.Items {
			externalID := mapIdentifier(remote, "id")
			application, ok := wanted[externalID]
			if !ok {
				application, ok = unconfirmed[invoiceOrderSetKey(mapStringSlice(remote, "orderNos"))]
				if !ok || externalID == "" {
					continue
				}
			}
			status := strings.ToLower(mapString(remote, "status"))
			update := application.Update().SetExternalSnapshot(remote)
			if application.ExternalID == nil || *application.ExternalID == "" {
				update.SetExternalID(externalID)
			}
			if status != "" {
				update.SetStatus(status)
			}
			if updated, err := update.Save(ctx); err == nil {
				application.ExternalID = updated.ExternalID
				application.Status = updated.Status
				application.ExternalSnapshot = updated.ExternalSnapshot
				application.UpdatedAt = updated.UpdatedAt
			}
			delete(wanted, externalID)
			delete(unconfirmed, invoiceOrderSetKey(application.OrderNos))
		}
		if len(data.Items) == 0 || (data.Total > 0 && page*invoiceRemotePageSize >= data.Total) {
			break
		}
	}
	return nil
}

func (s *InvoiceService) downloadRemotePDF(ctx context.Context, externalID string) (*InvoicePDF, error) {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !invoiceConfigEnabled(cfg) {
		return nil, infraerrors.ServiceUnavailable("INVOICE_NOT_CONFIGURED", "invoice service is not configured")
	}
	client := s.httpClientForConfig(cfg)
	path := "/api/v1/invoices/" + url.PathEscape(externalID) + "/pdf"
	for attempt := 0; attempt < 2; attempt++ {
		token, err := s.getAccessTokenForConfig(ctx, cfg, client, attempt > 0)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, invoiceEndpoint(cfg, path), nil)
		if err != nil {
			return nil, fmt.Errorf("create invoice PDF request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/pdf")
		resp, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("download invoice PDF: %w", err)
		}
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			if attempt == 0 {
				_ = resp.Body.Close()
				s.invalidateToken(token)
				continue
			}
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			err := decodeInvoiceUpstreamError(resp)
			_ = resp.Body.Close()
			return nil, err
		}
		if resp.ContentLength > invoicePDFBodyLimit {
			_ = resp.Body.Close()
			return nil, infraerrors.ServiceUnavailable("INVOICE_PDF_TOO_LARGE", "invoice PDF exceeds the download limit")
		}
		contentType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
		if !strings.EqualFold(contentType, "application/pdf") {
			_ = resp.Body.Close()
			return nil, infraerrors.ServiceUnavailable("INVOICE_INVALID_RESPONSE", "invoice service returned a non-PDF response")
		}
		return &InvoicePDF{
			Body:               &limitedReadCloser{Reader: io.LimitReader(resp.Body, invoicePDFBodyLimit+1), Closer: resp.Body},
			ContentLength:      resp.ContentLength,
			ContentType:        resp.Header.Get("Content-Type"),
			ContentDisposition: resp.Header.Get("Content-Disposition"),
		}, nil
	}
	return nil, infraerrors.ServiceUnavailable("INVOICE_DOWNLOAD_FAILED", "invoice PDF download failed")
}

func (s *InvoiceService) doJSON(ctx context.Context, method, path string, payload any, out any) error {
	var encoded []byte
	var err error
	if payload != nil {
		encoded, err = json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode invoice request: %w", err)
		}
	}
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return err
	}
	if !invoiceConfigEnabled(cfg) {
		return infraerrors.ServiceUnavailable("INVOICE_NOT_CONFIGURED", "invoice service is not configured")
	}
	client := s.httpClientForConfig(cfg)
	for attempt := 0; attempt < 2; attempt++ {
		token, err := s.getAccessTokenForConfig(ctx, cfg, client, attempt > 0)
		if err != nil {
			return err
		}
		var body io.Reader
		if encoded != nil {
			body = bytes.NewReader(encoded)
		}
		req, err := http.NewRequestWithContext(ctx, method, invoiceEndpoint(cfg, path), body)
		if err != nil {
			return fmt.Errorf("create invoice request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/json")
		if encoded != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("invoice request failed: %w", err)
		}
		result, err := decodeInvoiceEnvelope(resp, out)
		_ = resp.Body.Close()
		if err == nil {
			return nil
		}
		if attempt == 0 && isInvoiceAuthFailure(resp.StatusCode, result) {
			s.invalidateToken(token)
			continue
		}
		return err
	}
	return infraerrors.ServiceUnavailable("INVOICE_AUTH_FAILED", "invoice service authentication failed")
}

func (s *InvoiceService) getAccessToken(ctx context.Context, force bool) (string, error) {
	cfg, err := s.effectiveConfig(ctx)
	if err != nil {
		return "", err
	}
	if !invoiceConfigEnabled(cfg) {
		return "", infraerrors.ServiceUnavailable("INVOICE_NOT_CONFIGURED", "invoice service is not configured")
	}
	return s.getAccessTokenForConfig(ctx, cfg, s.httpClientForConfig(cfg), force)
}

func (s *InvoiceService) getAccessTokenForConfig(ctx context.Context, cfg config.InvoiceIntegrationConfig, client *http.Client, force bool) (string, error) {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	configKey := invoiceTokenConfigKey(cfg)
	if s.tokenConfigKey != configKey {
		s.accessToken = ""
		s.tokenExpiry = time.Time{}
		s.tokenConfigKey = configKey
	}
	if !force && s.accessToken != "" && time.Now().Before(s.tokenExpiry) {
		return s.accessToken, nil
	}
	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"scope":         {invoiceScope},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, invoiceEndpoint(cfg, "/api/oauth/token"), strings.NewReader(form.Encode()))
	if err != nil {
		return "", fmt.Errorf("create invoice token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request invoice token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := readLimitedBody(resp.Body, invoiceJSONBodyLimit)
	if err != nil {
		return "", fmt.Errorf("read invoice token response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", decodeInvoiceErrorBody(resp.StatusCode, body)
	}
	var token invoiceTokenResponse
	if err := json.Unmarshal(body, &token); err != nil || token.AccessToken == "" || token.ExpiresIn <= 0 {
		return "", &invoiceUpstreamError{StatusCode: http.StatusBadGateway, Code: "OAUTH_INVALID_RESPONSE", Message: "invoice token response is invalid"}
	}
	refreshSkew := time.Duration(token.ExpiresIn/10) * time.Second
	if refreshSkew < 5*time.Second {
		refreshSkew = 5 * time.Second
	}
	if refreshSkew > 60*time.Second {
		refreshSkew = 60 * time.Second
	}
	s.accessToken = token.AccessToken
	s.tokenExpiry = time.Now().Add(time.Duration(token.ExpiresIn)*time.Second - refreshSkew)
	return s.accessToken, nil
}

func (s *InvoiceService) invalidateToken(token string) {
	s.tokenMu.Lock()
	defer s.tokenMu.Unlock()
	if s.accessToken == token {
		s.accessToken = ""
		s.tokenExpiry = time.Time{}
	}
}

func (s *InvoiceService) httpClientForConfig(cfg config.InvoiceIntegrationConfig) *http.Client {
	base := s.httpClient
	if base == nil {
		base = &http.Client{CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}}
	}
	client := *base
	client.Timeout = time.Duration(cfg.TimeoutSeconds) * time.Second
	if client.Timeout <= 0 {
		client.Timeout = 15 * time.Second
	}
	return &client
}

func invoiceEndpoint(cfg config.InvoiceIntegrationConfig, path string) string {
	return strings.TrimRight(cfg.BaseURL, "/") + path
}

func invoiceTokenConfigKey(cfg config.InvoiceIntegrationConfig) string {
	digest := sha256.Sum256([]byte(cfg.BaseURL + "\x00" + cfg.ClientID + "\x00" + cfg.ClientSecret))
	return fmt.Sprintf("%x", digest[:])
}

func decodeInvoiceEnvelope(resp *http.Response, out any) (*invoiceUpstreamError, error) {
	body, err := readLimitedBody(resp.Body, invoiceJSONBodyLimit)
	if err != nil {
		return nil, fmt.Errorf("read invoice response: %w", err)
	}
	var envelope invoiceEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		upstream := &invoiceUpstreamError{StatusCode: resp.StatusCode, Code: "INVOICE_INVALID_RESPONSE", Message: "invoice service returned invalid JSON"}
		return upstream, upstream
	}
	code := fmt.Sprint(envelope.Code)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || code != "0" {
		upstream := &invoiceUpstreamError{StatusCode: resp.StatusCode, Code: code, Message: envelope.Message, RequestID: envelope.RequestID}
		if upstream.Code == "<nil>" || upstream.Code == "" {
			upstream.Code = "INVOICE_INVALID_RESPONSE"
		}
		return upstream, upstream
	}
	if out != nil && len(envelope.Data) > 0 && string(envelope.Data) != "null" {
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			upstream := &invoiceUpstreamError{StatusCode: http.StatusBadGateway, Code: "INVOICE_INVALID_RESPONSE", Message: "invoice service response data is invalid", RequestID: envelope.RequestID}
			return upstream, upstream
		}
	}
	return nil, nil
}

func decodeInvoiceUpstreamError(resp *http.Response) error {
	body, err := readLimitedBody(resp.Body, invoiceJSONBodyLimit)
	if err != nil {
		return fmt.Errorf("read invoice error response: %w", err)
	}
	return decodeInvoiceErrorBody(resp.StatusCode, body)
}

func decodeInvoiceErrorBody(statusCode int, body []byte) error {
	var envelope invoiceEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return &invoiceUpstreamError{StatusCode: statusCode, Code: "INVOICE_UPSTREAM_ERROR", Message: "invoice service request failed"}
	}
	code := fmt.Sprint(envelope.Code)
	if code == "<nil>" || code == "" {
		code = "INVOICE_UPSTREAM_ERROR"
	}
	return &invoiceUpstreamError{StatusCode: statusCode, Code: code, Message: envelope.Message, RequestID: envelope.RequestID}
}

func isInvoiceAuthFailure(status int, upstream *invoiceUpstreamError) bool {
	if status == http.StatusUnauthorized {
		return true
	}
	if upstream == nil {
		return false
	}
	switch upstream.Code {
	case "AUTH_INVALID_TOKEN", "AUTH_INSUFFICIENT_SCOPE", "AUTH_FORBIDDEN":
		return true
	default:
		return false
	}
}

func invoicePublicError(err error) error {
	var upstream *invoiceUpstreamError
	if !errors.As(err, &upstream) {
		return infraerrors.ServiceUnavailable("INVOICE_SERVICE_UNAVAILABLE", "invoice service is temporarily unavailable").WithCause(err)
	}
	status := upstream.StatusCode
	switch {
	case upstream.Code == "IDENTITY_VERIFICATION_REQUIRED":
		status = http.StatusForbidden
	case strings.HasPrefix(upstream.Code, "OAUTH_") || strings.HasPrefix(upstream.Code, "AUTH_"):
		status = http.StatusServiceUnavailable
	case status == http.StatusTooManyRequests:
		status = http.StatusTooManyRequests
	case status >= 500 || status <= 0:
		status = http.StatusBadGateway
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		status = http.StatusServiceUnavailable
	case status < 400:
		status = http.StatusBadGateway
	}
	metadata := map[string]string{}
	if upstream.RequestID != "" {
		metadata["request_id"] = upstream.RequestID
	}
	return infraerrors.New(status, upstream.Code, "invoice service request failed").WithMetadata(metadata).WithCause(err)
}

func normalizeInvoiceOrderIDs(orderIDs []int64) ([]int64, error) {
	if len(orderIDs) == 0 {
		return nil, infraerrors.BadRequest("INVOICE_INVALID_ORDERS", "select at least one order")
	}
	seen := make(map[int64]struct{}, len(orderIDs))
	result := make([]int64, 0, len(orderIDs))
	for _, id := range orderIDs {
		if id <= 0 {
			return nil, infraerrors.BadRequest("INVOICE_INVALID_ORDERS", "order IDs must be positive")
		}
		if _, ok := seen[id]; ok {
			return nil, infraerrors.BadRequest("INVOICE_DUPLICATE_ORDER", "duplicate order selected")
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result, nil
}

func sameInvoiceOrderIDs(left, right []int64) bool {
	if len(left) != len(right) {
		return false
	}
	left = append([]int64(nil), left...)
	right = append([]int64(nil), right...)
	sort.Slice(left, func(i, j int) bool { return left[i] < left[j] })
	sort.Slice(right, func(i, j int) bool { return right[i] < right[j] })
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func normalizeInvoiceApplyRequest(input InvoiceApplyRequest) InvoiceApplyRequest {
	input.BuyerType = strings.ToLower(strings.TrimSpace(input.BuyerType))
	input.Title = strings.TrimSpace(input.Title)
	input.TaxpayerID = strings.TrimSpace(input.TaxpayerID)
	input.BuyerAddress = strings.TrimSpace(input.BuyerAddress)
	input.BuyerPhone = strings.TrimSpace(input.BuyerPhone)
	input.BuyerBank = strings.TrimSpace(input.BuyerBank)
	input.BuyerBankAccount = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(input.BuyerBankAccount))
	input.RecipientEmail = strings.TrimSpace(input.RecipientEmail)
	return input
}

func validateInvoiceApplyRequest(input InvoiceApplyRequest) error {
	if input.BuyerType != "individual" && input.BuyerType != "company" {
		return infraerrors.BadRequest("INVOICE_INVALID_FORM", "buyer type must be individual or company")
	}
	if input.Title == "" || len([]rune(input.Title)) > 255 {
		return infraerrors.BadRequest("INVOICE_INVALID_FORM", "invoice title is required and must not exceed 255 characters")
	}
	if input.TaxpayerID == "" || len(input.TaxpayerID) > 32 {
		return infraerrors.BadRequest("INVOICE_INVALID_FORM", "taxpayer ID is required and must not exceed 32 characters")
	}
	if len([]rune(input.BuyerAddress)) > 255 || len([]rune(input.BuyerBank)) > 255 {
		return infraerrors.BadRequest("INVOICE_INVALID_FORM", "invoice address or bank name is too long")
	}
	if len([]rune(input.BuyerPhone)) > 64 || len([]rune(input.RecipientEmail)) > 255 {
		return infraerrors.BadRequest("INVOICE_INVALID_FORM", "invoice phone or recipient email is too long")
	}
	if input.BuyerBankAccount != "" {
		if len(input.BuyerBankAccount) < 8 || len(input.BuyerBankAccount) > 32 || !allDigits(input.BuyerBankAccount) {
			return infraerrors.BadRequest("INVOICE_INVALID_FORM", "bank account must contain 8 to 32 digits")
		}
	}
	parsed, err := mail.ParseAddress(input.RecipientEmail)
	if err != nil || !strings.EqualFold(parsed.Address, input.RecipientEmail) {
		return infraerrors.BadRequest("INVOICE_INVALID_FORM", "recipient email is invalid")
	}
	return nil
}

func invoiceDraftResponse(draft *dbent.InvoiceApplication) *InvoiceDraftResponse {
	return &InvoiceDraftResponse{
		DraftID: draft.ID, OrderIDs: append([]int64(nil), draft.OrderIds...),
		NeedPayTax: draft.NeedPayTax, Validation: draft.ValidationSnapshot,
		TaxOrderNos: append([]string(nil), draft.TaxOrderNos...),
	}
}

func invoiceApplicationResponse(application *dbent.InvoiceApplication) *InvoiceApplicationResponse {
	validation := application.ValidationSnapshot
	return &InvoiceApplicationResponse{
		ID: application.ID, ExternalID: invoiceStringValue(application.ExternalID),
		OrderIDs: append([]int64(nil), application.OrderIds...), OrderNos: append([]string(nil), application.OrderNos...),
		NeedPayTax: application.NeedPayTax, TaxOrderNos: append([]string(nil), application.TaxOrderNos...),
		Status: application.Status, Title: invoiceStringValue(application.Title), RecipientEmail: invoiceStringValue(application.RecipientEmail),
		TotalAmount: application.TotalAmount, Currency: application.Currency, RequestID: invoiceStringValue(application.RequestID),
		TaxAmount: mapString(validation, "taxAmount"), TaxPaidAmount: mapString(validation, "taxPaidAmount"), TaxDueAmount: mapString(validation, "taxDueAmount"),
		ErrorCode: invoiceStringValue(application.ErrorCode), CreatedAt: application.CreatedAt, UpdatedAt: application.UpdatedAt,
	}
}

func invoiceApplicationValidation(application *InvoiceApplicationResponse) map[string]any {
	if application == nil {
		return nil
	}
	return map[string]any{
		"totalAmount":   application.TotalAmount,
		"currency":      application.Currency,
		"taxAmount":     application.TaxAmount,
		"taxPaidAmount": application.TaxPaidAmount,
		"taxDueAmount":  application.TaxDueAmount,
	}
}

func cloneInvoiceMap(values map[string]any) map[string]any {
	result := make(map[string]any, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}

func taxOrderBelongsToValidation(validation map[string]any, taxOrderNo string) bool {
	if taxOrderNo == "" {
		return false
	}
	if mapString(validation, "taxOrderNo") == taxOrderNo {
		return true
	}
	payments, ok := validation["taxPayments"].(map[string]any)
	if !ok {
		return false
	}
	for _, raw := range payments {
		paymentData, ok := raw.(map[string]any)
		if ok && mapString(paymentData, "taxOrderNo") == taxOrderNo {
			return true
		}
	}
	return false
}

func mapString(values map[string]any, key string) string {
	if values == nil {
		return ""
	}
	value, ok := values[key]
	if !ok || value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return fmt.Sprint(value)
}

func mapIdentifier(values map[string]any, key string) string {
	value := mapString(values, key)
	return strings.TrimSuffix(value, ".0")
}

func mapStringSlice(values map[string]any, key string) []string {
	raw, ok := values[key]
	if !ok || raw == nil {
		return nil
	}
	switch typed := raw.(type) {
	case []string:
		return append([]string(nil), typed...)
	case []any:
		result := make([]string, 0, len(typed))
		for _, value := range typed {
			text := strings.TrimSpace(fmt.Sprint(value))
			if text != "" {
				result = append(result, text)
			}
		}
		return result
	default:
		return nil
	}
}

func invoiceOrderSetKey(orderNos []string) string {
	if len(orderNos) == 0 {
		return ""
	}
	normalized := make([]string, 0, len(orderNos))
	for _, orderNo := range orderNos {
		orderNo = strings.TrimSpace(orderNo)
		if orderNo == "" {
			return ""
		}
		normalized = append(normalized, orderNo)
	}
	sort.Strings(normalized)
	return strings.Join(normalized, "\x00")
}

func mapBool(values map[string]any, key string) bool {
	value, ok := values[key]
	if !ok {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		parsed, _ := strconv.ParseBool(typed)
		return parsed
	default:
		return false
	}
}

func setNonEmpty(values map[string]any, key, value string) {
	if value != "" {
		values[key] = value
	}
}

func defaultString(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func invoiceStringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func nonEmptyStringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func appendUniqueString(values []string, value string) []string {
	result := append([]string(nil), values...)
	if !containsString(result, value) {
		result = append(result, value)
	}
	return result
}

func allDigits(value string) bool {
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func readLimitedBody(reader io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(reader, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("response body exceeds %d bytes", limit)
	}
	return body, nil
}

type limitedReadCloser struct {
	io.Reader
	io.Closer
}
