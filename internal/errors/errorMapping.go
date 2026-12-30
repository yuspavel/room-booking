package errs

import (
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	book_status_constraint   = "chk_booking_status"
	booking_title_length     = "chk_booking_title_length"
	user_fk_constraint       = "fk_booking_user"
	room_fk_constraint       = "fk_booking_room"
	room_name_unique         = "chk_room_name_unique"
	room_name_length         = "chk_room_name_length"
	room_currency_constraint = "chk_currency"
)

/*
Карта возможных ошибок Postgres в формате map[string]map[string]error, где ключ внешней карты это классификация кодов ошибок, значение - внутренняя карта
Ключ внутренней карты это CONSTRAINT конкретных полей таблиц в БД, значение это кастомная ошибка из пакета errs.
Карта пополняется по мере добавления новых CONSTRAINT в БД.
*/
var (
	ErrsMap = map[string]map[string]error{
		pgerrcode.CheckViolation: {
			book_status_constraint:   ErrInvalidStatusTransition,
			room_name_length:         ErrInvalidRoomName,
			booking_title_length:     ErrInvalidTitle,
			room_currency_constraint: ErrCurrencyNotAllowed,
		},
		pgerrcode.ForeignKeyViolation: {
			user_fk_constraint: ErrUserNotFound,
			room_fk_constraint: ErrRoomNotFound,
		},
		pgerrcode.UniqueViolation: {
			room_name_unique: ErrRoomAlreadyExist,
		},
	}
)

// Метод сверки ошибки полученной от метода работы с БД и сверки ее с картой ошибок
func CheckErr(err error, maps ...map[string]map[string]error) error {

	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return ErrInternalServerError
	}

	//fmt.Printf("\nCode=%s,\n Message=%s,\n Details=%s,\n Constraints=%s,\n Columns=%s\n", pgErr.Code, pgErr.Message, pgErr.Detail, pgErr.ConstraintName, pgErr.ColumnName)
	for _, m := range maps { //------Проход по списку (аргументу) переданных в метод карт

		map_int, ok := m[pgErr.Code] //-----Поиск подкарты с уникальным pgErr.Code...
		if !ok {
			continue
		}

		mappedErr, ok := map_int[pgErr.ConstraintName] //------...если найдена, то ищем в найденной подкарте значение с кодом pgErr.ConstraintName
		if ok {
			fmt.Println("*********RETURNING mappedErr**********", pgErr.ConstraintName)
			return mappedErr
		}
	}
	return ErrInternalServerError
}
