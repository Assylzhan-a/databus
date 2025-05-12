# Databus - Simple Event Streaming Application

## Features

- HTTP API to accept incoming event data (ID, timestamp, payload)
- Concurrent-safe, in-memory storage for incoming events
- Background workers to process events concurrently
- Event transformation (uppercase payload, add metadata)
- Graceful shutdown handling

## Project Structure

```
databus/
├── cmd/
│   └── server/        # Application entry point
├── internal/
│   ├── api/           # HTTP API implementation
│   ├── models/        # Data models
│   ├── processor/     # Event processing logic
│   └── store/         # Event storage implementation
└── README.md
```

## Setup

1. Build the application:

```bash
go build -o databus ./cmd/server
```

## Running the Application

Start the server:

```bash
./databus
```

The server starts on port 8080 by default.

### Configuration

The application can be configured using environment variables:

| Environment Variable | Description | Default |
|----------------------|-------------|---------|
| SERVER_PORT | HTTP server port | 8080 |
| SERVER_READ_TIMEOUT | HTTP read timeout | 10s |
| SERVER_WRITE_TIMEOUT | HTTP write timeout | 10s |
| SERVER_IDLE_TIMEOUT | HTTP idle timeout | 120s |
| STORE_CHANNEL_BUFFER_SIZE | Size of event channel buffer | 100 |
| PROCESSOR_NUM_WORKERS | Number of event processor workers | 3 |

## API Usage

### Create an Event

```bash
curl -X POST http://localhost:8080/events \
  -H "Content-Type: application/json" \
  -d '{"id":"event1","payload":"hello world"}'
```

### Get All Events

```bash
curl -X GET http://localhost:8080/events
```

### Health Check

```bash
curl -X GET http://localhost:8080/health
```

## Running Tests

Run all tests:

```bash
go test ./...
```

## Architecture

- The application follows a clean architecture approach with clear separation of concerns.
- Event processing is done concurrently by multiple workers.
- The event store is thread-safe using mutexes and channels.
- The HTTP API is built with the Gorilla Mux router.
- Events flow through the system via channels for efficient processing.

## Scaling Considerations

- Current implementation uses in-memory storage, suitable for moderate loads.
- For higher loads, we need to replace the in-memory store with a distributed solution like Redis, Kafka, or a database.
- The number of processor workers can be adjusted based on the available CPU cores.