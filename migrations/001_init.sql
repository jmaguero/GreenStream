CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS sensor_readings (
    time          TIMESTAMPTZ       NOT NULL,
    greenhouse_id TEXT              NOT NULL,
    temperature   DOUBLE PRECISION  NOT NULL,
    humidity      DOUBLE PRECISION  NOT NULL,
    co2           DOUBLE PRECISION  NOT NULL,
    par_light     DOUBLE PRECISION  NOT NULL
);

SELECT create_hypertable('sensor_readings', 'time', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_sensor_readings_greenhouse
    ON sensor_readings (greenhouse_id, time DESC);
