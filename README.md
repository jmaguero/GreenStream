# GreenStream

A Go microservice that ingests simulated IoT greenhouse sensor data (temperature,
humidity, CO₂, PAR light) into TimescaleDB and exposes a gRPC streaming API.

## Stack

| Component    | Technology                        |
|--------------|-----------------------------------|
| Language     | Go                                |
| Time-series  | TimescaleDB (PostgreSQL extension)|
| API          | gRPC (protobuf)                   |
| DB driver    | pgx v5                            |
| Dev env      | Docker Compose                    |

## Sensor Data

Two mock greenhouses (`gh-alpha`, `gh-beta`) emit readings every 2 seconds with
gentle sinusoidal drift to simulate realistic daily patterns.

| Field       | Range         | Unit        |
|-------------|---------------|-------------|
| temperature | 18 – 35       | °C          |
| humidity    | 40 – 90       | %           |
| co2         | 400 – 1500    | ppm         |
| par_light   | 0 – 2000      | µmol/m²/s   |

## Quick Start

```bash
# 1. Start TimescaleDB (runs migrations automatically)
make up

# 2. Build and run the server
make run

# 3. Stop the DB
make down
```

The gRPC server listens on `:50051` by default.

## Environment Variables

| Variable   | Default                                                       |
|------------|---------------------------------------------------------------|
| `DSN`      | `postgres://greenstream:greenstream@localhost:5432/greenstream?sslmode=disable` |
| `GRPC_ADDR`| `:50051`                                                      |

## gRPC API

Defined in [`proto/sensor/sensor.proto`](proto/sensor/sensor.proto).

```protobuf
service SensorService {
  rpc IngestReading(SensorReading) returns (IngestResponse);
  rpc StreamReadings(StreamRequest) returns (stream SensorReading);
}
```

- **IngestReading** — write a single reading to the DB
- **StreamReadings** — poll DB and stream live readings for a greenhouse

### Example with grpcurl

```bash
# Stream live readings from gh-alpha
grpcurl -plaintext -d '{"greenhouse_id":"gh-alpha","poll_interval_ms":1000}' \
  localhost:50051 sensor.SensorService/StreamReadings
```

## Project Structure

```
cmd/server/         # main entrypoint
internal/
  db/               # TimescaleDB connection, insert, query
  mock/             # simulated sensor data generator
  server/           # gRPC server implementation
proto/sensor/       # protobuf definition
gen/sensor/         # generated Go code (committed)
migrations/         # SQL schema (auto-applied by Docker Compose)
```

## Development

```bash
make test    # run unit tests
make proto   # regenerate gRPC code from .proto (requires protoc)
make build   # compile binary to bin/server
```
