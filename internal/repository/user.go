package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type User struct {
	Id       int
	Fullname string
}

type UserRepo struct {
	db *pgx.Conn
}

func NewUserRepo(db *pgx.Conn) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Save(ctx context.Context, u User) error {
	_, err := r.db.Exec(ctx, `INSERT INTO users (fullname) VALUES ($1)`, u.Fullname)

	return err
}

var ErrUserNotFound = errors.New("user not found")

func (r *UserRepo) GetByID(ctx context.Context, id int) (User, error) {
	var user User
	err := r.db.QueryRow(ctx, `SELECT * FROM users WHERE id = $1`, id).Scan(&user.Id, &user.Fullname)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}

	if err != nil {
		return User{}, fmt.Errorf("get user by id %d: %w", id, err)
	}

	return user, err
}

func (r *UserRepo) UpdateUser(ctx context.Context, id int, newUser User) (User, error) {
	var user User
	err := r.db.QueryRow(ctx, `UPDATE users SET fullname = $2 WHERE id = $1 RETURNING id, fullname`, id, newUser.Fullname).Scan(&user.Id, &user.Fullname)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}

	if err != nil {
		return User{}, fmt.Errorf("get user by id %d: %w", id, err)
	}

	return user, err
}

func (r *UserRepo) DeleteUser(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx, "DELETE FROM users WHERE id = $1", id)
	return err
}
