package model

type Chair struct {
	ID     int   `json:"id"`
	IsBusy bool  `json:"is_busy"`
	User   *User `json:"-"`
}
