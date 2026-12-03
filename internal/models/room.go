package models

import (
	errs "room-booking/internal/errors"
	"room-booking/internal/patch"
	"time"
)

type Room struct {
	ID        int       `db:"id"`
	Name      string    `db:"name"`
	Capacity  int       `db:"capacity"`
	HourPrice int64     `db:"hour_price"`
	Currency  Currency  `db:"currency"`
	CreatedAt time.Time `db:"created_at"`
}

type RoomUpdate struct {
	ID        int
	Name      patch.Field[string]
	Capacity  patch.Field[int]
	HourPrice patch.Field[float32]
	Currency  patch.Field[Currency]
}

type Currency string

const (
	RUB Currency = "RUB"
	KZT Currency = "KZT"
	USD Currency = "USD"
	EUR Currency = "EUR"
	CAN Currency = "CAN" //Только для тестирования валидации. Не входит в список разрешенных к оплате валют
)

func (r *Room) ApplyPatch(ru RoomUpdate) {
	if ru.Name.HasValue() {
		r.Name = *ru.Name.Val
	}
	if ru.Capacity.HasValue() {
		r.Capacity = *ru.Capacity.Val
	}
	if ru.HourPrice.HasValue() {
		r.Capacity = *ru.Capacity.Val
	}
	if ru.Currency.HasValue() {
		r.Currency = *ru.Currency.Val
	}
}

func (r *Room) ValidateRoom() error {
	var err error
	if err = r.validateRoomName(); err != nil {
		return err
	}
	if err = r.validateCapacity(); err != nil {
		return err
	}
	if err = r.validatePrice(); err != nil {
		return err
	}
	if err = r.validateCurency(); err != nil {
		return err
	}
	return nil
}
func (r *Room) validateRoomName() error {
	if r.Name == "" || r.Name == "null" {
		return errs.ErrInvalidRoomName
	}
	return nil
}

func (r *Room) validateCapacity() error {
	if r.Capacity <= 0 {
		return errs.ErrInvalidRoomCapacity
	}
	return nil
}

func (r *Room) validatePrice() error {
	if r.HourPrice <= 0 {
		return errs.ErrInvalidRoomPrice
	}
	return nil
}

func (r *Room) validateCurency() error {
	isCurrency := r.Currency == RUB || r.Currency == USD || r.Currency == KZT || r.Currency == EUR
	if !isCurrency {
		return errs.ErrCurrencyNotAllowed
	}
	return nil
}
