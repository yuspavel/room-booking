package errs

import (
	"errors"
)

var (
	//common errors
	ErrInvalidInput        = errors.New("invalid input")
	ErrInternalServerError = errors.New("internal server error")

	//room errors
	ErrRoomNotFound        = errors.New("room not found")
	ErrInvalidRoomName     = errors.New("invalid room name")
	ErrInvalidRoomPrice    = errors.New("invalid room price")
	ErrCurrencyNotAllowed  = errors.New("invalid currency")
	ErrInvalidRoomCapacity = errors.New("invalid room capacity")
	ErrNoRoomsFound        = errors.New("no rooms found") //Для ListRoom метода
	ErrRoomAlreadyExist    = errors.New("room already exist")
	//user errors
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailAlreadyExist  = errors.New("email already exist")
	ErrUserNotFound       = errors.New("user not found")

	//booking errors
	ErrBookingNotFound          = errors.New("booking not found")
	ErrNoBookingsFound          = errors.New("no bookings found") // Для ListBooking метода
	ErrInvalidTimeRange         = errors.New("invalid bookig time range")
	ErrInvalidBookingTime       = errors.New("booking time lower than now")
	ErrBookingOverlap           = errors.New("booking overlap detected")
	ErrInvalidStatusTransition  = errors.New("invalid status")
	ErrMaxTimeExceed            = errors.New("maximum time exceeded")
	ErrMinTimeLack              = errors.New("minimum meeting time 30 min allowed")
	ErrInvalidParticipantsCount = errors.New("participants cannot be less or equal 0")
	ErrInvalidAmount            = errors.New("amount cannot be negative")
	ErrInvalidTitle             = errors.New("invalid booking title")
	ErrInvalidDescription       = errors.New("invalid booking description")
)
