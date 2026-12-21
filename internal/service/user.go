package service

import (
	"context"
	"fmt"
	"log"

	"github.com/thekingofdata/internal/mapper"
	"github.com/thekingofdata/internal/model"
	"github.com/thekingofdata/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	ur *repository.UserRepo
}

func NewUserService(ur *repository.UserRepo) *UserService {
	return &UserService{
		ur: ur,
	}
}

func (us *UserService) Authenticate(ctx context.Context, username, password string) (model.User, error) {
	user, err := us.ur.GetByUsername(ctx, username)
	log.Println(password, user.Password)
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return model.User{}, fmt.Errorf("Invalid password or login: %v")
	}
	if err != nil {
		return model.User{}, err
	}
	resUser := mapper.ToUserDto(user)
	return resUser, nil
}

func (us *UserService) CreateUser(ctx context.Context, user model.User) (int, error) {
	log.Println(user.Password)
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), 12)
	if err != nil {
		return -1, err
	}
	user.Password = string(hashPassword)
	id, err := us.ur.Save(ctx, mapper.ToUser(user))
	return id, err
}

func (us *UserService) GetUserByID(ctx context.Context, id int) (model.User, error) {
	user, err := us.ur.GetByID(ctx, id)
	if err != nil {
		return model.User{}, err
	}
	dto := mapper.ToUserDto(user)
	return dto, nil
}

func (us *UserService) UpdateUser(ctx context.Context, id int, user model.User) (model.User, error) {
	userRep := mapper.ToUser(user)
	userRep, err := us.ur.UpdateUser(ctx, id, userRep)
	if err != nil {
		return model.User{}, err
	}

	user = mapper.ToUserDto(userRep)
	return user, nil
}

func (us *UserService) DeleteUser(ctx context.Context, id int) error {
	err := us.ur.DeleteUser(ctx, id)
	return err
}
