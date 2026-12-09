package usecase

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"ravsanalbertovic-sketch/cache-practice/practice-1/internal/entity"
)

type Repo interface {
	Save(ctx context.Context, product entity.Product) error
	Get(ctx context.Context, id string) (entity.Product, error)
	GetAll(ctx context.Context) ([]entity.Product, error)
	Update(ctx context.Context, product entity.Product) error
	Delete(ctx context.Context, id string) error
}

type Usecase struct {
	repo Repo
}

func NewUsecase(repo Repo) *Usecase {
	return &Usecase{repo: repo}
}

func (u *Usecase) Create(ctx context.Context, title string) error {
	if title == "" {
		return errors.New("product title cannot be empty")
	}
	product := entity.NewProduct(uuid.New().String(), title)
	if err := u.repo.Save(ctx, *product); err != nil {
		return fmt.Errorf("usecase create product: %w", err)
	}
	return nil
}

func (u *Usecase) GetByID(ctx context.Context, id string) (entity.Product, error) {
	if id == "" {
		return entity.Product{}, errors.New("product id cannot be empty")
	}

	product, err := u.repo.Get(ctx, id)
	if err != nil {
		return entity.Product{}, fmt.Errorf("usecase get product: %w", err)
	}
	return product, nil
}

func (u *Usecase) GetAll(ctx context.Context) ([]entity.Product, error) {
	products, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase get all products: %w", err)
	}
	return products, nil
}

func (u *Usecase) Update(ctx context.Context, product entity.Product) error {
	if product.ID() == "" || product.Title() == "" {
		return errors.New("product id and title cannot be empty")
	}

	if err := u.repo.Update(ctx, product); err != nil {
		return fmt.Errorf("usecase update product: %w", err)
	}
	return nil
}

func (u *Usecase) Delete(ctx context.Context, id string) error {
	if id == "" {
		return errors.New("product id cannot be empty")
	}

	if err := u.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("usecase delete product: %w", err)
	}
	return nil
}
