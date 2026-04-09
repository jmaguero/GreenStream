package mock

import (
	"testing"
	"time"
)

func TestNextReadingInRange(t *testing.T) {
	g := NewGenerator(Config{GreenhouseID: "test", Interval: time.Second}, nil)
	now := time.Now()

	for i := 0; i < 100; i++ {
		r := g.nextReading(now.Add(time.Duration(i) * time.Minute))

		if r.Temperature < 18 || r.Temperature > 35 {
			t.Errorf("temperature out of range: %f", r.Temperature)
		}
		if r.Humidity < 40 || r.Humidity > 90 {
			t.Errorf("humidity out of range: %f", r.Humidity)
		}
		if r.CO2 < 400 || r.CO2 > 1500 {
			t.Errorf("co2 out of range: %f", r.CO2)
		}
		if r.PARLight < 0 || r.PARLight > 2000 {
			t.Errorf("par_light out of range: %f", r.PARLight)
		}
	}
}
