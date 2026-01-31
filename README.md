# Ingestor

Ingestor is a production-grade, backend-only, high-throughput security event ingestion gateway written in Go. It is designed to reliably ingest, batch, and process massive volumes of telemetry with strict correctness and backpressure guarantees.

## Architecture

The system follows a Hexagonal (Ports & Adapters) architecture:

- **Domain**: Core `Event` types and rules.
- **Server (HTTP)**: Ingestion port. Accepts JSON, validates, and pushes to an internal buffer.
- **Buffer (Batcher)**: Accumulates events in memory. Flushes based on **Size** (default 100) or **Time** (default 500ms).
- **Processor (Worker)**: A pool of workers that "process" events. Handles deduplication and simulated downstream writes.

### Data Flow
1. **Request**: POST `/ingest` with JSON payload.
2. **Admission**: HTTP Handler validates schema. Checks `InputChannel` capacity.
3. **Backpressure**:
    - If `InputChannel` is available: Event accepted (HTTP 202).
    - If `InputChannel` is full: Event rejected (HTTP 429).
4. **Batching**: `Batcher` reads from `InputChannel`, creates chunks of `[]Event`.
5. **Processing**: `Worker` picks up a batch, deduplicates against LRU cache, and simulates write I/O.

## Concurrency Model

- **Channel-based Communication**: Goroutines communicate via typed channels (`chan Event`, `chan []Event`).
- **Bounded Resources**:
    - `InputBufferSize`: Limits incoming requests before processing.
    - `WorkerCount`: Limits concurrent processing/writing tasks.
- **Graceful Shutdown**: On SIGTERM/SIGINT, the system:
    1. Stops the HTTP server (drains in-flight requests).
    2. Signals `Batcher` to flush remaining events.
    3. Waits for `Processor` workers to finish active batches.

## Usage

### Build
```bash
go build -o ingestor ./cmd/ingestor
```

### Start Server
```bash
# Defaults: Port 8080, Workers 10
./ingestor start
```

### Commands

#### data ingestion
Send a single event (for testing):
```bash
./ingestor send --file events.json
```

#### Observability
Get real-time metrics:
```bash
./ingestor stats
```
Metrics include:
- `events_received`: Total HTTP requests.
- `events_accepted`: Successfully queued events.
- `events_dropped`: Rejected due to overload (429).
- `batches_flushed`: Batches sent to workers.

#### Benchmarking
Run a built-in load generator:
```bash
./ingestor benchmark --rate 1000 --concurrency 50 --duration 10s
```

## Performance & Benchmarking

The system is designed to handle bursty traffic.
- **Throughput**: Scales linearly with `worker_count` until CPU/Network saturation.
- **Backpressure**: When the `InputBufferSize` is full (due to slow workers), the API immediately returns HTTP 429, preventing OOM crashes.
