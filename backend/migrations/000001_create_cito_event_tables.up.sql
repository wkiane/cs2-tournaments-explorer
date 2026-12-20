CREATE TABLE events (
    id BIGSERIAL PRIMARY KEY,
    external_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    slug TEXT NOT NULL,
    location TEXT NOT NULL DEFAULT '',
    prize_pool BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT '',
    format TEXT NOT NULL DEFAULT '',
    tier TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ,
    ends_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE teams (
    id BIGSERIAL PRIMARY KEY,
    external_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    slug TEXT NOT NULL DEFAULT '',
    tag TEXT NOT NULL DEFAULT '',
    logo_url TEXT NOT NULL DEFAULT '',
    country_code TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE event_teams (
    event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    team_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
    seed INT,
    placement_from INT,
    placement_to INT,
    placement_label TEXT NOT NULL DEFAULT '',
    prize BIGINT NOT NULL DEFAULT 0,
    prize_currency TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, team_id)
);
CREATE INDEX idx_event_teams_team_id ON event_teams(team_id);

CREATE TABLE matches (
    id BIGSERIAL PRIMARY KEY,
    external_id TEXT NOT NULL UNIQUE,
    event_id BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    stage_name TEXT NOT NULL DEFAULT '',
    best_of INT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT '',
    starts_at TIMESTAMPTZ,
    team1_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
    team2_id BIGINT NOT NULL REFERENCES teams(id) ON DELETE RESTRICT,
    team1_score INT NOT NULL DEFAULT 0,
    team2_score INT NOT NULL DEFAULT 0,
    winner_team_id BIGINT REFERENCES teams(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_matches_event_id ON matches(event_id);
CREATE INDEX idx_matches_team1_id ON matches(team1_id);
CREATE INDEX idx_matches_team2_id ON matches(team2_id);
CREATE INDEX idx_matches_winner_team_id ON matches(winner_team_id);

CREATE TABLE match_maps (
    id BIGSERIAL PRIMARY KEY,
    external_id TEXT NOT NULL UNIQUE,
    match_id BIGINT NOT NULL REFERENCES matches(id) ON DELETE CASCADE,
    map_number INT NOT NULL,
    map_name TEXT NOT NULL DEFAULT '',
    team1_score INT NOT NULL DEFAULT 0,
    team2_score INT NOT NULL DEFAULT 0,
    winner_team_id BIGINT REFERENCES teams(id) ON DELETE RESTRICT,
    pick_team_id BIGINT REFERENCES teams(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (match_id, map_number)
);
CREATE INDEX idx_match_maps_winner_team_id ON match_maps(winner_team_id);
CREATE INDEX idx_match_maps_pick_team_id ON match_maps(pick_team_id);

-- Cache das respostas da Cito: evita gastar créditos da cota mensal.
CREATE TABLE api_raw (
    id BIGSERIAL PRIMARY KEY,
    path TEXT NOT NULL UNIQUE,
    body JSONB NOT NULL,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
