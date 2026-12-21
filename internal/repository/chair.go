package repository

import (
	"context"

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

func (cr *ChairRepo) BookChair(ctx context.Context, id int, userId int) (Chair, error) {
	var chair Chair
	err := cr.db.QueryRow(
		ctx,
		`UPDATE chairs SET is_busy = $1, user_id = $2 WHERE id = $3 AND is_busy IS NOT true RETURNING *`,
		true, userId, id).Scan(&chair.Id, &chair.IsBusy, &userId)
	if err != nil {
		return Chair{}, err
	}
	return chair, nil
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
