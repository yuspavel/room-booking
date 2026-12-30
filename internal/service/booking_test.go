package service

import (
	"context"
	"errors"
	errs "room-booking/internal/errors"
	"room-booking/internal/mocks"
	"room-booking/internal/models"
	"room-booking/internal/patch"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBookingUpdate(t *testing.T) {
	t.Helper()
	userID, err := uuid.NewUUID()
	require.NoError(t, err)
	baseTime := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)

	baseBooking := models.Booking{
		ID: 1, RoomID: 2, UserID: userID,
		Title: "Director's weekly meeting", Description: "Discussion next year budget",
		ParticipantsCount: 10, FromTime: baseTime, ToTime: baseTime,
		Status: models.BookingStatusPending, Amount: 100, Paid: false,
	}

	baseRoom := models.Room{ID: 2, Name: "VIP Room", Capacity: 12, HourPrice: 300}

	tests := []struct {
		name            string
		input           models.BookingUpdate
		booking         models.Booking
		bookingStatus   models.BookingStatus
		expectedBooking models.Booking
		prepare         func(*mocks.MockBookingRepo, *mocks.MockRoomRepo, models.BookingUpdate, models.Booking, models.Booking)

		wantErr     bool
		expectedErr error
	}{
		{
			name: "successful update with status pending",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,
			expectedBooking: models.Booking{ID: 1, RoomID: 2, UserID: userID, Title: "Weekly meeting", Description: "Discussion budget", ParticipantsCount: 10,
				FromTime: baseTime.Add(4 * time.Hour), ToTime: baseTime.Add(6 * time.Hour), Status: models.BookingStatusPending, Amount: 500, Paid: true},
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b models.Booking, exp models.Booking) {
				result := b
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()

				result.ApplyPatch(bu)

				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, mock.Anything, mock.Anything).Return(false, nil).Once()
				room := baseRoom
				mrr.On("GetRoom", mock.Anything, result.RoomID).Return(room, nil).Once()
				mbr.On("UpdateBooking", mock.Anything, mock.MatchedBy(func(bb models.Booking) bool {
					//t.Logf("************ACTUAL %+v", bb)
					//t.Logf("************EXPECTED %+v", exp)
					return bb.Title == exp.Title && bb.Description == exp.Description && bb.UserID == exp.UserID && bb.ParticipantsCount == exp.ParticipantsCount &&
						bb.FromTime.Equal(exp.FromTime) && bb.ToTime.Equal(exp.ToTime) &&
						bb.Status == exp.Status && bb.Amount == exp.Amount && bb.Paid == exp.Paid
				})).Return(&models.Booking{ID: result.ID, Title: result.Title, Status: models.BookingStatusPending}, nil).Once()
			},
			bookingStatus: models.BookingStatusPending,
			wantErr:       false,
		},
		{
			name: "successful update with status confirmed",

			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(600))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},

			booking: models.Booking{
				ID: 1, RoomID: 2, UserID: userID,
				Title: "Director's weekly meeting", Description: "Discussion next year budget",
				ParticipantsCount: 10, FromTime: baseTime, ToTime: baseTime,
				Status: models.BookingStatusPending, Amount: 0, Paid: false,
			},

			expectedBooking: models.Booking{ID: 1, RoomID: 2, UserID: userID, Title: "Weekly meeting", Description: "Discussion budget", ParticipantsCount: 10,
				FromTime: baseTime.Add(4 * time.Hour), ToTime: baseTime.Add(6 * time.Hour), Status: models.BookingStatusConfirmed, Amount: 1200, Paid: true},

			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b models.Booking, exp models.Booking) {
				result := b
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()

				result.ApplyPatch(bu)

				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, mock.Anything, mock.Anything).Return(false, nil).Once()
				room := baseRoom
				mrr.On("GetRoom", mock.Anything, result.RoomID).Return(room, nil).Once()
				mbr.On("UpdateBooking", mock.Anything, mock.MatchedBy(func(bb models.Booking) bool {
					//t.Logf("************ACTUAL %+v", bb)
					//t.Logf("************EXPECTED %+v", exp)
					return bb.Title == exp.Title && bb.Description == exp.Description && bb.UserID == exp.UserID && bb.ParticipantsCount == exp.ParticipantsCount &&
						bb.FromTime.Equal(exp.FromTime) && bb.ToTime.Equal(exp.ToTime) &&
						bb.Status == exp.Status && bb.Amount == exp.Amount && bb.Paid == exp.Paid
				})).Return(&models.Booking{ID: result.ID, Title: result.Title, Status: models.BookingStatusConfirmed}, nil).Once()
			},
			bookingStatus: models.BookingStatusConfirmed,
			wantErr:       false,
		},
		{
			name: "update failure",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,
			expectedBooking: models.Booking{ID: 1, RoomID: 2, UserID: userID, Title: "Weekly meeting", Description: "Discussion budget", ParticipantsCount: 10,
				FromTime: baseTime.Add(4 * time.Hour), ToTime: baseTime.Add(6 * time.Hour), Status: models.BookingStatusPending, Amount: 500, Paid: true},
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b models.Booking, exp models.Booking) {
				result := b
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()

				result.ApplyPatch(bu)

				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, mock.Anything, mock.Anything).Return(false, nil).Once()
				room := baseRoom
				mrr.On("GetRoom", mock.Anything, result.RoomID).Return(room, nil).Once()
				mbr.On("UpdateBooking", mock.Anything, mock.MatchedBy(func(bb models.Booking) bool {
					//t.Logf("************ACTUAL %+v", bb)
					//t.Logf("************EXPECTED %+v", exp)
					return bb.Title == exp.Title && bb.Description == exp.Description && bb.UserID == exp.UserID && bb.ParticipantsCount == exp.ParticipantsCount &&
						bb.FromTime.Equal(exp.FromTime) && bb.ToTime.Equal(exp.ToTime) &&
						bb.Status == exp.Status && bb.Amount == exp.Amount && bb.Paid == exp.Paid
				})).Return(nil, assert.AnError).Once()
			},
			wantErr:     true,
			expectedErr: assert.AnError,
		},
		{
			name: "invalid capacity",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(15)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,
			wantErr: true,
			//expectedBooking: ----------expectedBooking не нужен в этом тест кейсе, т.к. тест не дойдет до UpdateBooking, результата не будет и сравнивать нечего
			expectedErr: errs.ErrInvalidParticipantsCount,
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				result := b1

				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()
				result.ApplyPatch(bu)

				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, mock.Anything, mock.Anything).Return(false, nil).Once()
				room := baseRoom

				mrr.On("GetRoom", mock.Anything, room.ID).Return(room, nil)
			},
		},
		{
			name: "check room: room not found",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,

			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				result := b1
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()
				result.ApplyPatch(bu)
				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, mock.Anything, mock.Anything).Return(false, nil).Once()
				mrr.On("GetRoom", mock.Anything, 2).Return(models.Room{}, errs.ErrRoomNotFound).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrRoomNotFound,
		},
		{
			name: "check room: other DB error",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,

			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				result := b1
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()
				result.ApplyPatch(bu)
				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, mock.Anything, mock.Anything).Return(false, nil).Once()
				mrr.On("GetRoom", mock.Anything, 2).Return(models.Room{}, errors.New("database connection failed")).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrInternalServerError,
		},
		{
			name: "check booking dates overlapped: overlapped",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				result := b1
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()

				result.ApplyPatch(bu)
				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, result.FromTime, result.ToTime).Return(true, nil)
			},
			wantErr:     true,
			expectedErr: errs.ErrBookingOverlap,
		},
		{
			name: "check booking dates overlapped: db error",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(10)},
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				result := b1
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()

				result.ApplyPatch(bu)
				mbr.On("HasOverlapped", mock.Anything, result.ID, result.RoomID, result.FromTime, result.ToTime).Return(false, errors.New("database connection failed")).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrInternalServerError,
		},
		{
			name: "validate booking error",
			input: models.BookingUpdate{ID: 1, RoomID: 2, Title: patch.Field[string]{Set: true, Val: ptr("Weekly meeting")},
				Description:       patch.Field[string]{Set: true, Val: ptr("Discussion budget")},
				ParticipantsCount: patch.Field[int]{Set: true, Val: ptr(0)}, //Устанавливаем кол-во участников встречи в 0. Этот параметр не пройдет валидацию.
				FromTime:          patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(4 * time.Hour))}, ToTime: patch.Field[time.Time]{Set: true, Val: ptr(baseTime.Add(6 * time.Hour))},
				Amount: patch.Field[int64]{Set: true, Val: ptr(int64(200))}, Paid: patch.Field[bool]{Set: true, Val: ptr(true)}},
			booking: baseBooking,
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				result := b1
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(&result, nil).Once()
				result.ApplyPatch(bu)
			},
			wantErr: true,
		},
		{
			name:  "get booking: booking not found",
			input: models.BookingUpdate{ID: 1},
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {

				mbr.On("GetBooking", mock.Anything, bu.ID).Return(nil, errs.ErrBookingNotFound).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrBookingNotFound,
		},
		{
			name:  "get booking: db error",
			input: models.BookingUpdate{ID: 1},
			prepare: func(mbr *mocks.MockBookingRepo, mrr *mocks.MockRoomRepo, bu models.BookingUpdate, b1, exp models.Booking) {
				mbr.On("GetBooking", mock.Anything, bu.ID).Return(nil, errors.New("database connection error")).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bookRepo := mocks.NewMockBookingRepo(t)
			roomRepo := mocks.NewMockRoomRepo(t)
			service := BookingService{
				bookingRepo: bookRepo,
				roomRepo:    roomRepo,
			}

			tc.prepare(bookRepo, roomRepo, tc.input, tc.booking, tc.expectedBooking)
			result, err := service.UpdateBooking(context.Background(), tc.input)

			if !tc.wantErr {
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.expectedBooking.ID, result.ID)
				require.Equal(t, tc.expectedBooking.Title, result.Title)
				require.Equal(t, tc.bookingStatus, result.Status)
				bookRepo.AssertExpectations(t)
				return
			}
			require.Error(t, err)
			if tc.expectedErr != nil {
				require.Equal(t, tc.expectedErr, err)
			}
			bookRepo.AssertNotCalled(t, "UpdateBooking")
			//bookRepo.AssertCalled(t, "UpdateBooking") ----------Проверка вызова завалит тест на всех тестах, кроме successful.. т.к. только у них вызывался UpdateBooking

		})
	}
}

