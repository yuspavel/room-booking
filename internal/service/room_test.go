package service

import (
	"context"
	"errors"
	errs "room-booking/internal/errors"
	"room-booking/internal/mocks"
	"room-booking/internal/models"
	"room-booking/internal/patch"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCreateRoom(t *testing.T) {
	t.Helper()
	baseRoom := models.Room{ID: 1, Name: "VIP Room", Capacity: 10, HourPrice: 300, Currency: models.KZT}

	tests := []struct {
		name          string
		room          models.Room
		expectedRoom  models.Room
		prepare       func(repo *mocks.MockRoomRepo, exp models.Room)
		wantError     bool
		expectedError error
	}{
		{
			name:         "success creation",
			room:         baseRoom,
			expectedRoom: models.Room{ID: 1, Name: "VIP Room", Capacity: 10, HourPrice: 300, Currency: models.KZT},
			prepare: func(repo *mocks.MockRoomRepo, exp models.Room) {
				result := exp
				repo.On("CreateRoom", mock.Anything, mock.MatchedBy(
					func(r models.Room) bool {
						return r.Name == exp.Name && r.Capacity == exp.Capacity && r.HourPrice == exp.HourPrice && r.Currency == exp.Currency
					})).Return(&result, nil).Once()
			},
		},
		{
			name:         "failure creation",
			room:         baseRoom,
			expectedRoom: models.Room{ID: 1, Name: "VIP Room", Capacity: 10, HourPrice: 300, Currency: models.KZT},
			prepare: func(repo *mocks.MockRoomRepo, exp models.Room) {
				//result := exp
				repo.On("CreateRoom", mock.Anything, mock.MatchedBy(
					func(r models.Room) bool {
						return r.Name == exp.Name && r.Capacity == exp.Capacity && r.HourPrice == exp.HourPrice && r.Currency == exp.Currency
					})).Return(nil, errs.ErrInternalServerError).Once()
			},
			wantError:     true,
			expectedError: errs.ErrInternalServerError,
		},
		{
			name:          "wrong room name",
			room:          models.Room{ID: 1, Name: "null", Capacity: 10, HourPrice: 300, Currency: models.KZT},
			wantError:     true,
			expectedError: errs.ErrInvalidRoomName,
		},
		{
			name:          "wrong room capacity",
			room:          models.Room{ID: 1, Name: "VIP Room", Capacity: -3, HourPrice: 300, Currency: models.KZT},
			wantError:     true,
			expectedError: errs.ErrInvalidRoomCapacity,
		},
		{
			name:          "validation room price",
			room:          models.Room{ID: 1, Name: "VIP Room", Capacity: 10, HourPrice: 0, Currency: models.KZT},
			wantError:     true,
			expectedError: errs.ErrInvalidRoomPrice,
		},
		{
			name:          "validation room currency",
			room:          models.Room{ID: 1, Name: "VIP Room", Capacity: 10, HourPrice: 300, Currency: models.CAN},
			wantError:     true,
			expectedError: errs.ErrCurrencyNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockRoomRepo(t)

			service := RoomService{
				roomRepo: repo,
			}

			if tc.prepare != nil {
				tc.prepare(repo, tc.expectedRoom)
			}
			room, err := service.CreateRoom(context.Background(), tc.room)
			if !tc.wantError {
				require.NoError(t, err)
				require.NotNil(t, room)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, tc.expectedError)
		})
	}
}

