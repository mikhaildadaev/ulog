---
outline: deep
---

# API / Core / Types

::: info **Info**
This page documents all data types `DataLog`, `DataMetric`, `DataTrace` and all 16 field types. Each field is shown with a working code example and expected JSON output.
:::

## Data
One API for three signal types: logs, metrics, and traces

### Log
Human-readable log messages
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("namespace", "exam-types"),
		ulog.String("message", "test"),
	)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","namespace":"exam-types","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","service":"service-name","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

### Metric
Machine metrics
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
	ulog.String("namespace", "exam-types"),
	ulog.String("name", "http_requests_total"),
	ulog.String("type", "counter"),
	ulog.Float64("value", 42.0),
	ulog.String("method", "GET"),
	ulog.String("path", "/api/users"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"metric","namespace":"exam-types","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","service":"service-name","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

### Trace
Distributed traces
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
	ulog.String("namespace", "exam-types"),
	ulog.String("name", "test"),
	ulog.Kind(ulog.KindServer),
	ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
	ulog.Duration("duration", 150*time.Millisecond),
	ulog.Time("start_time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
	ulog.String("status", "OK"),
	ulog.String("status_message", "everything is fine"),
	ulog.Strings("links", []string{
		"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
	}),
	ulog.String("http.method", "GET"),
	ulog.String("http.url", "/api/users"),
	ulog.Int("http.status_code", 200),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"trace","namespace":"exam-types","name":"test","kind":2,"parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","service":"service-name","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
```

## Field
16 type-safe field constructors.

### Bool
Boolean field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Bool("bool", true),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","bool":true}
```

### Bools
Boolean slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Bools("bools", []bool{true, false}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","bools":[true,false]}
```

### Duration
Duration field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Duration("duration", 5*time.Second),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","duration":"5s"}
```

### Durations
Duration slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Durations("durations", []time.Duration{5*time.Second, 10*time.Second}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","durations":["5s","10s"]}
```

### Error
Error field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Error(fmt.Errorf("err")),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","error":"err"}
```

### Errors
Error slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Errors([]error{fmt.Errorf("err1"), fmt.Errorf("err2")}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","errors":["err1","err2"]}
```

### Float64
Float64 field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Float64("float64", 3.14159),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","float64":3.14159}
```

### Floats64
Float64 slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Floats64("floats64", []float64{1.5, 2.5}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","floats64":[1.5,2.5]}
```

### Int
Int field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Int("int", 42),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","int":42}
```

### Ints
Int slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Ints("ints", []int{10, 20}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","ints":[10,20]}
```

### Int64
Int64 field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Int64("int64", 1234567890),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","int64":1234567890}
```

### Ints64
Int64 slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Ints64("ints64", []int64{1234567890, 9876543210}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","ints64":[1234567890,9876543210]}
```

### String
String field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.String("string", "str"),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","string":"str"}
```

### Strings
String slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Strings("strings", []string{"str1", "str2"}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","strings":["str1","str2"]}
```

### Time
Time field
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
	ulog.Time("time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","time":"2026-12-25T13:15:00.000000+03:00"}
```

### Times
Time slice
```go
buf := &bytes.Buffer{}
telemetry := ulog.NewTelemetry(
	ulog.WithExtractor("environment", "host_id", "instance_id", "service", "version", "trace_id"),
	ulog.WithFormat(ulog.FormatJson),
	ulog.WithMode(ulog.ModeSync, buf),
)
defer telemetry.Close()
telemetry.InfoWithoutContext(ulog.DataLog,
    ulog.Times("times", []time.Time{time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600)), time.Date(2025, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))}),
)
fmt.Println(ulog.NormalizeOutput(buf.String()))
```
**Result:**
```json
{"level":"info","type":"log","times":["2026-12-25T13:15:00.000000+03:00","2025-12-25T13:15:00.000000+03:00"]}
```