func TestListBookings(t *testing.T) {
	tests := []struct {
		name             string
		prepare          func(*mocks.MockBookingRepo)
		wantErr          bool
		expectedErr      error
		expectedBookings []models.Booking
	}{
		{
			name: "sucessful bookings select",
			prepare: func(mbr *mocks.MockBookingRepo) {
				result := []models.Booking{{ID: 1}, {ID: 2}, {ID: 3}}
				mbr.On("ListBookings", mock.Anything).Return(result, nil).Once()
			},
			expectedBookings: []models.Booking{
				{ID: 1},
				{ID: 2},
				{ID: 3},
			},
		},
		{
			name: "no bookings found",
			prepare: func(mbr *mocks.MockBookingRepo) {
				mbr.On("ListBookings", mock.Anything).Return(nil, errs.ErrBookingNotFound).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrBookingNotFound,
		},
		{
			name: "list booking db error",
			prepare: func(mbr *mocks.MockBookingRepo) {
				mbr.On("ListBookings", mock.Anything).Return(nil, errors.New("database connection lost")).Once()
			},
			wantErr:     true,
			expectedErr: errs.ErrInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bookRepo := mocks.NewMockBookingRepo(t)
			service := BookingService{bookingRepo: bookRepo}

			tc.prepare(bookRepo)

			result, err := service.ListBookings(context.Background())
			if !tc.wantErr {
				require.NoError(t, err)
				require.NotNil(t, result)
				require.Equal(t, tc.expectedBookings, result)
			}
		})
	}
}

func ptr[T any](v T) *T { return &v }

func patchedTime(pt patch.Field[time.Time], current time.Time) time.Time {
	if pt.Set {
		return *pt.Val
	}
	return current
}
