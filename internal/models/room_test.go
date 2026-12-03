package models

import (
	errs "room-booking/internal/errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestValidateRoomName(t *testing.T) {
	tests := []struct {
		name        string
		room_name   string
		expectedErr error
	}{
		{
			name:      "success name validation",
			room_name: "Big Boss's room",
		},
		{
			name:        "empty name validation",
			room_name:   "",
			expectedErr: errs.ErrInvalidRoomName,
		},
		{
			name:        "null name validation",
			room_name:   "null",
			expectedErr: errs.ErrInvalidRoomName,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			room := Room{Name: tc.room_name}
			err := room.validateRoomName()
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, errs.ErrInvalidRoomName)
			} else {
				require.Nil(t, err)
			}
		})
	}
}

func TestValidateCapacity(t *testing.T) {
	tests := []struct {
		name        string
		cap         int
		expectedErr error
	}{
		{
			name: "success room capacity validation",
			cap:  10,
		},
		{
			name:        "zero room capacity validation",
			cap:         0,
			expectedErr: errs.ErrInvalidRoomCapacity,
		},
		{
			name:        "negative room capacity validation",
			cap:         -1,
			expectedErr: errs.ErrInvalidRoomCapacity,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			room := Room{Capacity: tc.cap}
			err := room.validateCapacity()
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, errs.ErrInvalidRoomCapacity)
				require.LessOrEqual(t, tc.cap, 0)
			} else {
				require.Nil(t, err)
				require.Greater(t, tc.cap, 0)
			}
		})
	}

}

func TestValidatePrice(t *testing.T) {
	tests := []struct {
		name        string
		price       int64
		expectedErr error
	}{
		{
			name:  "success price validation",
			price: 100,
		},
		{
			name:        "zero price validation",
			price:       0,
			expectedErr: errs.ErrInvalidRoomPrice,
		},
		{
			name:        "negative price validation",
			price:       -100,
			expectedErr: errs.ErrInvalidRoomPrice,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			room := Room{HourPrice: tc.price}
			err := room.validatePrice()
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.expectedErr)
				require.LessOrEqual(t, tc.price, int64(0))
			} else {
				require.Nil(t, err)
				require.Greater(t, tc.price, int64(0))
			}
		})
	}
}
func TestValidateCurrency(t *testing.T) {

	tests := []struct {
		name     string
		currency Currency
		//room Room
		expectedErr error
	}{
		{
			name:     "success currency validation",
			currency: RUB,
		},
		{
			name:        "failure currency validation",
			currency:    CAN,
			expectedErr: errs.ErrCurrencyNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			room := Room{Currency: tc.currency}
			err := room.validateCurency()
			if tc.expectedErr != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.expectedErr)
			} else {
				require.Nil(t, err)
			}
		})
	}
}
