-- +goose Up
ALTER TABLE booking ADD CONSTRAINT fk_booking_room FOREIGN KEY (room_id) REFERENCES room(id) ON DELETE CASCADE;

ALTER TABLE booking ADD CONSTRAINT fk_booking_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE booking ADD CONSTRAINT chk_booking_title_length CHECK (char_length(title) BETWEEN 3 AND 100);

ALTER TABLE room ADD CONSTRAINT chk_room_name_unique UNIQUE (name);

ALTER TABLE room ADD CONSTRAINT chk_room_name_length CHECK (char_length(name) BETWEEN 3 AND 50);

-- +goose Down
ALTER TABLE booking DROP CONSTRAINT fk_booking_user;

ALTER TABLE booking DROP CONSTRAINT fk_booking_room;

ALTER TABLE booking DROP CONSTRAINT chk_booking_title_length;

ALTER TABLE room DROP CONSTRAINT chk_room_name_unique;

ALTER TABLE room DROP CONSTRAINT chk_room_length;