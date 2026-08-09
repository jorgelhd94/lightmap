CREATE TABLE IF NOT EXISTS projects (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    repo        TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS plans (
    id            TEXT PRIMARY KEY,
    project_id     TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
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

CREATE INDEX IF NOT EXISTS idx_plans_project ON plans(project_id);
CREATE INDEX IF NOT EXISTS idx_plans_status ON plans(status);
CREATE INDEX IF NOT EXISTS idx_plans_updated ON plans(updated_at DESC);

CREATE TABLE IF NOT EXISTS plan_blocks (
    id       TEXT PRIMARY KEY,
    plan_id  TEXT NOT NULL REFERENCES plans(id) ON DELETE CASCADE,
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
    block_id   TEXT NOT NULL DEFAULT '',
    block_type TEXT NOT NULL DEFAULT '',
    field      TEXT NOT NULL DEFAULT '',
    prev_value TEXT NOT NULL DEFAULT '',
    next_value TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_changes_plan ON plan_changes(plan_id, created_at);

-- A flow is one traced process. It is not a plan: nothing here proposes a change, and there is no
-- review lifecycle, only what the code does and when the trace was taken.
CREATE TABLE IF NOT EXISTS flows (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id),
    name       TEXT NOT NULL,
    entry      TEXT NOT NULL,
    summary    TEXT NOT NULL DEFAULT '',
    -- What the trace did not follow. The domain refuses an empty one.
    gaps       TEXT NOT NULL,
    -- The commit it was taken at, which is what a refresh diffs against.
    commit_sha TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_flows_project ON flows(project_id, updated_at);

-- Nodes are rows rather than a JSON blob so a comment can anchor to one later, the same way a
-- comment anchors to a block.
CREATE TABLE IF NOT EXISTS flow_nodes (
    id       TEXT PRIMARY KEY,
    flow_id  TEXT NOT NULL REFERENCES flows(id) ON DELETE CASCADE,
    key      TEXT NOT NULL,
    kind     TEXT NOT NULL,
    label    TEXT NOT NULL,
    detail   TEXT NOT NULL DEFAULT '',
    file     TEXT NOT NULL,
    symbol   TEXT NOT NULL DEFAULT '',
    line     INTEGER NOT NULL,
    service  TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_flow_nodes ON flow_nodes(flow_id, position);

CREATE TABLE IF NOT EXISTS flow_edges (
    id        TEXT PRIMARY KEY,
    flow_id   TEXT NOT NULL REFERENCES flows(id) ON DELETE CASCADE,
    from_node TEXT NOT NULL,
    to_node   TEXT NOT NULL,
    label     TEXT NOT NULL DEFAULT '',
    kind      TEXT NOT NULL DEFAULT 'call',
    position  INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_flow_edges ON flow_edges(flow_id, position);

-- A process is the life of one thing across every trigger that touches it. A flowchart is
-- sequential and cannot hold that; a state machine can, and its transitions point at the flows
-- that carry them out.
CREATE TABLE IF NOT EXISTS processes (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id),
    name       TEXT NOT NULL,
    -- What the states belong to, as the code names it: AccountOrderState.
    entity     TEXT NOT NULL,
    summary    TEXT NOT NULL DEFAULT '',
    commit_sha TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_processes_project ON processes(project_id, updated_at);

CREATE TABLE IF NOT EXISTS process_states (
    id         TEXT PRIMARY KEY,
    process_id TEXT NOT NULL REFERENCES processes(id) ON DELETE CASCADE,
    key        TEXT NOT NULL,
    name       TEXT NOT NULL,
    kind       TEXT NOT NULL,
    detail     TEXT NOT NULL DEFAULT '',
    file       TEXT NOT NULL,
    symbol     TEXT NOT NULL DEFAULT '',
    line       INTEGER NOT NULL,
    position   INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_process_states ON process_states(process_id, position);

CREATE TABLE IF NOT EXISTS process_transitions (
    id         TEXT PRIMARY KEY,
    process_id TEXT NOT NULL REFERENCES processes(id) ON DELETE CASCADE,
    from_state TEXT NOT NULL,
    to_state   TEXT NOT NULL,
    trigger    TEXT NOT NULL,
    detail     TEXT NOT NULL DEFAULT '',
    -- Key of the flow that carries it out, which is the join between the two layers.
    flow_key   TEXT NOT NULL DEFAULT '',
    file       TEXT NOT NULL,
    symbol     TEXT NOT NULL DEFAULT '',
    line       INTEGER NOT NULL,
    -- Nothing emits the trigger, so the move is drawn and marked as impossible.
    unwired    INTEGER NOT NULL DEFAULT 0,
    position   INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_process_transitions ON process_transitions(process_id, position);

-- A trace is re-recorded rather than edited, and the difference between two recordings is the
-- thing worth reading. One table for both subjects: the change has the same shape whether it is
-- about a flow's node or a lifecycle's transition, and two tables would be the clever-looking
-- option rather than the clearer one.
CREATE TABLE IF NOT EXISTS trace_changes (
    id           TEXT PRIMARY KEY,
    subject      TEXT NOT NULL,
    subject_id   TEXT NOT NULL,
    kind         TEXT NOT NULL,
    ref          TEXT NOT NULL DEFAULT '',
    label        TEXT NOT NULL DEFAULT '',
    prev_value   TEXT NOT NULL DEFAULT '',
    next_value   TEXT NOT NULL DEFAULT '',
    created_at   TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_trace_changes ON trace_changes(subject, subject_id, created_at);
