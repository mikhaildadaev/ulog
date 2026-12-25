// ULOG (Universal Logger Observability Gateway)
// Copyright (C) 2026 Mikhail Dadaev
//
// SPDX-License-Identifier: AGPL-3.0-only
//
// This program is dual-licensed: you may redistribute it and/or modify
// it under the terms of the GNU Affero General Public License, version 3
// only, as published by the Free Software Foundation, or obtain a separate
// commercial license — see the LICENSE and README files for details.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.

package ulog

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func Benchmark_Telemetry_Debug_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithLevel(LevelDebug),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.DebugWithContext(ctx, DataLog, String("message", "test debug text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.DebugWithContext(ctx, DataLog, String("message", "test debug text"))
				}
			})
		})
	}
}
func Benchmark_Telemetry_Debug_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithLevel(LevelDebug),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.DebugWithContext(ctx, DataLog, String("message", "test debug text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.DebugWithContext(ctx, DataLog, String("message", "test debug text"))
			}
		})
	}
}
func Benchmark_Telemetry_Error_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
				}
			})
		})
	}
}
func Benchmark_Telemetry_Error_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
		})
	}
}
func Benchmark_Telemetry_Info_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.InfoWithContext(ctx, DataLog, String("message", "test info text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.InfoWithContext(ctx, DataLog, String("message", "test info text"))
				}
			})
		})
	}
}
func Benchmark_Telemetry_Info_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.InfoWithContext(ctx, DataLog, String("message", "test info text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.InfoWithContext(ctx, DataLog, String("message", "test info text"))
			}
		})
	}
}
func Benchmark_Telemetry_Warn_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.WarnWithContext(ctx, DataLog, String("message", "test warn text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.WarnWithContext(ctx, DataLog, String("message", "test warn text"))
				}
			})
		})
	}
}
func Benchmark_Telemetry_Warn_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, format.writer, format.bufferSize)
			if b.N == 1 {
				telemetry.WarnWithContext(ctx, DataLog, String("message", "test warn text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.WarnWithContext(ctx, DataLog, String("message", "test warn text"))
			}
		})
	}
}
func Benchmark_TelemetryLog_Error_Multi(b *testing.B) {
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithMode(format.mode, format.writer, format.bufferSize),
			)
			defer telemetry.Close()
			telemetryLogger := NewTelemetryLogger(LevelError, telemetry)
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetryLogger.Print("test error text")
				}
			})
		})
	}
}
func Benchmark_TelemetryLog_Error_Single(b *testing.B) {
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, DefaultWriterNull, defaultBufferSize},
		{"Sync", ModeSync, DefaultWriterNull, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			telemetry := NewTelemetry(
				WithMode(format.mode, format.writer, format.bufferSize),
			)
			defer telemetry.Close()
			telemetryLogger := NewTelemetryLogger(LevelError, telemetry)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetryLogger.Print("test error text")
			}
		})
	}
}
func Benchmark_SinkFile_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	cwd, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	tmpDir := filepath.Join(cwd, "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		b.Fatal(err)
	}
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, nil, defaultBufferSize},
		{"Sync", ModeSync, nil, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			logFile := filepath.Join(tmpDir, "bench_"+format.name+".log")
			sinkFile, err := NewSinkFile(logFile,
				WithFileMaxSize(15),
			)
			if err != nil {
				b.Fatal(err)
			}
			defer sinkFile.Close()
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithFormat(FormatJson),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, sinkFile, format.bufferSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
				}
			})
		})
	}
}
func Benchmark_SinkFile_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	cwd, err := os.Getwd()
	if err != nil {
		b.Fatal(err)
	}
	tmpDir := filepath.Join(cwd, "tmp")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		b.Fatal(err)
	}
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, nil, defaultBufferSize},
		{"Sync", ModeSync, nil, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			logFile := filepath.Join(tmpDir, "bench_"+format.name+".log")
			sinkFile, err := NewSinkFile(logFile,
				WithFileMaxSize(15),
			)
			if err != nil {
				b.Fatal(err)
			}
			defer sinkFile.Close()
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithFormat(FormatJson),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, sinkFile, format.bufferSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
		})
	}
}
func Benchmark_SinkHttp_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name    string
		mode    TypeMode
		bufSize int
	}{
		{"Async", ModeAsync, defaultBufferSize},
		{"Sync", ModeSync, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			sinkHttp, err := NewSinkHttp(server.URL,
				WithHttpDisabledBatch(),
				WithHttpDisabledCircuit(),
				WithHttpFilterLevel(LevelDebug),
			)
			if err != nil {
				b.Fatal(err)
			}
			defer sinkHttp.Close()
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithFormat(FormatJson),
				WithLevel(LevelDebug),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, sinkHttp, format.bufSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
				}
			})
		})
	}
}
func Benchmark_SinkHttp_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	formats := []struct {
		name    string
		mode    TypeMode
		bufSize int
	}{
		{"Async", ModeAsync, defaultBufferSize},
		{"Sync", ModeSync, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			sinkHttp, err := NewSinkHttp(server.URL,
				WithHttpDisabledBatch(),
				WithHttpDisabledCircuit(),
				WithHttpFilterLevel(LevelDebug),
			)
			if err != nil {
				b.Fatal(err)
			}
			defer sinkHttp.Close()
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithFormat(FormatJson),
				WithLevel(LevelDebug),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, sinkHttp, format.bufSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
		})
	}
}
func Benchmark_SinkS3_Multi(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, nil, defaultBufferSize},
		{"Sync", ModeSync, nil, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			sinkS3, err := NewSinkS3(
				server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
				WithS3Batch(1000, 5*time.Second),
				WithS3Gzip(false),
			)
			if err != nil {
				b.Fatal(err)
			}
			defer sinkS3.Close()
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithFormat(FormatJson),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, sinkS3, format.bufferSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
				}
			})
		})
	}
}
func Benchmark_SinkS3_Single(b *testing.B) {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	formats := []struct {
		name       string
		mode       TypeMode
		writer     io.Writer
		bufferSize int
	}{
		{"Async", ModeAsync, nil, defaultBufferSize},
		{"Sync", ModeSync, nil, 0},
	}
	for _, format := range formats {
		b.Run(format.name, func(b *testing.B) {
			sinkS3, err := NewSinkS3(
				server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
				WithS3Batch(1000, 5*time.Second),
				WithS3Gzip(false),
			)
			if err != nil {
				b.Fatal(err)
			}
			defer sinkS3.Close()
			telemetry := NewTelemetry(
				WithExtractor("node_id", "trace_id"),
				WithFormat(FormatJson),
			)
			defer telemetry.Close()
			telemetry.SetMode(format.mode, sinkS3, format.bufferSize)
			if b.N == 1 {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				telemetry.ErrorWithContext(ctx, DataLog, String("message", "test error text"))
			}
		})
	}
}
