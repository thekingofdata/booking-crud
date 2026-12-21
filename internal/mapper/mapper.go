package mapper

import (
	"github.com/thekingofdata/internal/model"
	"github.com/thekingofdata/internal/repository"
)

func ToUser(user model.User) repository.User {
	return repository.User{
		Id:       user.ID,
		Fullname: user.Fullname,
		Username: user.Username,
		Password: user.Password,
		Role:     user.Role,
	}
}

func ToUserDto(user repository.User) model.User {
	return model.User{
		ID:       user.Id,
		Fullname: user.Fullname,
		Username: user.Username,
		Password: user.Password,
		Role:     user.Role,
	}
}
