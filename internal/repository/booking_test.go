/*
Test InsertBooking: success insert, invalid status, NULL insert (commented), title too large, user not found (foreign key violation)
Test UpdateBooking: success update, booking ID not found, user not found, room not found, title too large
*/
package repository

import (
	"context"
	errs "room-booking/internal/errors"
	"room-booking/internal/models"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func truncate(ctx context.Context, repo *pgxRepository) error {
	sql := "TRUNCATE TABLE booking, users, room RESTART IDENTITY CASCADE;"

	_, err := repo.db.Exec(ctx, sql)
	if err != nil {
		return err
	}
	return nil
}

func TestInsertBooking(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	userID, _ := uuid.NewUUID()
	baseTime := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)

	repo, err := newTestPgxRepository(t) //----------Инициализируем репозиторий, на котором висят методы работы с БД
	require.NoError(t, err)
	require.NotNil(t, repo)

	tests := []struct {
		name          string
		booking       models.Booking
		wantErr       bool
		expectedTitle string
		setupDB       func(t *testing.T, repo *pgxRepository)                                       //Выполняет вставку в таблицы room и users перед вставкой в booking, т.к. у этих таблиц есть связи
		assertDB      func(t *testing.T, repo *pgxRepository, booking models.Booking, title string) //Метод сверки значений. Выполняется отдельный SQL-запрос, значения которого сверяются с результатом метода InsertBooking
		//expectedPGErrCode string
		expectedErr error
	}{
		{
			name: "success booking insert",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository) {
				_, err := repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)
				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
			},
			expectedTitle: "Weekly meeting",

			assertDB: func(t *testing.T, repo *pgxRepository, booking models.Booking, title string) {
				var actual models.Booking
				err := repo.db.QueryRow(context.Background(), "SELECT id,title FROM booking WHERE id=$1", booking.ID).Scan(&actual.ID, &actual.Title)
				require.NoError(t, err)
				require.Equal(t, title, actual.Title)
			},
		},
		{
			name: "invalid status",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusTest,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository) {
				_, err := repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)
				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
			},
			wantErr:     true,
			expectedErr: errs.ErrInvalidStatusTransition,
		},
		/*{ -----Этот кейс можно выполнить только если из запроса метода InsertBooking убрать поле bookingTitleColumnName для вставки и его значение. Т.к.
		---------даже если это поле в тесте закоментировать, будет вставлено значение типа по умолчанию из переменных в запросе. В данном случае Title string = ""
		---------Но при этом упадет первый тест кейс с успешной вставкой, т.к. он требует наличия в запросе поля Title и его значения
			name: "NULL insert",
			booking: models.Booking{ID: 1,
				RoomID: 1,
				UserID: userID,
				//Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository) {
				_, err := repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)
				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
			},
			wantErr: true,
			expectedPGErrCode: pgerrcode.NOTNotNullViolation
		},*/
		{
			name: "title too large",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "The Weekly meeting is intended to discuss operational duties of Horns and Hooves staff during New Year events",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            10,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository) {
				_, err := repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)
				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
			},
			wantErr:     true,
			expectedErr: errs.ErrInvalidTitle,
		},
		{
			name: "user not found",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "The Weekly meeting is intended to discuss",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            10,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository) {
				_, err := repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)
				//Комментируем вставку строки в таблицу users, чтобы спровоцировать ошибку FK constraint violation
				/*_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)*/
			},
			wantErr:     true,
			expectedErr: errs.ErrUserNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := truncate(ctx, repo)
			require.NoError(t, err)
			tc.setupDB(t, repo) //-----------------------Вставляем записи в таблицы-справочники room,users

			booking, err := repo.InsertBooking(ctx, tc.booking)
			if !tc.wantErr {
				require.NoError(t, err)
				require.NotNil(t, booking)
				require.IsType(t, &models.Booking{}, booking)    //----------Сравниваем тип данных полученного booking с иходным &models.Booking
				tc.assertDB(t, repo, *booking, tc.expectedTitle) //--------Ставниваем полученные значения booking (Title) с выбранными отдельно значениями из БД.
				return
			}
			require.Error(t, err)
			require.ErrorIs(t, err, tc.expectedErr)
		})
	}
}

