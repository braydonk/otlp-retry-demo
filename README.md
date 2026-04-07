# OTLP Receiver Retry Demo

DISCLAIMER: This project is a demo generated mostly with Antigravity. It is purely for demonstration purposes and not intended for any real use. The configurations should not be taken as an example of good Collector configuration, as they are made deliberately bad to trigger the limiting responses.

This repository demonstrates OpenTelemetry Collector receiver behavior when encountering errors and capacity limits, specifically observing response codes and retry headers using a custom `otlpsender`.

## Running the Demo

Use the provided `Makefile` targets to run different configurations via Docker Compose.

### 1. gRPC with Sending Queue Limits

Sends OTLP logs via gRPC, testing sending queue limits.

```bash
make run-grpc-sendingqueue
```

### 2. gRPC with Memory Limiter

Sends OTLP logs via gRPC, testing memory limiter constraints.

```bash
make run-grpc-memorylimiter
```

### 3. HTTP with Sending Queue Limits

Sends OTLP logs via HTTP, testing sending queue limits.

```bash
make run-http-sendingqueue
```

### 4. HTTP with Memory Limiter

Sends OTLP logs via HTTP, testing memory limiter constraints.

```bash
make run-http-memorylimiter
```
