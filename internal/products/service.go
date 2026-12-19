package products

import (
	"context"
	"errors"
)

type Service struct {
	repo IProductRepo
}

type IProductRepo interface {
	GetProductById(ctx context.Context, id string) (*Product, error)
}

func NewService(r IProductRepo) *Service {
	return &Service{repo: r}
}

//* itu pointerke memory
func (s *Service) GetProductById(ctx context.Context, Id string) (*Product, error) {
	if Id == "" {
		return nil, errors.New("id is empty")
	}

	return s.repo.GetProductById(ctx, Id)
}
