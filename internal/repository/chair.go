package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type Chair struct {
	Id     int
	IsBusy bool
	UserId int
}

type ChairRepo struct {
	db *pgx.Conn
}

func NewChairRepo(db *pgx.Conn) *ChairRepo {
	return &ChairRepo{db: db}
}

var (
	ErrChairNotFound      = errors.New("chair not found")
	ErrChairAlreadyBooked = errors.New("chair already booked")
)

func (cr *ChairRepo) BookChair(ctx context.Context, id int, userId int) (Chair, error) {
	time.Sleep(1 * time.Second)
	var chair Chair
	err := cr.db.QueryRow(
		ctx,
		`UPDATE chairs SET is_busy = $1, user_id = $2 WHERE id = $3 AND is_busy IS NOT true RETURNING *`,
		true, userId, id).Scan(&chair.Id, &chair.IsBusy, &userId)
	if err == nil {
		return chair, err
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Chair{}, fmt.Errorf("update chair: %w", err)
	}

	var busy bool
	err = cr.db.QueryRow(ctx, `SELECT is_busy FROM chairs WHERE id =$1`, id).Scan(&busy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Chair{}, ErrChairNotFound
		}
		return Chair{}, fmt.Errorf("select chair: %w", err)
	}
	if busy {
		return Chair{}, ErrChairAlreadyBooked
	}
	return Chair{}, ErrChairAlreadyBooked
}

func (cr *ChairRepo) AllFreeChairs(ctx context.Context) ([]Chair, error) {
	chairs := make([]Chair, 0)
	rows, err := cr.db.Query(ctx,
		`SELECT id FROM chairs
		WHERE is_busy IS NOT TRUE
		`)

	defer rows.Close()

	for rows.Next() {
		var r Chair
		err := rows.Scan(&r.Id)
		if err != nil {
			return []Chair{}, err
		}
		chairs = append(chairs, r)
	}
	if err != nil {
		return []Chair{}, err
	}

	return chairs, nil
}
