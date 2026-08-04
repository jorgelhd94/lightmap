CREATE TABLE IF NOT EXISTS sources (
    id              TEXT PRIMARY KEY,
    kind            TEXT NOT NULL,
    name            TEXT NOT NULL UNIQUE,
    location        TEXT NOT NULL DEFAULT '',
    default_branch  TEXT NOT NULL DEFAULT 'main',
    created_at      TEXT NOT NULL,
    last_indexed_at TEXT,
    index_status    TEXT NOT NULL DEFAULT 'not_indexed'
);

CREATE TABLE IF NOT EXISTS users (
    id           TEXT PRIMARY KEY,
    github_login TEXT NOT NULL UNIQUE,
    name         TEXT NOT NULL DEFAULT '',
    avatar_url   TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS plans (
    id            TEXT PRIMARY KEY,
    source_id     TEXT NOT NULL REFERENCES sources(id) ON DELETE CASCADE,
    title         TEXT NOT NULL,
    summary       TEXT NOT NULL DEFAULT '',
    language      TEXT NOT NULL DEFAULT 'en',
    status        TEXT NOT NULL,
    created_by    TEXT NOT NULL DEFAULT '',
    agent_session TEXT NOT NULL DEFAULT '',
    revision      INTEGER NOT NULL DEFAULT 0,
    decided_by    TEXT NOT NULL DEFAULT '',
    decided_at    TEXT,
    archived_at   TEXT,
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_plans_source ON plans(source_id);
CREATE INDEX IF NOT EXISTS idx_plans_status ON plans(status);
CREATE INDEX IF NOT EXISTS idx_plans_updated ON plans(updated_at DESC);

-- Step ids are author-given and only unique inside their plan, which is what
-- update_plan_step(plan_id, step_id) addresses.
CREATE TABLE IF NOT EXISTS plan_steps (
    plan_id    TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    id         TEXT NOT NULL,
    parent_ids TEXT NOT NULL DEFAULT '[]',
    title      TEXT NOT NULL,
    rationale  TEXT NOT NULL DEFAULT '',
    risk       TEXT NOT NULL DEFAULT 'low',
    position   INTEGER NOT NULL DEFAULT 0,
    refs       TEXT NOT NULL DEFAULT '[]',
    PRIMARY KEY (plan_id, id)
);

CREATE TABLE IF NOT EXISTS plan_blocks (
    id       TEXT PRIMARY KEY,
    plan_id  TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    step_id  TEXT NOT NULL DEFAULT '',
    type     TEXT NOT NULL,
    payload  TEXT NOT NULL,
    position INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_blocks_plan ON plan_blocks(plan_id, position);

-- block_id is deliberately not a foreign key: a revision may replace the block
-- a comment was anchored to, and losing the comment would lose the feedback.
CREATE TABLE IF NOT EXISTS comments (
    id          TEXT PRIMARY KEY,
    plan_id     TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    step_id     TEXT NOT NULL DEFAULT '',
    block_id    TEXT NOT NULL DEFAULT '',
    author_id   TEXT NOT NULL REFERENCES users(id),
    body        TEXT NOT NULL,
    reply       TEXT NOT NULL DEFAULT '',
    resolved    INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL,
    resolved_at TEXT,
    edited_at   TEXT
);

CREATE INDEX IF NOT EXISTS idx_comments_plan ON comments(plan_id, resolved, created_at);

-- A plan keeps no history of its own, so each agent edit is recorded as it happens.
CREATE TABLE IF NOT EXISTS plan_changes (
    id         TEXT PRIMARY KEY,
    plan_id    TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,
    step_id    TEXT NOT NULL DEFAULT '',
    step_title TEXT NOT NULL DEFAULT '',
    block_id   TEXT NOT NULL DEFAULT '',
    block_type TEXT NOT NULL DEFAULT '',
    field      TEXT NOT NULL DEFAULT '',
    prev_value TEXT NOT NULL DEFAULT '',
    next_value TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_changes_plan ON plan_changes(plan_id, created_at);
