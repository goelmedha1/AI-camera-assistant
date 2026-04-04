CREATE TABLE cameras (
    id                      SERIAL PRIMARY KEY,
    name                    VARCHAR(255) NOT NULL UNIQUE,
    brand                   VARCHAR(100) NOT NULL,
    type                    VARCHAR(50) NOT NULL,
    sensor_type             VARCHAR(100),
    max_photo_res           VARCHAR(50),
    max_video_res           VARCHAR(50),
    max_fps                 INTEGER,
    has_adjustable_aperture BOOLEAN DEFAULT false,
    aperture_range          VARCHAR(50),
    iso_range               VARCHAR(50),
    color_profiles          TEXT,
    has_nd_filter           BOOLEAN DEFAULT false,
    stabilization           VARCHAR(100),
    created_at              TIMESTAMP DEFAULT NOW()
);
