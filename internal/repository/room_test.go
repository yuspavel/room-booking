package repository

import (
	"context"
	errs "room-booking/internal/errors"
	"room-booking/internal/models"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUpdateRoom(t *testing.T) {
	t.Helper()
	ctx := context.Background()

	repo, err := newTestPgxRepository(t)
	require.NoError(t, err)
	require.NotNil(t, repo)

	tests := []struct {
		name        string
		room        models.Room
		setupDB     func(t *testing.T, repo *pgxRepository, r models.Room)
		actualDB    func(t *testing.T, repo *pgxRepository, r models.Room)
		newRoomName string
		wantErr     bool
		expectedErr error
	}{
		{
			name: "success update",
			room: models.Room{
				ID:        1,
				Name:      "VIP Room",
				Capacity:  10,
				HourPrice: 300,
				Currency:  models.KZT,
			},
			setupDB: func(t *testing.T, repo *pgxRepository, r models.Room) {
				_, err := repo.db.Exec(t.Context(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", r.Name, r.Capacity, r.HourPrice, r.Currency)
				require.NoError(t, err)
			},
			actualDB: func(t *testing.T, repo *pgxRepository, r models.Room) {
				query := "SELECT id,name,capacity,hour_price,currency FROM room WHERE id=$1"
				var actual models.Room

				err := repo.db.QueryRow(t.Context(), query, r.ID).Scan(&actual.ID, &actual.Name, &actual.Capacity, &actual.HourPrice, &actual.Currency)
				require.NoError(t, err)
				require.NotNil(t, actual)
				require.Equal(t, r.ID, actual.ID)
				require.Equal(t, r.Name, actual.Name)
				require.Equal(t, r.Capacity, actual.Capacity)
				require.Equal(t, r.HourPrice, actual.HourPrice)
				require.Equal(t, r.Currency, actual.Currency)
			},
			newRoomName: "Updated: Small meeting room",
		},
		{
			name: "room name too large",
			room: models.Room{
				ID:        1,
				Name:      "VIP Room",
				Capacity:  10,
				HourPrice: 300,
				Currency:  models.KZT,
			},
			setupDB: func(t *testing.T, repo *pgxRepository, r models.Room) {
				_, err := repo.db.Exec(t.Context(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", r.Name, r.Capacity, r.HourPrice, r.Currency)
				require.NoError(t, err)
			},
			newRoomName: "Updated: VIP room is for only directors usage for period from January 2027 to February 2027",
			wantErr:     true,
			expectedErr: errs.ErrInvalidRoomName,
		},
		{
			name: "room name not unique",
			room: models.Room{
				ID:        1,
				Name:      "VIP Room",
				Capacity:  10,
				HourPrice: 300,
				Currency:  models.KZT,
			},
			setupDB: func(t *testing.T, repo *pgxRepository, r models.Room) {
				_, err := repo.db.Exec(t.Context(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", r.Name, r.Capacity, r.HourPrice, r.Currency)
				require.NoError(t, err)
				_, err = repo.db.Exec(t.Context(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "Huddle room", r.Capacity, r.HourPrice, r.Currency)
				require.NoError(t, err)
			},
			wantErr:     true,
			newRoomName: "VIP Room",
			expectedErr: errs.ErrRoomAlreadyExist,
		},
		{
			name: "invalid currency",
			room: models.Room{
				ID:        1,
				Name:      "VIP Room",
				Capacity:  10,
				HourPrice: 300,
				Currency:  models.KZT,
			},
			setupDB: func(t *testing.T, repo *pgxRepository, r models.Room) {
				_, err := repo.db.Exec(t.Context(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", r.Name, r.Capacity, r.HourPrice, r.Currency)
				require.NoError(t, err)
			},
			wantErr:     true,
			expectedErr: errs.ErrCurrencyNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			truncate(ctx, repo)
			tc.setupDB(t, repo, tc.room)

			tc.room.Name = tc.newRoomName

			if tc.name == "room name not unique" {
				tc.room.ID = 2
			}
			if tc.name == "invalid currency" {
				tc.room.Currency = models.CAN
			}

			room, err := repo.UpdateRoom(ctx, tc.room)
			if !tc.wantErr {
				require.NoError(t, err)
				require.NotNil(t, repo)
				require.IsType(t, &models.Room{}, room)
				tc.actualDB(t, repo, tc.room)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, tc.expectedErr)
			require.Nil(t, room)

		})
	}

}
