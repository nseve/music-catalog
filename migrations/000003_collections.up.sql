CREATE TABLE mc.collection (
    id          SERIAL          PRIMARY KEY,
    user_id     INTEGER         NOT NULL REFERENCES mc.users(id) ON DELETE CASCADE,
    title       VARCHAR(255)    NOT NULL,
    is_public   BOOLEAN         NOT NULL DEFAULT FALSE
);

CREATE TABLE mc.collection_track (
    collection_id   INTEGER     NOT NULL REFERENCES mc.collection(id)   ON DELETE CASCADE,
    track_id        INTEGER     NOT NULL REFERENCES mc.track(id)        ON DELETE CASCADE,
    added_at        TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (collection_id, track_id)
);

CREATE INDEX idx_collection_user_id         ON mc.collection(user_id);
CREATE INDEX idx_collection_track_track_id  ON mc.collection_track(track_id);