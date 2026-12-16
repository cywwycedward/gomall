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

	// List returns a page and the total number of matching products.
	// An empty result is not an error.
	List(ctx context.Context, opts ListOptions) (ListResult, error)
}

func validateListOptions(opts ListOptions) error {
	if opts.Page < 1 || opts.Page > MaxPage {
		return ErrInvalidInput
	}

	if opts.PageSize < 1 || opts.PageSize > MaxPageSize {
		return ErrInvalidInput
	}

	if !utf8.ValidString(opts.Keyword) ||
		utf8.RuneCountInString(opts.Keyword) > 128 {
		return ErrInvalidInput
	}

	if opts.MinPrice != nil && *opts.MinPrice < 0 {
		return ErrInvalidInput
	}

	if opts.MaxPrice != nil && *opts.MaxPrice < 0 {
		return ErrInvalidInput
	}

	if opts.MinPrice != nil && opts.MaxPrice != nil &&
		*opts.MinPrice > *opts.MaxPrice {
		return ErrInvalidInput
	}

	switch opts.Sort {
	case SortIDDesc, SortPriceAsc, SortPriceDesc:
	default:
		return ErrInvalidInput
	}

	return nil
}

// List returns products matching the given options.
// Invalid options return an error matching ErrInvalidInput.
func (s *Service) List(
	ctx context.Context,
	opts ListOptions,
) (ListResult, error) {
	opts.Keyword = strings.TrimSpace(opts.Keyword)

	if err := validateListOptions(opts); err != nil {
		return ListResult{}, err
	}

	return s.repo.List(ctx, opts)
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
