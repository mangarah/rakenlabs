package ai

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/rakenlabs/backend/internal/wallet"
)

const maxPromptRunes = 4000

type Service struct {
	store    Store
	wallet   Wallet
	upstream Upstream
}

func NewService(store Store, walletClient Wallet, upstream Upstream) *Service {
	return &Service{store: store, wallet: walletClient, upstream: upstream}
}

func (s *Service) Products(ctx context.Context) ([]Product, error) {
	return s.store.ListProducts(ctx)
}

func (s *Service) ProductByProvider(ctx context.Context, provider string) (Product, error) {
	return s.store.ProductByProvider(ctx, provider)
}

func (s *Service) Usage(ctx context.Context, userID string) ([]Usage, error) {
	return s.store.ListUsage(ctx, userID)
}

func (s *Service) Summary(ctx context.Context, userID, groupBy, from, to string) ([]UsageBucket, error) {
	return s.store.Summary(ctx, userID, groupBy, from, to)
}

func (s *Service) KeySpent(ctx context.Context, keyID string) (int64, error) {
	return s.store.KeySpent(ctx, keyID)
}

func (s *Service) Balance(ctx context.Context, userID string) (int64, error) {
	return s.wallet.Balance(ctx, userID)
}

func (s *Service) Complete(ctx context.Context, userID, productID, prompt string) (Completion, error) {
	return s.complete(ctx, userID, productID, prompt, "")
}

// CompleteWithKey is the gateway path: usage is attributed to the API key so
// per-key budgets can be enforced.
func (s *Service) CompleteWithKey(ctx context.Context, userID, productID, prompt, apiKeyID string) (Completion, error) {
	return s.complete(ctx, userID, productID, prompt, apiKeyID)
}

func (s *Service) complete(ctx context.Context, userID, productID, prompt, apiKeyID string) (Completion, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || utf8.RuneCountInString(prompt) > maxPromptRunes {
		return Completion{}, fmt.Errorf("%w: prompt wajib diisi (maks %d karakter)", ErrValidation, maxPromptRunes)
	}
	product, err := s.store.ProductByID(ctx, productID)
	if err != nil {
		return Completion{}, ErrProductNotFound
	}
	if !product.IsActive {
		return Completion{}, ErrProductNotFound
	}
	if product.Unit != "per_1k_token" {
		return Completion{}, fmt.Errorf("%w: unit %s belum tersedia", ErrUnsupportedUnit, product.Unit)
	}
	if s.upstream == nil {
		return Completion{}, ErrUpstreamNotReady
	}

	balance, err := s.wallet.Balance(ctx, userID)
	if err != nil {
		return Completion{}, err
	}
	if balance < 1 {
		return Completion{}, wallet.ErrInsufficientFunds
	}

	output, inputTokens, outputTokens, err := s.upstream.Complete(ctx, product.Provider, prompt, 1024)
	if err != nil {
		return Completion{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if inputTokens <= 0 && outputTokens <= 0 {
		inputTokens = estimateTokens(prompt)
		outputTokens = estimateTokens(output)
	} else if inputTokens <= 0 {
		inputTokens = estimateTokens(prompt)
	}
	requestID, cost, err := s.record(ctx, userID, product, apiKeyID, inputTokens, outputTokens, costFor(product, inputTokens, outputTokens))
	if err != nil {
		return Completion{}, err
	}
	return Completion{
		RequestID:    requestID,
		Output:       output,
		UnitsUsed:    inputTokens + outputTokens,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		Cost:         cost,
	}, nil
}

// Precheck rejects requests before calling a paid upstream when the wallet is
// empty.
func (s *Service) Precheck(ctx context.Context, userID string) error {
	balance, err := s.wallet.Balance(ctx, userID)
	if err != nil {
		return err
	}
	if balance < 1 {
		return wallet.ErrInsufficientFunds
	}
	return nil
}

// OpenStream validates the product/prompt and returns the upstream SSE stream.
func (s *Service) OpenStream(ctx context.Context, productID, prompt string) (io.ReadCloser, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" || utf8.RuneCountInString(prompt) > maxPromptRunes {
		return nil, fmt.Errorf("%w: prompt wajib diisi (maks %d karakter)", ErrValidation, maxPromptRunes)
	}
	product, err := s.store.ProductByID(ctx, productID)
	if err != nil || !product.IsActive {
		return nil, ErrProductNotFound
	}
	if product.Unit != "per_1k_token" {
		return nil, fmt.Errorf("%w: unit %s belum tersedia", ErrUnsupportedUnit, product.Unit)
	}
	if s.upstream == nil {
		return nil, ErrUpstreamNotReady
	}
	stream, err := s.upstream.Stream(ctx, product.Provider, prompt, 1024)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	return stream, nil
}

// RecordUsage debits the wallet and stores a usage row for a completed
// (including streamed) request.
func (s *Service) RecordUsage(ctx context.Context, userID, productID, apiKeyID string, inputTokens, outputTokens int64) (int64, error) {
	product, err := s.store.ProductByID(ctx, productID)
	if err != nil {
		return 0, ErrProductNotFound
	}
	if inputTokens <= 0 && outputTokens <= 0 {
		inputTokens, outputTokens = 1, 0
	}
	cost := costFor(product, inputTokens, outputTokens)
	_, cost, err = s.record(ctx, userID, product, apiKeyID, inputTokens, outputTokens, cost)
	return cost, err
}

func (s *Service) record(ctx context.Context, userID string, product Product, apiKeyID string, inputTokens, outputTokens, cost int64) (string, int64, error) {
	requestID := uuid.NewString()
	if _, err := s.wallet.Debit(ctx, userID, cost, "ai_usage", requestID); err != nil {
		if errors.Is(err, wallet.ErrInsufficientFunds) {
			return "", 0, wallet.ErrInsufficientFunds
		}
		return "", 0, err
	}
	usage := Usage{
		ID:           uuid.NewString(),
		UserID:       userID,
		AiProductID:  product.ID,
		UnitsUsed:    inputTokens + outputTokens,
		InputTokens:  inputTokens,
		OutputTokens: outputTokens,
		Cost:         cost,
		RequestID:    requestID,
	}
	if apiKeyID != "" {
		usage.ApiKeyID = &apiKeyID
	}
	if err := s.store.InsertUsage(ctx, usage); err != nil {
		// Do not keep money for a request that was not recorded.
		_, _ = s.wallet.Credit(ctx, userID, cost, "refund", "refund:"+requestID)
		return "", 0, err
	}
	return requestID, cost, nil
}

// costFor uses per-million input/output prices when configured, otherwise the
// legacy per-1k unit price.
func costFor(p Product, inputTokens, outputTokens int64) int64 {
	var cost int64
	if p.InputPricePerMillion > 0 || p.OutputPricePerMillion > 0 {
		cost = int64(math.Ceil(
			float64(inputTokens)*float64(p.InputPricePerMillion)/1_000_000 +
				float64(outputTokens)*float64(p.OutputPricePerMillion)/1_000_000))
	} else {
		cost = int64(math.Ceil(float64(inputTokens+outputTokens) * float64(p.PricePerUnit) / 1000))
	}
	if cost < 1 {
		cost = 1
	}
	return cost
}

func estimateTokens(text string) int64 {
	n := int64(math.Ceil(float64(utf8.RuneCountInString(text)) / 4))
	if n < 1 {
		n = 1
	}
	return n
}
