package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type User struct {
	Id       int
	Username string
	Fullname string
	Password string
	Role     string
}

type UserRepo struct {
	db *pgx.Conn
}

func NewUserRepo(db *pgx.Conn) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Save(ctx context.Context, u User) (int, error) {
	var id int
	err := r.db.QueryRow(ctx, `INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id`, u.Username, u.Password).Scan(&id)

	return id, err
}

var ErrUserNotFound = errors.New("user not found")

func (r *UserRepo) GetByID(ctx context.Context, id int) (User, error) {
	var user User
	err := r.db.QueryRow(ctx, `SELECT id, fullname FROM users WHERE id = $1`, id).Scan(&user.Id, &user.Fullname)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}

	if err != nil {
		return User{}, fmt.Errorf("get user by id %d: %w", id, err)
	}

	return user, err
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (User, error) {
	var user User
	err := r.db.QueryRow(ctx, `SELECT id, username, password FROM users WHERE username = $1`, username).Scan(&user.Id, &user.Username, &user.Password)

	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}

	if err != nil {
		return User{}, fmt.Errorf("get user by username %d: %w", username, err)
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
