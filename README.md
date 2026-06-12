# Concurrent URL Checker

A CLI-based URL monitoring tool built in Go that checks the availability of multiple websites and compares sequential versus concurrent execution using goroutines and wait groups.

## Features

- Check multiple URLs from the command line
- Measure response times
- Detect website availability
- Save response bodies to log files
- Sequential execution mode
- Concurrent execution using Goroutines
- Synchronization using WaitGroups

## Inference

- go routines concurrent check takes miles less time obv

## Future Improvements

- Channels for result aggregation
- Worker Pool implementation
- Request timeouts with Context
- Retry mechanism
- CSV/JSON exports
- URL health statistics

## Run

```bash
go run .
```

---
