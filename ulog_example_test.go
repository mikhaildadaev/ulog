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

package ulog_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/mikhaildadaev/ulog/v2"
)

func Example_core_constructors_newTelemetry() {
	buf := &bytes.Buffer{}
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700")
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("node_id", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithLevel(ulog.LevelDebug),
		ulog.WithMode(ulog.ModeAsync, buf, 1000),
		ulog.WithTheme(ulog.ThemeDark),
	)
	defer telemetry.Close()
	telemetry.InfoWithContext(ctx, ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.InfoWithContext(ctx, ulog.DataMetric,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.InfoWithContext(ctx, ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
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
	telemetry.SetExtractor()
	telemetry.SetFormat(ulog.FormatText)
	telemetry.SetLevel(ulog.LevelDebug)
	telemetry.SetMode(ulog.ModeSync, buf)
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Info(ulog.DataMetric,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Info(ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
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
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-telemetry","service":"payments","version":"1.0.0","message":"test","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f","node_id":"123-abc","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"metric","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-telemetry","service":"payments","version":"1.0.0","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users","node_id":"123-abc","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"trace","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-telemetry","service":"payments","version":"1.0.0","name":"test","kind":2,"span_id":"EEE19B7E-C3C1-B100","parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"node_id":"123-abc","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// [INFO] type="log" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" namespace="exam-telemetry" service="payments" version="1.0.0" message="test" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
	// [INFO] type="metric" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" namespace="exam-telemetry" service="payments" version="1.0.0" name="http_requests_total" type="counter" value=42.0 method="GET" path="/api/users"
	// [INFO] type="trace" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" namespace="exam-telemetry" service="payments" version="1.0.0" name="test" kind=2 trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" parent_span_id="AAA19B7E-C3C1-B100" duration="150ms" start_time="2026-12-25T13:15:00.000000+03:00" status="OK" status_message="everything is fine" links=["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"] http.method="GET" http.url="/api/users" http.status_code=200
}
func Example_core_constructors_newTelemetryLog() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, buf),
		ulog.WithFormat(ulog.FormatText),
	)
	defer telemetry.Close()
	telemetryLogger := ulog.NewTelemetryLogger(ulog.LevelError, telemetry)
	telemetryLogger.Println("this will be logged as ERROR")
	telemetryLogger.Printf("user %s failed to login", "john")
	telemetryLogger.Println("another error message")
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// [ERROR] type="log" message="this will be logged as ERROR"
	// [ERROR] type="log" message="user john failed to login"
	// [ERROR] type="log" message="another error message"
}
func Example_core_options_extractor() {
	buf := &bytes.Buffer{}
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700")
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("node_id"),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.InfoWithContext(ctx, ulog.DataMetric,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-extractor"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.SetExtractor("trace_id")
	telemetry.InfoWithContext(ctx, ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-extractor"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.InfoWithContext(ctx, ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-extractor"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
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
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"metric","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-extractor","service":"payments","version":"1.0.0","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users","node_id":"123-abc"}
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-extractor","service":"payments","version":"1.0.0","message":"test","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"trace","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-extractor","service":"payments","version":"1.0.0","name":"test","kind":2,"span_id":"EEE19B7E-C3C1-B100","parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_core_options_format() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-format"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-json"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.SetFormat(ulog.FormatText)
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-format"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-text"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-format","service":"payments","version":"1.0.0","message":"test-json","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// [INFO] type="log" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" namespace="exam-format" service="payments" version="1.0.0" message="test-text" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
}
func Example_core_options_level() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithLevel(ulog.LevelDebug),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Debug(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-level"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-debug"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-level"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-debug"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.SetLevel(ulog.LevelInfo)
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-level"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-info"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Warn(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-level"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-info"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"debug","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-level","service":"payments","version":"1.0.0","message":"test-debug","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-level","service":"payments","version":"1.0.0","message":"test-debug","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-level","service":"payments","version":"1.0.0","message":"test-info","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"warn","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-level","service":"payments","version":"1.0.0","message":"test-info","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_core_options_mode() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeAsync, buf, 1000),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-mode"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-async"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.SetMode(ulog.ModeSync, buf)
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-mode"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-sync"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-mode","service":"payments","version":"1.0.0","message":"test-async","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-mode","service":"payments","version":"1.0.0","message":"test-sync","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_core_options_statsInstance() {
	stats1 := ulog.NewStats()
	stats2 := ulog.NewStats()
	// Alternative: expose both instances as Prometheus endpoints
	// http.Handle("/stats1", ulog.StatsHandler(stats1))
	// http.Handle("/stats2", ulog.StatsHandler(stats2))
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithStatsInstance(stats1),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-statsInstance"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-stats1"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.SetStatsInstance(stats2)
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-statsInstance"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-stats2"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	fmt.Println(stats1.SentTotal())
	fmt.Println(stats2.SentTotal())
	// Output:
	// 1
	// 1
}
func Example_core_options_statsName() {
	reg := ulog.NewStatsRegistry()
	// Alternative: expose the whole registry as one Prometheus endpoint
	// http.Handle("/appStats", ulog.StatsRegistryHandler(reg))
	stats := ulog.NewStats()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithStatsInstance(stats),
		ulog.WithStatsName(reg, "oldName"),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-statsname"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-oldName"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.SetStatsName(reg, "newName")
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-statsname"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-newName"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	fmt.Println(reg.Len())
	statsOld, okOld := reg.Get("oldName")
	fmt.Println(okOld && statsOld == stats)
	statsNew, okNew := reg.Get("newName")
	fmt.Println(okNew && statsNew == stats)
	// Output:
	// 1
	// false
	// true
}
func Example_core_options_theme() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatText),
		ulog.WithMode(ulog.ModeSync, buf),
		ulog.WithTheme(ulog.ThemeDark),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-theme"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-dark"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.SetTheme(ulog.ThemeLight)
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-theme"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-light"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// [INFO] type="log" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" namespace="exam-theme" service="payments" version="1.0.0" message="test-dark" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
	// [INFO] type="log" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" namespace="exam-theme" service="payments" version="1.0.0" message="test-light" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700" span_id="EEE19B7E-C3C1-B100" user_id="019687278c7e800087cbbdba4f634d9f"
}
func Example_core_types_datas() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-types"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Info(ulog.DataMetric,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-types"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Info(ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-types"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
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
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-types","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"info","type":"metric","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-types","service":"payments","version":"1.0.0","name":"http_requests_total","type":"counter","value":42.0,"method":"GET","path":"/api/users"}
	// {"level":"info","type":"trace","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-types","service":"payments","version":"1.0.0","name":"test","kind":2,"trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200}
}
func Example_core_types_fields() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.Bool("bool", true),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Bools("bools", []bool{true, false}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Duration("duration", 5*time.Second),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Durations("durations", []time.Duration{5 * time.Second, 10 * time.Second}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Error(fmt.Errorf("err")),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Errors([]error{fmt.Errorf("err1"), fmt.Errorf("err2")}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Float64("float64", 3.14159),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Floats64("floats64", []float64{1.5, 2.5}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Int("int", 42),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Ints("ints", []int{10, 20}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Int64("int64", 1234567890),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Ints64("ints64", []int64{1234567890, 9876543210}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.String("string", "str"),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Strings("strings", []string{"str1", "str2"}),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Time("time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Times("times", []time.Time{time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600)), time.Date(2025, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))}),
	)
	output := ulog.NormalizeOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","bool":true}
	// {"level":"info","type":"log","bools":[true,false]}
	// {"level":"info","type":"log","duration":"5s"}
	// {"level":"info","type":"log","durations":["5s","10s"]}
	// {"level":"info","type":"log","error":"err"}
	// {"level":"info","type":"log","errors":["err1","err2"]}
	// {"level":"info","type":"log","float64":3.14159}
	// {"level":"info","type":"log","floats64":[1.5,2.5]}
	// {"level":"info","type":"log","int":42}
	// {"level":"info","type":"log","ints":[10,20]}
	// {"level":"info","type":"log","int64":1234567890}
	// {"level":"info","type":"log","ints64":[1234567890,9876543210]}
	// {"level":"info","type":"log","string":"str"}
	// {"level":"info","type":"log","strings":["str1","str2"]}
	// {"level":"info","type":"log","time":"2026-12-25T13:15:00.000000+03:00"}
	// {"level":"info","type":"log","times":["2026-12-25T13:15:00.000000+03:00","2025-12-25T13:15:00.000000+03:00"]}
}
func Example_sinkfile_constructors_newSinkFile() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileMaxAge(30),
		ulog.WithFileMaxBackups(10),
		ulog.WithFileMaxSize(100),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkfile_options_context() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileContext(ctx),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_options_flushInterval() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileFlushInterval(2*time.Second),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_options_maxAge() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileMaxAge(30),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_options_maxBackups() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileMaxBackups(10),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_options_maxSize() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileMaxSize(100),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_options_statsInstance() {
	stats := ulog.NewStats()
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileStatsInstance(stats),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_options_statsName() {
	reg := ulog.NewStatsRegistry()
	stats := ulog.NewStats()
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	if err := os.Remove(endPoint); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileStatsInstance(stats),
		ulog.WithFileStatsName(reg, "logs-sink"),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-file","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_constructors_newSinkHttp() {
	endPoint := os.Getenv("HOST_ENDPOINT")
	if endPoint == "" {
		return
	}
	sinkHttp, errHttp := ulog.NewSinkHttp(endPoint,
		ulog.WithHttpBatch(100, 5*time.Second),
		ulog.WithHttpRetry(1, 100*time.Millisecond),
		ulog.WithHttpTimeout(2*time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkDiscord() {
	webhookURL := os.Getenv("DISCORD_WEBHOOK")
	if webhookURL == "" {
		return
	}
	sinkDiscord, errDiscord := ulog.NewSinkDiscord(webhookURL, "ULOG Test Bot", "", true)
	if errDiscord != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkDiscord),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-discord"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkKafka() {
	endPoint := os.Getenv("KAFKA_ENDPOINT")
	instance := os.Getenv("KAFKA_INSTANCE")
	token := os.Getenv("KAFKA_TOKEN")
	topic := os.Getenv("KAFKA_TOPIC")
	if endPoint == "" || instance == "" || token == "" || topic == "" {
		return
	}
	authorization := ulog.Base64Auth(instance, token)
	sinkKafka, errKafka := ulog.NewSinkKafka(endPoint, topic,
		ulog.WithHttpHeader("Authorization", authorization),
		ulog.WithHttpDisabledBatch(),
	)
	if errKafka != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkKafka),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-kafka"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkLoki() {
	endPoint := os.Getenv("LOKI_ENDPOINT")
	instance := os.Getenv("LOKI_INSTANCE")
	token := os.Getenv("LOKI_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		return
	}
	authorization := ulog.Base64Auth(instance, token)
	sinkLoki, errLoki := ulog.NewSinkLoki(endPoint,
		ulog.WithHttpHeader("Authorization", authorization),
		ulog.WithHttpDisabledBatch(),
	)
	if errLoki != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkLoki),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-loki"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkOTLP() {
	endPoint := os.Getenv("OTLP_GRAFANA_ENDPOINT")
	instance := os.Getenv("OTLP_GRAFANA_INSTANCE")
	token := os.Getenv("OTLP_GRAFANA_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		return
	}
	authorization := ulog.Base64Auth(instance, token)
	sinkOTLP, errOTLP := ulog.NewSinkOTLP(endPoint,
		ulog.WithHttpHeader("Authorization", authorization),
		ulog.WithHttpDisabledBatch(),
	)
	if errOTLP != nil {
		return
	}
	teeSink := ulog.NewTeeSink(sinkOTLP)
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, teeSink),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Error(ulog.DataMetric,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Error(ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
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
	// Output:
}
func Example_sinkhttp_factories_newSinkPrometheus() {
	endPoint := os.Getenv("PROMETHEUS_ENDPOINT")
	instance := os.Getenv("PROMETHEUS_INSTANCE")
	token := os.Getenv("PROMETHEUS_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		return
	}
	authorization := ulog.Base64Auth(instance, token)
	sendMetric := func(fields ...ulog.Field) {
		sinkPrometheus, err := ulog.NewSinkPrometheus(endPoint,
			ulog.WithHttpHeader("Authorization", authorization),
			ulog.WithHttpDisabledBatch(),
		)
		if err != nil {
			return
		}
		telemetry := ulog.NewTelemetry(
			ulog.WithMode(ulog.ModeSync, sinkPrometheus),
			ulog.WithFormat(ulog.FormatJson),
		)
		defer telemetry.Close()
		telemetry.Error(ulog.DataMetric, fields...)
	}
	// Counter
	sendMetric(
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Gauge
	sendMetric(
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "cpu_usage_ratio"),
		ulog.String("type", "gauge"),
		ulog.Float64("value", 0.75),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Histogram
	sendMetric(
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "http_request_duration_seconds"),
		ulog.String("type", "histogram"),
		ulog.Int64("count", 150),
		ulog.Float64("sum", 12.5),
		ulog.Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
		ulog.Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkSlack() {
	webhookURL := os.Getenv("SLACK_WEBHOOK")
	if webhookURL == "" {
		return
	}
	sink, errSlack := ulog.NewSinkSlack(webhookURL, "ULOG Test Bot", "", "", "#alert")
	if errSlack != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sink),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-slack"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkTelegram() {
	webhookURL := os.Getenv("TELEGRAM_WEBHOOK")
	chatID := os.Getenv("TELEGRAM_CHATID")
	if webhookURL == "" || chatID == "" {
		return
	}
	sinkTelegram, errTelegram := ulog.NewSinkTelegram(webhookURL, chatID)
	if errTelegram != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkTelegram),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-telegram"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_factories_newSinkTempo() {
	endPoint := os.Getenv("TEMPO_ENDPOINT")
	instance := os.Getenv("TEMPO_INSTANCE")
	token := os.Getenv("TEMPO_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		return
	}
	authorization := ulog.Base64Auth(instance, token)
	sinkTempo, errTempo := ulog.NewSinkTempo(endPoint,
		ulog.WithHttpHeader("Authorization", authorization),
		ulog.WithHttpDisabledBatch(),
	)
	if errTempo != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkTempo),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-tempo"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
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
	// Output:
}
func Example_sinkhttp_factories_newSinkWeCom() {
	webhookURL := os.Getenv("WECOM_WEBHOOK")
	if webhookURL == "" {
		return
	}
	sinkWeCom, errWeCom := ulog.NewSinkWeCom(webhookURL)
	if errWeCom != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkWeCom),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-wecom"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_options_batch() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpBatch(100, 5*time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_batchBytes() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpBatch(100, 5*time.Second),
		ulog.WithHttpBatchBytes(1024*1024),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_batchMerger() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpBatch(100, 5*time.Second),
		ulog.WithHttpBatchMerger(func(batch [][]byte) ([]byte, error) {
			// Custom merge logic
			return bytes.Join(batch, []byte("\n")), nil
		}),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_circuitBreaker() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpCircuitBreaker(10, 10*time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_context() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpContext(ctx),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_dedupWindow() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpDedupWindow(5*time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_dedupWindowMaxSize() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpDedupWindow(5*time.Second),
		ulog.WithHttpDedupWindowMaxSize(50000),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_disabledBatch() {
	received := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpDisabledBatch(),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		for i := 0; i < 2; i++ {
			select {
			case body := <-received:
				fmt.Println(ulog.NormalizeOutput(body))
			case <-time.After(2 * time.Second):
				fmt.Println("skip: no request received")
				return
			}
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test-retry"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test-retry","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_disabledCircuit() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpDisabledCircuit(),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_disabledKeepAlive() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpDisabledKeepAlive(),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_filterLevel() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpFilterLevel(ulog.LevelError),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_filterType() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpFilterType(ulog.DataLog),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_formatter() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpFormatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
			// Custom formatting logic
			return json.Marshal(fields)
		}),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_gzip() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.Header.Get("Content-Encoding") == "gzip" {
			zr, zerr := gzip.NewReader(bytes.NewReader(body))
			if zerr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			decoded, derr := io.ReadAll(zr)
			if derr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			body = decoded
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpGzip(true),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_header() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpHeader("Authorization", "Bearer token"),
		ulog.WithHttpHeader("X-Custom", "value"),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_method() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpMethod("POST"),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_retry() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpRetry(3, time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_sampleRate() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpSampleRate(100),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_sampleWindow() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpSampleWindow(1*time.Minute),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_statsInstance() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	stats := ulog.NewStats()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpStatsInstance(stats),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_statsName() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	reg := ulog.NewStatsRegistry()
	stats := ulog.NewStats()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpStatsInstance(stats),
		ulog.WithHttpStatsName(reg, "logs-sink"),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkhttp_options_timeout() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkHttp, errHttp := ulog.NewSinkHttp(server.URL,
		ulog.WithHttpTimeout(30*time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-http","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_constructors_newSinkS3() {
	bucket := os.Getenv("S3_SUPABASE_BUCKET")
	endPoint := os.Getenv("S3_SUPABASE_ENDPOINT")
	region := os.Getenv("S3_SUPABASE_REGION")
	accessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
	secretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
	if endPoint == "" || bucket == "" || accessKey == "" || secretKey == "" || region == "" {
		return
	}
	sinkS3, errS3 := ulog.NewSinkS3(endPoint, region, bucket, accessKey, secretKey,
		ulog.WithS3Batch(1, 0),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkS3),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinks3_options_batch() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Batch(100, 5*time.Second),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_batchBytes() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Batch(100, 5*time.Second),
		ulog.WithS3BatchBytes(1024*1024),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_batchMerger() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3("http://"+server.Listener.Addr().String(), "us-east-1", "test-bucket", "AKID", "SECRET",
		ulog.WithS3BatchMerger(func(batch [][]byte) ([]byte, error) {
			// Custom merge logic
			return bytes.Join(batch, []byte("\n")), nil
		}),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, sinkS3),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "refund test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"refund test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_circuitBreaker() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3CircuitBreaker(10, 10*time.Second),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_context() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Context(ctx),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_disabledBatch() {
	received := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3DisabledBatch(),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		for i := 0; i < 2; i++ {
			select {
			case body := <-received:
				fmt.Println(ulog.NormalizeOutput(body))
			case <-time.After(2 * time.Second):
				fmt.Println("skip: no request received")
				return
			}
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "retry test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"retry test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_disabledCircuit() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3DisabledCircuit(),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_disabledKeepAlive() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3DisabledKeepAlive(),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_filterLevel() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3FilterLevel(ulog.LevelError),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_filterType() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3FilterType(ulog.DataLog),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_formatter() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3("http://"+server.Listener.Addr().String(), "us-east-1", "test-bucket", "AKID", "SECRET",
		ulog.WithS3Formatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
			// Custom formatting logic
			return json.Marshal(fields)
		}),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_gzip() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if r.Header.Get("Content-Encoding") == "gzip" {
			zr, zerr := gzip.NewReader(strings.NewReader(string(body)))
			if zerr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			decoded, derr := io.ReadAll(zr)
			if derr != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			body = decoded
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(true),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_header() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(false),
		ulog.WithS3Header("Authorization", "Bearer token"),
		ulog.WithS3Header("X-Custom", "value"),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_pathStyle() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(false),
		ulog.WithS3PathStyle(true),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_prefix() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(false),
		ulog.WithS3Prefix("logs/app"),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}

func Example_sinks3_options_retry() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(false),
		ulog.WithS3Retry(3, time.Second),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_sessionToken() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(false),
		ulog.WithS3SessionToken("test-token"),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_statsInstance() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	stats := ulog.NewStats()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Batch(100, 5*time.Second),
		ulog.WithS3Gzip(false),
		ulog.WithS3StatsInstance(stats),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_statsName() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	reg := ulog.NewStatsRegistry()
	stats := ulog.NewStats()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Batch(100, 5*time.Second),
		ulog.WithS3Gzip(false),
		ulog.WithS3StatsInstance(stats),
		ulog.WithS3StatsName(reg, "logs-sink"),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_options_timeout() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- string(body)
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3Gzip(false),
		ulog.WithS3Timeout(30*time.Second),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(ulog.NormalizeOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("host_id", "exam-host-1"),
		ulog.String("instance_id", "exam-instance-id"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("version", "1.0.0"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","namespace":"exam-s3","service":"payments","version":"1.0.0","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
