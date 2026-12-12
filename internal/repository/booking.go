package repository

import (
	"context"
	"errors"
	"fmt"
	errs "room-booking/internal/errors"
	"room-booking/internal/models"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	book_constraint = "chk_booking_status"
	user_constraint = "fk_booking_user"
	room_constraint = "fk_booking_room"

	bookingTableName              = "booking"
	bookingIDColumnName           = "ID"
	bookingRoomIDColumnName       = "room_id"
	bookingUserIDColumnName       = "user_id"
	bookingTitleColumnName        = "title"
	bookingDescriptionColumnName  = "description"
	bookingParticipantsColumnName = "participants_count"
	bookingFromTimeColumnName     = "from_time"
	bookingToTimeColumnName       = "to_time"
	bookingStatusColumnName       = "status"
	bookingAmountTableColumn      = "amount"
	bookingPaidColumnName         = "paid"
	bookingCreatedAtColumnName    = "created_at"
	bookingUpdatedAtColumnName    = "updated_at"
)

func (p *pgxRepository) InsertBooking(ctx context.Context, b models.Booking) (*models.Booking, error) {
	query, args, err := psql.
		Insert(bookingTableName).
		Columns(bookingRoomIDColumnName, bookingUserIDColumnName, bookingTitleColumnName, bookingDescriptionColumnName, bookingParticipantsColumnName, bookingFromTimeColumnName, bookingToTimeColumnName, bookingStatusColumnName, bookingAmountTableColumn, bookingPaidColumnName).
		Values(b.RoomID, b.UserID, b.Title, b.Description, b.ParticipantsCount, b.FromTime, b.ToTime, b.Status, b.Amount, b.Paid).
		Suffix("RETURNING " + bookingIDColumnName + ", " + bookingTitleColumnName).
		ToSql()

	if err != nil {
		return nil, err
	}

	var booking models.Booking

	err = p.db.QueryRow(ctx, query, args...).Scan(&booking.ID, &booking.Title)
	if err != nil {
		var pgErr *pgconn.PgError
		if ok := errors.As(err, &pgErr); ok {
			return nil, checkPostgresErr(pgErr)
		}
		return nil, err
	}
	return &booking, nil
}

func (p *pgxRepository) GetBooking(ctx context.Context, id int) (*models.Booking, error) {
	query, args, err := psql.
		Select(bookingIDColumnName, bookingRoomIDColumnName, bookingUserIDColumnName, bookingTitleColumnName, bookingDescriptionColumnName, bookingParticipantsColumnName, bookingFromTimeColumnName, bookingToTimeColumnName, bookingStatusColumnName, bookingAmountTableColumn, bookingPaidColumnName, bookingCreatedAtColumnName, bookingUpdatedAtColumnName).
		From(bookingTableName).
		Where(sq.Eq{bookingIDColumnName: id}).
		ToSql()

	if err != nil {
		return nil, err
	}

	var bkg models.Booking
	err = p.db.QueryRow(ctx, query, args...).Scan(&bkg.ID, &bkg.RoomID, &bkg.UserID, &bkg.Title, &bkg.Description, &bkg.ParticipantsCount, &bkg.FromTime, &bkg.ToTime, &bkg.Status, &bkg.Amount, &bkg.Paid, &bkg.CreatedAt, &bkg.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrBookingNotFound
		}
		return nil, err
	}
	return &bkg, nil
}

func (p *pgxRepository) UpdateBooking(ctx context.Context, b models.Booking) (*models.Booking, error) {
	query, args, err := psql.Update(bookingTableName).
		Set(bookingRoomIDColumnName, b.RoomID).
		Set(bookingUserIDColumnName, b.UserID).
		Set(bookingTitleColumnName, b.Title).
		Set(bookingDescriptionColumnName, b.Description).
		Set(bookingFromTimeColumnName, b.FromTime).
		Set(bookingToTimeColumnName, b.ToTime).
		Set(bookingStatusColumnName, b.Status).
		Set(bookingAmountTableColumn, b.Amount).
		Set(bookingPaidColumnName, b.Paid).
		Set(bookingUpdatedAtColumnName, time.Now()).Where(sq.Eq{bookingIDColumnName: b.ID}).
		Suffix("RETURNING " + bookingIDColumnName + ", " + bookingTitleColumnName + ", " + bookingStatusColumnName).
		ToSql()

	if err != nil {
		return nil, err
	}

	var booking models.Booking
	err = p.db.QueryRow(ctx, query, args...).Scan(&booking.ID, &booking.Title, &booking.Status)
	if err != nil { //---------------------------проверяем на ошибки. Если err!=nil, то..
		var pgErr *pgconn.PgError
		ok := errors.As(err, &pgErr)
		if ok {
			return nil, checkPostgresErr(pgErr)
		}

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrBookingNotFound
		}
		return nil, err
	}
	return &booking, nil
}

