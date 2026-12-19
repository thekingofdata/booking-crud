package mapper

import (
	"github.com/thekingofdata/internal/model"
	"github.com/thekingofdata/internal/repository"
)

func ToUser(user model.User) repository.User {
	return repository.User{
		Id:       user.ID,
		Fullname: user.Fullname,
	}
}

func ToDto(user repository.User) model.User {
	return model.User{
		ID:       user.Id,
		Fullname: user.Fullname,
	}
}
