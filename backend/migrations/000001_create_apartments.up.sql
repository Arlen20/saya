CREATE TABLE apartments (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    number     TEXT          NOT NULL UNIQUE,
    floor      INTEGER       NOT NULL CHECK (floor > 0),
    rooms      INTEGER       NOT NULL CHECK (rooms > 0),
    area       NUMERIC(6, 2) NOT NULL CHECK (area > 0),
    price      BIGINT        NOT NULL CHECK (price >= 0),
    status     TEXT          NOT NULL DEFAULT 'free'
                             CHECK (status IN ('free', 'booked', 'sold')),
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);
