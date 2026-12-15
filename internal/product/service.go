package product

import (
	"context"
	"strings"
	"unicode/utf8"
)

type Repository interface {
	Create(ctx context.Context, p *Product) error

	// FindByID returns an error matching ErrNotFound
	// when the product does not exist.
	FindByID(ctx context.Context, id int64) (Product, error)

	// Update replaces editable fields of an existing product.
	// It returns an error matching ErrNotFound when absent.
	Update(ctx context.Context, id int64, input Input) error

	// Delete removes an existing product.
	// It returns an error matching ErrNotFound when absent.
	Delete(ctx context.Context, id int64) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func validateInput(input Input) error {
	if strings.TrimSpace(input.Name) == "" ||
		utf8.RuneCountInString(input.Name) > 128 ||
		input.Price < 0 ||
		input.Stock < 0 {
		return ErrInvalidInput
	}

	return nil
}

// Create creates a product or returns ErrInvalidInput
// when the input is invalid.
func (s *Service) Create(
	ctx context.Context,
	input Input,
) (Product, error) {
	if err := validateInput(input); err != nil {
		return Product{}, err
	}

	p := Product{
		Name:  input.Name,
		Price: input.Price,
		Stock: input.Stock,
	}

	if err := s.repo.Create(ctx, &p); err != nil {
		return Product{}, err
	}

	return p, nil
}

// Get returns the product or an error matching
// ErrInvalidInput or ErrNotFound.
func (s *Service) Get(
	ctx context.Context,
	id int64,
) (Product, error) {
	if id <= 0 {
		return Product{}, ErrInvalidInput
	}

	return s.repo.FindByID(ctx, id)
}

// Update replaces editable fields or returns an error
// matching ErrInvalidInput or ErrNotFound.
func (s *Service) Update(
	ctx context.Context,
	id int64,
	input Input,
) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	if err := validateInput(input); err != nil {
		return err
	}

	return s.repo.Update(ctx, id, input)
}

// Delete removes a product or returns an error
// matching ErrInvalidInput or ErrNotFound.
func (s *Service) Delete(
	ctx context.Context,
	id int64,
) error {
	if id <= 0 {
		return ErrInvalidInput
	}

	return s.repo.Delete(ctx, id)
}
