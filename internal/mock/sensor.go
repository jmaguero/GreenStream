package mock

import (
	"context"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/jmaguero/greenstream/internal/db"
)

// Config controls mock sensor behavior.
type Config struct {
	GreenhouseID string
	Interval     time.Duration // how often a reading is emitted
}

// Generator emits simulated greenhouse sensor readings to a DB.
type Generator struct {
	cfg Config
	db  *db.DB
	rng *rand.Rand
}

// NewGenerator creates a Generator with the given config.
func NewGenerator(cfg Config, database *db.DB) *Generator {
	return &Generator{
		cfg: cfg,
		db:  database,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Run generates readings until ctx is cancelled.
func (g *Generator) Run(ctx context.Context) {
	ticker := time.NewTicker(g.cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			r := g.nextReading(t)
			if err := g.db.InsertReading(ctx, r); err != nil {
				log.Printf("mock: insert error: %v", err)
			}
		}
	}
}

// nextReading produces a plausible reading with gentle sinusoidal drift.
func (g *Generator) nextReading(t time.Time) db.Reading {
	phase := float64(t.Unix()) / 3600.0 // one cycle per hour

	return db.Reading{
		Time:         t,
		GreenhouseID: g.cfg.GreenhouseID,
		Temperature:  clamp(25+3*math.Sin(phase)+g.jitter(0.5), 18, 35),
		Humidity:     clamp(65+10*math.Sin(phase+1)+g.jitter(2), 40, 90),
		CO2:          clamp(800+200*math.Sin(phase+2)+g.jitter(20), 400, 1500),
		PARLight:     clamp(600+400*math.Sin(phase+3)+g.jitter(30), 0, 2000),
	}
}

func (g *Generator) jitter(scale float64) float64 {
	return (g.rng.Float64()*2 - 1) * scale
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
