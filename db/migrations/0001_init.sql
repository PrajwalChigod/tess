-- Core session/window/pane structure, plus normalized tags.
--
-- The snapshots table (misc/tess-prd.md §6) is deliberately NOT created
-- here — it ships as its own migration when v0.4 (snapshot support) work
-- starts, per misc/tess-workflow.md.
--
-- Tags are normalized (tags + session_tags) rather than a JSON array on
-- sessions, so `tess ls --tag`/`tess search` (v0.2) can filter with plain
-- SQL WHERE/JOIN instead of scanning JSON text.

CREATE TABLE sessions (
    id          INTEGER PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    project     TEXT,
    saved_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    restored_at DATETIME
);

CREATE INDEX idx_sessions_project ON sessions(project);

CREATE TABLE windows (
    id           INTEGER PRIMARY KEY,
    session_id   INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    window_index INTEGER NOT NULL,
    name         TEXT,
    layout       TEXT,             -- tmux layout string
    UNIQUE (session_id, window_index)
);

CREATE INDEX idx_windows_session_id ON windows(session_id);

CREATE TABLE panes (
    id         INTEGER PRIMARY KEY,
    window_id  INTEGER NOT NULL REFERENCES windows(id) ON DELETE CASCADE,
    pane_index INTEGER NOT NULL,
    cwd        TEXT,               -- current working directory
    command    TEXT,               -- last active command
    UNIQUE (window_id, pane_index)
);

CREATE INDEX idx_panes_window_id ON panes(window_id);

CREATE TABLE tags (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE session_tags (
    session_id INTEGER NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
    tag_id     INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (session_id, tag_id)
);

CREATE INDEX idx_session_tags_tag_id ON session_tags(tag_id);
