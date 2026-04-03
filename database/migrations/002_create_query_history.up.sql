CREATE TABLE query_history (
    id                  SERIAL PRIMARY KEY,
    camera_model        VARCHAR(255) NOT NULL,
    scene_description   TEXT NOT NULL,
    lighting_conditions VARCHAR(100),
    output_type         VARCHAR(20),
    style               VARCHAR(100),
    response_json       JSONB NOT NULL,
    created_at          TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_query_history_created_at ON query_history(created_at DESC);
CREATE INDEX idx_query_history_camera ON query_history(camera_model);
