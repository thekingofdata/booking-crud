package service

import (
	"context"

	"github.com/thekingofdata/internal/mapper"
	"github.com/thekingofdata/internal/model"
	"github.com/thekingofdata/internal/repository"
)

type UserService struct {
	ur *repository.UserRepo
}

func NewUserService(ur *repository.UserRepo) *UserService {
	return &UserService{
		ur: ur,
	}
}

func (us *UserService) CreateUser(ctx context.Context, user model.User) error {
	err := us.ur.Save(ctx, mapper.ToUser(user))
	return err
}

func (us *UserService) GetUserByID(ctx context.Context, id int) (model.User, error) {
	user, err := us.ur.GetByID(ctx, id)
	if err != nil {
		return model.User{}, err
	}
	dto := mapper.ToDto(user)
	return dto, nil
}

func (us *UserService) UpdateUser(ctx context.Context, id int, user model.User) (model.User, error) {
	userRep := mapper.ToUser(user)
	userRep, err := us.ur.UpdateUser(ctx, id, userRep)
	if err != nil {
		return model.User{}, err
	}

	user = mapper.ToDto(userRep)
	return user, nil
}

func (us *UserService) DeleteUser(ctx context.Context, id int) error {
	err := us.ur.DeleteUser(ctx, id)
	return err
}
