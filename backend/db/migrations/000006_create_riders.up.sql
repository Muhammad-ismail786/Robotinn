CREATE TABLE riders (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,

    vehicle_type VARCHAR(50),
    vehicle_number VARCHAR(50),

    status VARCHAR(30) NOT NULL DEFAULT 'offline',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_riders_user_id
ON riders(user_id);

CREATE INDEX idx_riders_status
ON riders(status);
