# GreenStream — Build Plan

A Go microservice ingesting IoT greenhouse sensor data into TimescaleDB,
exposed via a gRPC streaming API with mocked sensor data.

---

## Architecture

```
[Mock Sensor Generator] --> [Ingest Service] --> [TimescaleDB (hypertable)]
                                                         |
                                              [gRPC Streaming Server]
                                                         |
                                              [gRPC Client / consumer]
```

## Stack

- **Go** — service logic
- **gRPC + protobuf** — streaming API
- **TimescaleDB** (PostgreSQL extension) — time-series storage
- **pgx** — PostgreSQL driver
- **Docker Compose** — local dev environment

## Sensor Readings Schema

| Field         | Type      | Notes                          |
|---------------|-----------|--------------------------------|
| greenhouse_id | string    | identifies the greenhouse      |
| timestamp     | timestampz| TimescaleDB partition key      |
| temperature   | float64   | Celsius, range 18–35           |
| humidity      | float64   | %, range 40–90                 |
| co2           | float64   | ppm, range 400–1500            |
| par_light     | float64   | µmol/m²/s, range 0–2000        |

## Project Structure

```
GreenStream/
├── cmd/server/main.go          # entrypoint
├── internal/
│   ├── db/                     # TimescaleDB connection + queries
│   ├── mock/                   # sensor data generator
│   └── server/                 # gRPC server implementation
├── proto/sensor/sensor.proto   # protobuf definition
├── gen/sensor/                 # generated gRPC code (committed)
├── migrations/001_init.sql     # DB schema + hypertable setup
├── docker-compose.yml          # TimescaleDB service
├── Makefile                    # build, proto gen, migrate, run
└── go.mod
```

## gRPC API

```protobuf
service SensorService {
  rpc IngestReading(SensorReading) returns (IngestResponse);
  rpc StreamReadings(StreamRequest) returns (stream SensorReading);
}
```

- `IngestReading` — write a single reading to DB
- `StreamReadings` — live-stream readings for a greenhouse from DB

---

## Milestones

- [x] **M1 — Project Setup**: Go module, Makefile, Docker Compose, directory structure
- [x] **M2 — Database Layer**: migrations, TimescaleDB hypertable, pgx connection + insert/query
- [x] **M3 — gRPC API**: protobuf definition, code generation, gRPC server skeleton
- [x] **M4 — Mock Ingestion**: sensor data generator writing to DB via ingest handler
- [x] **M5 — Streaming**: `StreamReadings` RPC polls DB and streams readings to client
- [x] **M6 — Wire-up & Smoke Test**: everything runs end-to-end with `docker compose up`

---

## Branches

| Branch                  | Milestone |
|-------------------------|-----------|
| feat/project-setup      | M1        |
| feat/database           | M2        |
| feat/grpc-api           | M3        |
| feat/mock-ingestion     | M4 + M5   |