func (p *pgxRepository) ListBookings(ctx context.Context) ([]models.Booking, error) {
	query, _, err := psql.
		Select(bookingIDColumnName, bookingRoomIDColumnName, bookingUserIDColumnName, bookingTitleColumnName, bookingDescriptionColumnName, bookingParticipantsColumnName, bookingFromTimeColumnName, bookingToTimeColumnName, bookingStatusColumnName, bookingAmountTableColumn, bookingPaidColumnName, bookingCreatedAtColumnName, bookingUpdatedAtColumnName).
		From(bookingTableName).
		ToSql()

	if err != nil {
		return nil, err
	}

	rows, err := p.db.Query(ctx, query)
	if err != nil {
		/*if errors.Is(err, pgx.ErrNoRows) { --------ВАЖНЫЙ МОМЕНТ: Тут отловить pgx.ErrNoRows невозможно, т.к. rows после выполнения будет содержать объект
			return nil, errs.ErrNoBookingsFound------pgx.Rows, даже если не будет ни одной записи в БД. Таким образом результат будет (pgx.Rows,nil).
		}--------------------------------------------Эту проверку перенес в самый конец метода*/
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking

	for rows.Next() {
		var bkg models.Booking
		rows.Scan(&bkg.ID, &bkg.RoomID, &bkg.UserID, &bkg.Title, &bkg.Description, &bkg.ParticipantsCount, &bkg.FromTime, &bkg.ToTime, &bkg.Status, &bkg.Amount, &bkg.Paid, &bkg.CreatedAt, &bkg.UpdatedAt)
		bookings = append(bookings, bkg)
	}
	defer rows.Close()

	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(bookings) == 0 {
		return nil, errs.ErrNoBookingsFound
	}
	return bookings, nil
}

func (p *pgxRepository) HasOverlaped(ctx context.Context, bookingID int, roomID int, FromTime, ToTime time.Time) (bool, error) {
	const query = "SELECT EXIST (SELECT 1 FROM booking WHERE room_id=$1 AND id <> $2 AND status in ('pending','confirmed') AND from_time < $4 AND to_time > $3);"

	var overlaped bool

	err := p.db.QueryRow(ctx, query, roomID, ToTime, FromTime).Scan(&overlaped)
	if err != nil {
		return false, err
	}
	return overlaped, nil
}

// Проверка ошибок Postgres, которые можно классифицировать
func checkPostgresErr(pgErr *pgconn.PgError) error {
	switch pgErr.Code {
	case pgerrcode.CheckViolation: //---------------Ошибочный статус
		return errs.ErrInvalidStatusTransition
	case pgerrcode.ForeignKeyViolation: //---------Нарушение связей между таблицами
		switch pgErr.ConstraintName {
		case user_constraint: //-------------------с таблицей Users
			return errs.ErrUserNotFound
		case room_constraint: //--------------------с таблицей Room
			return errs.ErrRoomNotFound
		default:
			return fmt.Errorf("Constraint=%s, Code=%s, Message=%s", pgErr.ConstraintName, pgErr.Code, pgErr.Message)
		}
	case pgerrcode.StringDataRightTruncationDataException: //------Превышение длинны какого-либо тектового поля
		return errs.ErrInvalidInput
	default:
		return fmt.Errorf("Constraint=%s, Code=%s, Message=%s", pgErr.ConstraintName, pgErr.Code, pgErr.Message)
	}
}
