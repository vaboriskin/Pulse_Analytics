CREATE TABLE events (
    id UUID PRIMARY KEY,
    event_name VARCHAR(100) NOT NULL,
    user_id VARCHAR(255),
    properties JSONB NOT NULL DEFAULT '{}',
    occurred_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_events_event_name
    ON events (event_name);

CREATE INDEX idx_events_occurred_at
    ON events (occurred_at);