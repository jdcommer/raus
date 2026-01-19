# Raus

Raus is a lightweight CLI tool designed to filter logs, specifically optimized for NestJS application logs. It allows you to filter out noise by excluding logs from specific services defined in a configuration file.

## Features

- **NestJS Log Support**: automatically detects NestJS log formats (`[Nest]`).
- **Service Filtering**: Exclude logs from specific services or components (e.g., `LockingService`, `NutCracker`).
- **Dynamic Configuration**: Watches the configuration file for changes and updates filtering rules in real-time.
- **Flexible Output**: Reads from `stdin` and writes to `stdout` or a specified output file.

## Installation

```bash
go install github.com/jdcommer/raus@latest
```

Or build from source:

```bash
git clone https://github.com/jdcommer/raus.git
cd raus
make build
```

## Usage

Raus reads from standard input, making it easy to pipe logs into it.

```bash
# Filter existing log file
cat app.log | raus

# Filter live logs
tail -f app.log | raus
```

### Options

- `-c`: Path to configuration file (default: looks for `.raus.yaml` in CWD or Home).
- `-o`: Path to output file (logs will be written to both stdout and this file).

Example:
```bash
tail -f app.log | raus -c ./my-config.yaml -o filtered.log
```

## Configuration

Create a `.raus.yaml` file to define your exclusions.

```yaml
excludes:
  - LockingService
  - HealthController
  - MetricsService
```

Any log entry containing `[LockingService]`, `[HealthController]`, etc., will be filtered out from the output.

## Development & Testing

A simulation script is provided in `test/stream.go` to help verify filtering behavior with a continuous stream of colored logs and varied data structures.

```bash
# Run the simulation piped into raus
go run test/stream.go | go run main.go -c .raus.yaml
```

The script simulates:
- Continuous NestJS-formatted logs
- ANSI color codes
- Multi-line objects (JSON-like structures)
- Variable stream rates (occasional pauses)