func TestUpdateRoom(t *testing.T) {
	t.Helper()
	baseRoom := models.Room{ID: 1, Name: "VIP Room", Capacity: 10, HourPrice: 300, Currency: models.KZT}

	tests := []struct {
		name               string
		room, expectedRoom models.Room
		input              models.RoomUpdate
		prepare            func(repo *mocks.MockRoomRepo, r, exp models.Room, in models.RoomUpdate)
		wantErr            bool
		expectedError      error
	}{
		{
			name:         "success update",
			room:         baseRoom,
			expectedRoom: models.Room{ID: 1, Name: "Standard Room", Capacity: 20, HourPrice: 400, Currency: models.USD},
			input:        models.RoomUpdate{ID: 1, Name: patch.Field[string]{Set: true, Val: ptr("Standard room")}, Capacity: patch.Field[int]{Set: true, Val: ptr(20)}, HourPrice: patch.Field[int64]{Set: true, Val: ptr(int64(400))}, Currency: patch.Field[models.Currency]{Set: true, Val: ptr(models.USD)}},
			prepare: func(repo *mocks.MockRoomRepo, r, exp models.Room, in models.RoomUpdate) {
				room := r
				result := exp
				repo.On("GetRoom", mock.Anything, in.ID).Return(room, nil).Once()
				//room.ApplyPatch(in)//Этот метод тут вызывать не надо. Он будет вызван при вызове сервиса
				repo.On("UpdateRoom", mock.Anything, mock.MatchedBy(func(rr models.Room) bool {
					return rr.ID == 1 && rr.Name == "Standard room"
				})).Return(&result, nil).Once()
			},
		},
		{
			name:  "update room DB error",
			room:  baseRoom,
			input: models.RoomUpdate{ID: 1},
			prepare: func(repo *mocks.MockRoomRepo, r, exp models.Room, in models.RoomUpdate) {
				room := r
				repo.On("GetRoom", mock.Anything, in.ID).Return(room, nil).Once()
				repo.On("UpdateRoom", mock.Anything, room).Return(nil, errors.New("DB connection error")).Once()
				//repo.AssertCalled(t, "UpdateRoom")
			},
			wantErr:       true,
			expectedError: errs.ErrInternalServerError,
		},
		{
			name:  "getRoom: room not found",
			input: models.RoomUpdate{ID: 99, Name: patch.Field[string]{Set: true, Val: ptr("Standard room")}, Capacity: patch.Field[int]{Set: true, Val: ptr(20)}, HourPrice: patch.Field[int64]{Set: true, Val: ptr(int64(400))}, Currency: patch.Field[models.Currency]{Set: true, Val: ptr(models.USD)}},
			prepare: func(repo *mocks.MockRoomRepo, r, exp models.Room, in models.RoomUpdate) {
				repo.On("GetRoom", mock.Anything, in.ID).Return(models.Room{}, errs.ErrRoomNotFound).Once()
				repo.AssertNotCalled(t, "UpdateRoom")
			},
			wantErr:       true,
			expectedError: errs.ErrRoomNotFound,
		},
		{
			name:  "getRoom: DB error",
			input: models.RoomUpdate{ID: 99, Name: patch.Field[string]{Set: true, Val: ptr("Standard room")}, Capacity: patch.Field[int]{Set: true, Val: ptr(20)}, HourPrice: patch.Field[int64]{Set: true, Val: ptr(int64(400))}, Currency: patch.Field[models.Currency]{Set: true, Val: ptr(models.USD)}},
			prepare: func(repo *mocks.MockRoomRepo, r, exp models.Room, in models.RoomUpdate) {
				repo.On("GetRoom", mock.Anything, in.ID).Return(models.Room{}, errors.New("DB connection error")).Once()
				repo.AssertNotCalled(t, "UpdateRoom")
			},
			wantErr:       true,
			expectedError: errs.ErrInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := mocks.NewMockRoomRepo(t)
			service := RoomService{repo}

			tc.prepare(repo, tc.room, tc.expectedRoom, tc.input)

			room, err := service.UpdateRoom(context.Background(), tc.input)
			if !tc.wantErr {
				require.NoError(t, err)
				require.NotNil(t, room)
				require.Equal(t, tc.expectedRoom, *room)
				repo.AssertExpectations(t)
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, tc.expectedError)
			require.Nil(t, room)
			repo.AssertExpectations(t)

		})
	}
}
