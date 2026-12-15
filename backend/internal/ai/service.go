package ai

import (
	"context"
	"errors"
	"fmt"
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

func (s *Service) Complete(ctx context.Context, userID, productID, prompt string) (Completion, error) {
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

	output, tokens, err := s.upstream.Complete(ctx, product.Provider, prompt, 1024)
	if err != nil {
		return Completion{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if tokens <= 0 {
		tokens = int64(math.Ceil(float64(utf8.RuneCountInString(prompt)) / 4))
		if tokens < 1 {
			tokens = 1
		}
	}
	cost := costFor(product, tokens)
	requestID := uuid.NewString()

	if _, err := s.wallet.Debit(ctx, userID, cost, "ai_usage", requestID); err != nil {
		if errors.Is(err, wallet.ErrInsufficientFunds) {
			return Completion{}, wallet.ErrInsufficientFunds
		}
		return Completion{}, err
	}
	usage := Usage{
		ID:          uuid.NewString(),
		UserID:      userID,
		AiProductID: product.ID,
		UnitsUsed:   tokens,
		Cost:        cost,
		RequestID:   requestID,
	}
	if err := s.store.InsertUsage(ctx, usage); err != nil {
		// Do not keep money for a request that was not recorded.
		_, _ = s.wallet.Credit(ctx, userID, cost, "refund", "refund:"+requestID)
		return Completion{}, err
	}
	return Completion{RequestID: requestID, Output: output, UnitsUsed: tokens, Cost: cost}, nil
}

func costFor(p Product, units int64) int64 {
	cost := int64(math.Ceil(float64(units) * float64(p.PricePerUnit) / 1000))
	if cost < 1 {
		cost = 1
	}
	return cost
}
