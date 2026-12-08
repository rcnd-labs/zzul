CREATE TABLE site (
    site_id         TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    base_url        TEXT NOT NULL,
    host            TEXT NOT NULL UNIQUE,
    allowed_domains TEXT NOT NULL DEFAULT '[]',
    status          TEXT NOT NULL,
    created_at      INTEGER NOT NULL
);

CREATE TABLE site_group (
    site_id      TEXT NOT NULL REFERENCES site(site_id),
    group_id     TEXT NOT NULL,
    name         TEXT NOT NULL,
    link_ttl_sec INTEGER NOT NULL,
    status       TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    PRIMARY KEY (site_id, group_id)
);

CREATE TABLE link (
    link_id    TEXT PRIMARY KEY,
    site_id    TEXT NOT NULL,
    group_id   TEXT NOT NULL,
    code       TEXT NOT NULL,
    code_type  TEXT NOT NULL,
    target_url TEXT NOT NULL,
    status     TEXT NOT NULL,
    expires_at INTEGER,
    created_at INTEGER NOT NULL,
    created_by TEXT NOT NULL,
    updated_at INTEGER NOT NULL,
    FOREIGN KEY (site_id, group_id) REFERENCES site_group(site_id, group_id),
    UNIQUE (site_id, code)
);
CREATE INDEX link_group_idx ON link (site_id, group_id, link_id);

CREATE TABLE link_history (
    history_id INTEGER PRIMARY KEY,
    link_id    TEXT NOT NULL REFERENCES link(link_id),
    action     TEXT NOT NULL,
    old_value  TEXT NOT NULL,
    new_value  TEXT NOT NULL,
    actor      TEXT NOT NULL,
    changed_at INTEGER NOT NULL
);
CREATE INDEX link_history_link_idx ON link_history (link_id);

CREATE TABLE link_click (
    link_id         TEXT PRIMARY KEY REFERENCES link(link_id),
    clicks          INTEGER NOT NULL,
    last_clicked_at INTEGER NOT NULL
);

CREATE TABLE api_key (
    key_id       TEXT PRIMARY KEY,
    key_hash     BLOB NOT NULL UNIQUE,
    name         TEXT NOT NULL,
    site_id      TEXT REFERENCES site(site_id),
    group_id     TEXT,
    permission   TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    revoked_at   INTEGER,
    last_used_at INTEGER
);
