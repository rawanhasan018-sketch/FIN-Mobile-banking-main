package models

import "time"

type User struct {
	ID           int64
	Name         string
	Phone        string
	Email        string
	PasswordHash string
	PinHash      string
	Balance      float64
	IsAgent      bool
	CreatedAt    time.Time
}

type Transaction struct {
	ID         int64
	Reference  string
	FromUserID *int64
	ToUserID   *int64
	FromName   string
	ToName     string
	Type       string // send_money, add_money, cash_out, recharge, fee
	Amount     float64
	Fee        float64
	Status     string
	Note       string
	CreatedAt  time.Time
}
