# Sky Observation Vault

A small, modular Go service for coordinating remote-observatory observation plans and captured frames. It is designed for local demonstrations and uses an in-memory repository.

## Run

```bash
go run ./cmd/atlasd --addr :18080
```

The service exposes `GET /health`, `POST /v1/observations`, `GET /v1/observations/{id}`, `POST /v1/observations/{id}/frames`, and `POST /v1/observations/{id}/review`.

## Build and test

```bash
go build ./...
go test ./...
```

## Input

Create a plan with JSON containing `target`, `observer`, and `requested_frames`. A frame contains `exposure_ms`, `filter`, and `checksum`. A review contains `reviewer`, `decision` (`accept`, `request_capture`, or `reject`), and `note`.

## Configuration

`--addr` selects the listening address and defaults to `:18080`. `SKY_OBSERVATORY_ADDR` can also provide the default address.
