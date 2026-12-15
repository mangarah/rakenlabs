-- Waitlist / interest form for menus that are still "coming soon" (phase 3).

CREATE TABLE interest_requests (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    menu       TEXT NOT NULL,
    email      TEXT NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    user_id    UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX interest_menu_created_idx ON interest_requests (menu, created_at DESC);