func TestUpdateBooking(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	userID, _ := uuid.NewUUID()
	baseTime := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)

	repo, err := newTestPgxRepository(t) //----------Инициализируем репозиторий, на котором висят методы работы с БД
	require.NoError(t, err)
	require.NotNil(t, repo)

	tests := []struct {
		name     string
		booking  models.Booking
		setupDB  func(t *testing.T, repo *pgxRepository, b models.Booking)
		assertDB func(t *testing.T, repo *pgxRepository, b models.Booking)

		wantErr     bool
		expectedErr error

		id             int
		title          string
		status         models.BookingStatus
		requiredUserID bool
		requiredRoomID bool
	}{
		{
			name: "success update",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository, b models.Booking) {
				_, err = repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)

				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
				query := "INSERT INTO booking (room_id,user_id,title,description,participants_count,from_time,to_time,status,amount,paid) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)"
				_, err := repo.db.Exec(context.Background(), query, b.RoomID, userID, b.Title, b.Description, b.ParticipantsCount, b.FromTime, b.ToTime, b.Status, b.Amount, b.Paid)
				require.NoError(t, err)

				var booking models.Booking
				err = repo.db.QueryRow(ctx, "SELECT id,title,status FROM booking WHERE id=$1", b.ID).Scan(&booking.ID, &booking.Title, &booking.Status)
				require.NoError(t, err)
				require.Equal(t, "Weekly meeting", booking.Title)
				require.Equal(t, models.BookingStatusPending, b.Status)
			},
			//Подразумевается, что метод UpdateBooking будет выполнен между setupDB и assertDB
			assertDB: func(t *testing.T, repo *pgxRepository, b models.Booking) {
				query := "SELECT id,title,status FROM booking WHERE id=$1"
				var actual models.Booking
				err := repo.db.QueryRow(context.Background(), query, b.ID).Scan(&actual.ID, &actual.Title, &actual.Status)
				require.NoError(t, err)
				require.Equal(t, b.Title, actual.Title)
				require.Equal(t, b.Status, actual.Status)
			},
			title:  "Title changed to Anual meeting",
			status: models.BookingStatusConfirmed,
		},
		{
			name: "invalid booking ID",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository, b models.Booking) {
				_, err = repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)

				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
				query := "INSERT INTO booking (room_id,user_id,title,description,participants_count,from_time,to_time,status,amount,paid) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)"
				_, err := repo.db.Exec(context.Background(), query, b.RoomID, userID, b.Title, b.Description, b.ParticipantsCount, b.FromTime, b.ToTime, b.Status, b.Amount, b.Paid)
				require.NoError(t, err)
			},

			expectedErr: errs.ErrBookingNotFound,
			wantErr:     true,
			id:          10,
		}, {
			name: "user not found",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository, b models.Booking) {
				_, err = repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)

				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
				query := "INSERT INTO booking (room_id,user_id,title,description,participants_count,from_time,to_time,status,amount,paid) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)"
				_, err := repo.db.Exec(context.Background(), query, b.RoomID, userID, b.Title, b.Description, b.ParticipantsCount, b.FromTime, b.ToTime, b.Status, b.Amount, b.Paid)
				require.NoError(t, err)
			},

			wantErr:        true,
			expectedErr:    errs.ErrUserNotFound,
			requiredUserID: true,
		},
		{
			name: "room not found",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository, b models.Booking) {
				_, err = repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)

				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)
				query := "INSERT INTO booking (room_id,user_id,title,description,participants_count,from_time,to_time,status,amount,paid) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)"
				_, err := repo.db.Exec(context.Background(), query, b.RoomID, userID, b.Title, b.Description, b.ParticipantsCount, b.FromTime, b.ToTime, b.Status, b.Amount, b.Paid)
				require.NoError(t, err)
			},

			wantErr:        true,
			expectedErr:    errs.ErrRoomNotFound,
			requiredRoomID: true,
		},
		{
			name: "title too large",
			booking: models.Booking{ID: 1,
				RoomID:            1,
				UserID:            userID,
				Title:             "Weekly meeting",
				Description:       "Discussion weekly events and operations",
				ParticipantsCount: 10,
				FromTime:          baseTime.Add(10 * time.Hour),
				ToTime:            baseTime.Add(12 * time.Hour),
				Status:            models.BookingStatusPending,
				Amount:            100,
				Paid:              false},
			setupDB: func(t *testing.T, repo *pgxRepository, b models.Booking) {
				_, err = repo.db.Exec(context.Background(), "INSERT INTO room (name,capacity,hour_price,currency) VALUES ($1,$2,$3,$4)", "VIP room", 12, 300, models.RUB)
				require.NoError(t, err)

				_, err = repo.db.Exec(context.Background(), "INSERT INTO users (id,name,pass_hash,email,phone) VALUES($1,$2,$3,$4,$5)", userID, "Ivan", "*DIHsudy^&!mcdj", "ivan@mail.ru", "+78961234567")
				require.NoError(t, err)

				query := "INSERT INTO booking (room_id,user_id,title,description,participants_count,from_time,to_time,status,amount,paid) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)"
				_, err := repo.db.Exec(context.Background(), query, b.RoomID, userID, b.Title, b.Description, b.ParticipantsCount, b.FromTime, b.ToTime, b.Status, b.Amount, b.Paid)
				require.NoError(t, err)
			},

			wantErr:     true,
			expectedErr: errs.ErrInvalidTitle,
			title:       "Title of the room id longer than 50 symbols. This is require to check title constraint in Postgres database",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			truncate(ctx, repo)
			tc.setupDB(t, repo, tc.booking)

			tc.booking.Status = models.BookingStatusConfirmed

			if tc.id != 0 {
				tc.booking.ID = tc.id
			}

			if tc.requiredUserID {
				userID, err = uuid.NewUUID()
				require.NoError(t, err)
				tc.booking.UserID = userID
			}
			if tc.name == "title too large" {
				tc.booking.Title = tc.title
			}

			if tc.requiredRoomID {
				tc.booking.RoomID = 999
			}

			booking, err := repo.UpdateBooking(ctx, tc.booking)
			if !tc.wantErr {
				require.NoError(t, err)
				require.NotNil(t, booking)
				require.IsType(t, &models.Booking{}, booking)
				tc.assertDB(t, repo, *booking)
				return
			}
			require.Error(t, err)

			//var pgErr *pgconn.PgError
			//require.ErrorAs(t, err, &pgErr)
			//t.Logf("\nCode=%s,\n Message=%s,\n Details=%s,\n Constraints=%s,\n Columns=%s\n", pgErr.Code, pgErr.Message, pgErr.Detail, pgErr.ConstraintName, pgErr.ColumnName)
			require.ErrorIs(t, err, tc.expectedErr)
			require.Nil(t, booking)
		})
	}
}

func TestTruncate(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	repo, err := newTestPgxRepository(t)
	require.NoError(t, err)
	err = truncate(ctx, repo)
	require.NoError(t, err)
}
