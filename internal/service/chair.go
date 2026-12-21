package service

import (
	"context"

	"github.com/thekingofdata/internal/repository"
)

type ChairService struct {
	cr *repository.ChairRepo
}

func NewChairService(cr *repository.ChairRepo) *ChairService {
	return &ChairService{
		cr: cr,
	}
}

func (us *ChairService) CreateBook(ctx context.Context, id int, userId int) (repository.Chair, error) {
	chair, err := us.cr.BookChair(ctx, id, userId)
	return chair, err
}

func (us *ChairService) GetFreeChairs(ctx context.Context) ([]repository.Chair, error) {
	chairs, err := us.cr.AllFreeChairs(ctx)
	return chairs, err
}
