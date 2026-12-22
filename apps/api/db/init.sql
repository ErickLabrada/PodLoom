-- Users, roles, projects, cards and what belongs to them are soft deleted: the row stays with
-- deleted_at set, and every query skips it.

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL,
    email TEXT NOT NULL,
    password TEXT NOT NULL,
    names TEXT NOT NULL,
    last_names TEXT NOT NULL,
    -- Storage key of the avatar (the storage adapter builds its URL).
    profile_picture_key TEXT,
    must_change_password BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

-- A deleted user's username and email can be used again.
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key ON users (username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (lower(email)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    deleted_at TIMESTAMPTZ
);

-- Role names are unique ignoring case ("Dev" and "dev" are the same role).
CREATE UNIQUE INDEX IF NOT EXISTS roles_name_key ON roles (lower(name)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS role_permissions (
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE IF NOT EXISTS user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

-- Permissions granted to a user directly, bypassing roles. Always temporary.
CREATE TABLE IF NOT EXISTS user_permissions (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    granted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (user_id, permission_id)
);

CREATE INDEX IF NOT EXISTS user_permissions_user_id_expires_at_idx
    ON user_permissions (user_id, expires_at);

-- Only the SHA-256 of a key is stored. A new key deactivates the previous
-- one, which stays here as history.
CREATE TABLE IF NOT EXISTS api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    hashed_key TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    last_used_at TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS api_keys_hashed_key_key ON api_keys (hashed_key);

-- At most one active key per user.
CREATE UNIQUE INDEX IF NOT EXISTS api_keys_active_user_id_key ON api_keys (user_id) WHERE active;

CREATE TABLE IF NOT EXISTS projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    manager_id UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS projects_manager_id_idx ON projects (manager_id) WHERE deleted_at IS NULL;

-- The manager is not listed here. Removed members keep their row.
CREATE TABLE IF NOT EXISTS project_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS project_members_active_key ON project_members (project_id, user_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS project_members_user_id_idx ON project_members (user_id) WHERE deleted_at IS NULL;

-- Architecture documents: either a link (url) or a stored file (storage_key).
CREATE TABLE IF NOT EXISTS project_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    url TEXT,
    storage_key TEXT,
    file_name TEXT,
    content_type TEXT,
    size BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CHECK ((url IS NULL) <> (storage_key IS NULL))
);

CREATE INDEX IF NOT EXISTS project_documents_project_id_idx ON project_documents (project_id) WHERE deleted_at IS NULL;


-- One table for every board: column_name says where the card is, position
-- orders it there. public_id is the start of the category at creation plus a
-- number that is never reused in the project, not even after a delete.
CREATE TABLE IF NOT EXISTS cards (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    public_id TEXT NOT NULL,
    public_prefix TEXT NOT NULL,
    public_number INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL,
    type TEXT NOT NULL CHECK (type IN ('feature', 'bug', 'task')),
    priority TEXT NOT NULL CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    due_date DATE,
    -- Hours.
    estimate DOUBLE PRECISION,
    labels TEXT[] NOT NULL DEFAULT '{}',
    blocked_by UUID REFERENCES cards(id) ON DELETE SET NULL,
    column_name TEXT NOT NULL DEFAULT 'backlog' CHECK (column_name IN ('backlog', 'in_process', 'done', 'qa', 'approved')),
    position INTEGER NOT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    UNIQUE (project_id, public_prefix, public_number)
);

CREATE INDEX IF NOT EXISTS cards_board_idx ON cards (project_id, column_name, position) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS card_assignees (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS card_assignees_active_key ON card_assignees (card_id, user_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS card_commits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS card_commits_active_key ON card_commits (card_id, url) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS card_comments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS card_comments_card_id_idx ON card_comments (card_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS card_subtasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    done BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS card_subtasks_card_id_idx ON card_subtasks (card_id) WHERE deleted_at IS NULL;

-- Like project_documents: either a link or a stored file.
CREATE TABLE IF NOT EXISTS card_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    kind TEXT NOT NULL CHECK (kind IN ('architecture', 'prototype')),
    title TEXT NOT NULL,
    url TEXT,
    storage_key TEXT,
    file_name TEXT,
    content_type TEXT,
    size BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CHECK ((url IS NULL) <> (storage_key IS NULL))
);

CREATE INDEX IF NOT EXISTS card_documents_card_id_idx ON card_documents (card_id) WHERE deleted_at IS NULL;

-- Who did what to a card. Rows are only ever added.
CREATE TABLE IF NOT EXISTS card_activity (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    action TEXT NOT NULL,
    field TEXT NOT NULL DEFAULT '',
    from_value TEXT NOT NULL DEFAULT '',
    to_value TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS card_activity_card_id_idx ON card_activity (card_id, id);

-- What every new review asks. Each review keeps its own copy, so changing
-- these leaves the reviews that exist as they are.
CREATE TABLE IF NOT EXISTS review_section_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title TEXT NOT NULL,
    position INTEGER NOT NULL,
    deleted_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS review_question_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    section_id UUID NOT NULL REFERENCES review_section_templates(id) ON DELETE CASCADE,
    question TEXT NOT NULL,
    position INTEGER NOT NULL,
    deleted_at TIMESTAMPTZ
);

-- A failed review stays as history; the card gets a new one.
CREATE TABLE IF NOT EXISTS reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    card_id UUID NOT NULL REFERENCES cards(id) ON DELETE CASCADE,
    reviewer_id UUID NOT NULL REFERENCES users(id),
    requested_by UUID NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'done')),
    result TEXT CHECK (result IN ('passed', 'failed')),
    -- The final question: feedback about the card as a whole.
    feedback TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    CHECK ((status = 'done') = (result IS NOT NULL))
);

-- One open review per card.
CREATE UNIQUE INDEX IF NOT EXISTS reviews_open_key ON reviews (card_id) WHERE status <> 'done' AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS reviews_card_id_idx ON reviews (card_id, created_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS reviews_reviewer_id_idx ON reviews (reviewer_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS review_questions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id UUID NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
    section TEXT NOT NULL,
    section_position INTEGER NOT NULL,
    question TEXT NOT NULL,
    position INTEGER NOT NULL,
    -- '' until it is answered.
    answer TEXT NOT NULL DEFAULT '' CHECK (answer IN ('', 'comply', 'not_comply', 'not_applicable')),
    feedback TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS review_questions_review_id_idx ON review_questions (review_id);
