package db

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Reading represents a single sensor reading stored in TimescaleDB.
type Reading struct {
	Time         time.Time
	GreenhouseID string
	Temperature  float64
	Humidity     float64
	CO2          float64
	PARLight     float64
}

// DB wraps a pgxpool connection pool.
type DB struct {
	pool *pgxpool.Pool
}

// New connects to TimescaleDB using the provided DSN.
func New(ctx context.Context, dsn string) (*DB, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}
	return &DB{pool: pool}, nil
}

// Close closes the connection pool.
func (d *DB) Close() {
	d.pool.Close()
}

// InsertReading writes a sensor reading to the hypertable.
func (d *DB) InsertReading(ctx context.Context, r Reading) error {
	_, err := d.pool.Exec(ctx,
		`INSERT INTO sensor_readings (time, greenhouse_id, temperature, humidity, co2, par_light)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		r.Time, r.GreenhouseID, r.Temperature, r.Humidity, r.CO2, r.PARLight,
	)
	return err
}

// QueryRecent returns the N most recent readings for a greenhouse.
func (d *DB) QueryRecent(ctx context.Context, greenhouseID string, limit int) ([]Reading, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT time, greenhouse_id, temperature, humidity, co2, par_light
		 FROM sensor_readings
		 WHERE greenhouse_id = $1
		 ORDER BY time DESC
		 LIMIT $2`,
		greenhouseID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []Reading
	for rows.Next() {
		var r Reading
		if err := rows.Scan(&r.Time, &r.GreenhouseID, &r.Temperature, &r.Humidity, &r.CO2, &r.PARLight); err != nil {
			return nil, err
		}
		readings = append(readings, r)
	}
	return readings, rows.Err()
}

// QueryAfter returns readings newer than 'after' for a greenhouse, oldest first.
func (d *DB) QueryAfter(ctx context.Context, greenhouseID string, after time.Time, limit int) ([]Reading, error) {
	rows, err := d.pool.Query(ctx,
		`SELECT time, greenhouse_id, temperature, humidity, co2, par_light
		 FROM sensor_readings
		 WHERE greenhouse_id = $1
		   AND time > $2
		 ORDER BY time ASC
		 LIMIT $3`,
		greenhouseID, after, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []Reading
	for rows.Next() {
		var r Reading
		if err := rows.Scan(&r.Time, &r.GreenhouseID, &r.Temperature, &r.Humidity, &r.CO2, &r.PARLight); err != nil {
			return nil, err
		}
		readings = append(readings, r)
	}
	return readings, rows.Err()
}
