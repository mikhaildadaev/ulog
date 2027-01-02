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
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/mikhaildadaev/ulog/v3"
)

func Example_core_constructors_newTelemetry() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatText),
		ulog.WithLevel(ulog.LevelDebug),
		ulog.WithMode(ulog.ModeAsync, buf, 1000),
		ulog.WithTheme(ulog.ThemeDark),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("message", "test"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telemetry"),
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
	telemetry.SetExtractor("environment", "host_id", "instance_id", "version", "trace_id")
	telemetry.SetFormat(ulog.FormatJson)
	telemetry.SetLevel(ulog.LevelDebug)
	telemetry.SetMode(ulog.ModeSync, buf)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("message", "test"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telemetry"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telemetry"),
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
	// Output:
	// [INFO] type="log" service="exam-service" namespace="exam-telemetry" message="test"
	// [INFO] type="metric" service="exam-service" namespace="exam-telemetry" name="http_requests_total" metric_type="counter" value=42.0 method="GET" path="/api/users"
	// [INFO] type="trace" service="exam-service" namespace="exam-telemetry" name="test" kind=2 parent_span_id="AAA19B7E-C3C1-B100" duration="150ms" start_time="2026-12-25T13:15:00.000000+03:00" status="OK" status_message="everything is fine" links=["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"] http.method="GET" http.url="/api/users" http.status_code=200
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-telemetry","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"metric","service":"exam-service","namespace":"exam-telemetry","name":"http_requests_total","metric_type":"counter","value":42.0,"method":"GET","path":"/api/users","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"trace","service":"exam-service","namespace":"exam-telemetry","name":"test","kind":2,"parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// [ERROR] type="log" message="this will be logged as ERROR"
	// [ERROR] type="log" message="user john failed to login"
	// [ERROR] type="log" message="another error message"
}
func Example_core_options_extractor() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-extractor"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.SetExtractor()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-extractor"),
		ulog.String("message", "test"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-extractor"),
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
	// Output:
	// {"level":"info","type":"metric","service":"exam-service","namespace":"exam-extractor","name":"http_requests_total","metric_type":"counter","value":42.0,"method":"GET","path":"/api/users","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-extractor","message":"test"}
	// {"level":"info","type":"trace","service":"exam-service","namespace":"exam-extractor","name":"test","kind":2,"parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200}
}
func Example_core_options_format() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-format"),
		ulog.String("message", "test-json"),
	)
	telemetry.SetFormat(ulog.FormatText)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-format"),
		ulog.String("message", "test-text"),
	)
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-format","message":"test-json","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// [INFO] type="log" service="exam-service" namespace="exam-format" message="test-text" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" version="1.0.0" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700"
}
func Example_core_options_level() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithLevel(ulog.LevelDebug),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Debug(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-level"),
		ulog.String("message", "test-debug"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-level"),
		ulog.String("message", "test-debug"),
	)
	telemetry.SetLevel(ulog.LevelInfo)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-level"),
		ulog.String("message", "test-info"),
	)
	telemetry.Warn(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-level"),
		ulog.String("message", "test-info"),
	)
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// {"level":"debug","type":"log","service":"exam-service","namespace":"exam-level","message":"test-debug","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-level","message":"test-debug","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-level","message":"test-info","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"warn","type":"log","service":"exam-service","namespace":"exam-level","message":"test-info","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_core_options_mode() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeAsync, buf, 1000),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-mode"),
		ulog.String("message", "test-async"),
	)
	telemetry.SetMode(ulog.ModeSync, buf)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-mode"),
		ulog.String("message", "test-sync"),
	)
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-mode","message":"test-async","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-mode","message":"test-sync","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_core_options_statsInstance() {
	stats1 := ulog.NewStats()
	stats2 := ulog.NewStats()
	// Alternative: expose both instances as Prometheus endpoints
	// http.Handle("/stats1", ulog.StatsHandler(stats1))
	// http.Handle("/stats2", ulog.StatsHandler(stats2))
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithStatsInstance(stats1),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-statsInstance"),
		ulog.String("message", "test-stats1"),
	)
	telemetry.SetStatsInstance(stats2)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-statsInstance"),
		ulog.String("message", "test-stats2"),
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithStatsInstance(stats),
		ulog.WithStatsName(reg, "oldName"),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-statsname"),
		ulog.String("message", "test-oldName"),
	)
	telemetry.SetStatsName(reg, "newName")
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-statsname"),
		ulog.String("message", "test-newName"),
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatText),
		ulog.WithMode(ulog.ModeSync, buf),
		ulog.WithTheme(ulog.ThemeDark),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-theme"),
		ulog.String("message", "test-dark"),
	)
	telemetry.SetTheme(ulog.ThemeLight)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-theme"),
		ulog.String("message", "test-light"),
	)
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// [INFO] type="log" service="exam-service" namespace="exam-theme" message="test-dark" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" version="1.0.0" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700"
	// [INFO] type="log" service="exam-service" namespace="exam-theme" message="test-light" environment="production" host_id="exam-host-1" instance_id="exam-instance-id" version="1.0.0" trace_id="5B8EFFF7-9803-8103-D269-B633813FC700"
}
func Example_core_types_datas() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-types"),
		ulog.String("message", "test"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-types"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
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
	// Output:
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-types","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"metric","service":"exam-service","namespace":"exam-types","name":"http_requests_total","metric_type":"counter","value":42.0,"method":"GET","path":"/api/users","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"trace","service":"exam-service","namespace":"exam-types","name":"test","kind":2,"parent_span_id":"AAA19B7E-C3C1-B100","duration":"150ms","start_time":"2026-12-25T13:15:00.000000+03:00","status":"OK","status_message":"everything is fine","links":["5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101"],"http.method":"GET","http.url":"/api/users","http.status_code":200,"environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_core_types_fields() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Bool("bool", true),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Bools("bools", []bool{true, false}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Duration("duration", 5*time.Second),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Durations("durations", []time.Duration{5 * time.Second, 10 * time.Second}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Error(fmt.Errorf("err")),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Errors([]error{fmt.Errorf("err1"), fmt.Errorf("err2")}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Float64("float64", 3.14159),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Floats64("floats64", []float64{1.5, 2.5}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Int("int", 42),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Ints("ints", []int{10, 20}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Int64("int64", 1234567890),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Ints64("ints64", []int64{1234567890, 9876543210}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.String("string", "str"),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Strings("strings", []string{"str1", "str2"}),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Time("time", time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))),
	)
	telemetry.InfoWithoutContext(ulog.DataLog,
		ulog.Times("times", []time.Time{time.Date(2026, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600)), time.Date(2025, 12, 25, 13, 15, 0, 0, time.FixedZone("MSK", 3*3600))}),
	)
	fmt.Println(ulog.NormalizeOutput(buf.String()))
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
func Example_sink_constructors_newTeeSink() {
	fileEndpoint := os.Getenv("PATH_ENDPOINT")
	if fileEndpoint == "" {
		fileEndpoint = "tmp/teesink-constructor/exam.log"
		if err := os.MkdirAll(filepath.Dir(fileEndpoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(fileEndpoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(fileEndpoint,
		ulog.WithFileMaxAge(30),
		ulog.WithFileMaxBackups(10),
		ulog.WithFileMaxSize(100),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	httpEndpoint := os.Getenv("HOST_ENDPOINT")
	if httpEndpoint == "" {
		return
	}
	sinkHTTP, errHTTP := ulog.NewSinkHttp(httpEndpoint,
		ulog.WithHttpBatch(100, 5*time.Second),
	)
	if errHTTP != nil {
		fmt.Println("skip:", errHTTP)
		return
	}
	s3Bucket := os.Getenv("S3_SUPABASE_BUCKET")
	s3Endpoint := os.Getenv("S3_SUPABASE_ENDPOINT")
	s3Region := os.Getenv("S3_SUPABASE_REGION")
	s3AccessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
	s3SecretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
	if s3Endpoint == "" || s3Region == "" || s3Bucket == "" || s3AccessKey == "" || s3SecretKey == "" {
		return
	}
	sinkS3, errS3 := ulog.NewSinkS3(s3Endpoint, s3Region, s3Bucket, s3AccessKey, s3SecretKey,
		ulog.WithS3Batch(100, 5*time.Second),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	tee := ulog.NewTeeSink(sinkFile, sinkHTTP, sinkS3)
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, tee, 1000),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-tee"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_factories_newSinkDiscord() {
	webhookURL := os.Getenv("DISCORD_WEBHOOK")
	if webhookURL == "" {
		return
	}
	sinkDiscord, errDiscord := ulog.NewSinkDiscord(webhookURL, "ULOG Test Bot", "", true)
	if errDiscord != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkDiscord),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-discord"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_factories_newSinkKafka() {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkKafka),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-kafka"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_factories_newSinkLoki() {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkLoki),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-loki"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_factories_newSinkOTLP() {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
		ulog.WithMode(ulog.ModeSync, teeSink),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-otlp"),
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
	// Output:
}
func Example_sink_factories_newSinkPrometheus() {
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
			ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
			ulog.WithMode(ulog.ModeSync, sinkPrometheus),
			ulog.WithFormat(ulog.FormatJson),
		)
		defer telemetry.Close()
		telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric, fields...)
	}
	sendMetric(
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	sendMetric(
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("name", "cpu_usage_ratio"),
		ulog.String("metric_type", "gauge"),
		ulog.Float64("value", 0.75),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	sendMetric(
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("name", "http_request_duration_seconds"),
		ulog.String("metric_type", "histogram"),
		ulog.Int64("count", 150),
		ulog.Float64("sum", 12.5),
		ulog.Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
		ulog.Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Output:
}
func Example_sink_factories_newSinkS3_allCSV() {
	bucket := os.Getenv("S3_SUPABASE_BUCKET")
	endPoint := os.Getenv("S3_SUPABASE_ENDPOINT")
	region := os.Getenv("S3_SUPABASE_REGION")
	accessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
	secretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
	if endPoint == "" || bucket == "" || accessKey == "" || secretKey == "" || region == "" {
		return
	}
	sinkS3, errS3 := ulog.NewSinkS3(endPoint, region, bucket, accessKey, secretKey,
		ulog.WithS3BatchMerger(func(batch [][]byte) ([]byte, error) {
			parts := make([][]byte, len(batch))
			for i, item := range batch {
				parts[i] = bytes.TrimRight(item, "\n")
			}
			return bytes.Join(parts, []byte("\n")), nil
		}),
		ulog.WithS3FileExtension("csv"),
		ulog.WithS3FilterLevel(ulog.LevelError),
		ulog.WithS3Formatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
			escape := func(s string) string {
				if !strings.ContainsAny(s, ",\"\n\r") {
					return s
				}
				return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
			}
			var b strings.Builder
			for i, field := range fields {
				if i > 0 {
					b.WriteString(",")
				}
				b.WriteString(escape(field.Key()))
				b.WriteString(",")
				b.WriteString(escape(fmt.Sprintf("%v", field.Value())))
			}
			b.WriteString("\n")
			return []byte(b.String()), nil
		}),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkS3),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-otlp"),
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
	// Output:
}
func Example_sink_factories_newSinkSlack() {
	webhookURL := os.Getenv("SLACK_WEBHOOK")
	if webhookURL == "" {
		return
	}
	sink, errSlack := ulog.NewSinkSlack(webhookURL, "ULOG Test Bot", "", "", "#alert")
	if errSlack != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sink),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-slack"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_factories_newSinkTelegram() {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkTelegram),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-telegram"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_factories_newSinkTempo() {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "span_id", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkTempo),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataTrace,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-tempo"),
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
	// Output:
}
func Example_sink_factories_newSinkWeCom() {
	webhookURL := os.Getenv("WECOM_WEBHOOK")
	if webhookURL == "" {
		return
	}
	sinkWeCom, errWeCom := ulog.NewSinkWeCom(webhookURL)
	if errWeCom != nil {
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkWeCom),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-wecom"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sink_methods_add() {
	buf1 := &bytes.Buffer{}
	buf2 := &bytes.Buffer{}
	tee := ulog.NewTeeSink(buf1)
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, tee),
	)
	defer telemetry.Close()
	tee.Add(buf2)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-teeadd"),
		ulog.String("message", "test"),
	)
	fmt.Println(ulog.NormalizeOutput(buf1.String()))
	fmt.Println(ulog.NormalizeOutput(buf2.String()))
	// Output:
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teeadd","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teeadd","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sink_methods_close() {
	buf := &bytes.Buffer{}
	tee := ulog.NewTeeSink(buf)
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, tee),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-teeclose"),
		ulog.String("message", "test"),
	)
	fmt.Println(telemetry.Close())
	fmt.Println(tee.Close())
	fmt.Println(tee.Close())
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// <nil>
	// <nil>
	// <nil>
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teeclose","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sink_methods_flush() {
	buf := &bytes.Buffer{}
	tee := ulog.NewTeeSink(buf)
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, tee),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-teeflush"),
		ulog.String("message", "test"),
	)
	fmt.Println(tee.Flush())
	fmt.Println(ulog.NormalizeOutput(buf.String()))
	// Output:
	// <nil>
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teeflush","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sink_methods_len() {
	buf1 := &bytes.Buffer{}
	buf2 := &bytes.Buffer{}
	buf3 := &bytes.Buffer{}
	tee := ulog.NewTeeSink(buf1, buf2)
	fmt.Println(tee.Len())
	tee.Add(buf3)
	fmt.Println(tee.Len())
	// Output:
	// 2
	// 3
}
func Example_sink_methods_remove() {
	buf1 := &bytes.Buffer{}
	buf2 := &bytes.Buffer{}
	tee := ulog.NewTeeSink(buf1, buf2)
	if err := tee.Remove(0); err != nil {
		fmt.Println("skip:", err)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, tee),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-teeremove"),
		ulog.String("message", "test"),
	)
	fmt.Println(tee.Remove(5))
	fmt.Println(ulog.NormalizeOutput(buf2.String()))
	// Output:
	// ulog: TeeSink index out of range: 5
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teeremove","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sink_methods_replace() {
	buf1 := &bytes.Buffer{}
	buf2 := &bytes.Buffer{}
	tee := ulog.NewTeeSink(buf1)
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, tee),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-teereplace"),
		ulog.String("message", "test-before"),
	)
	if err := tee.Replace(0, buf2); err != nil {
		fmt.Println("skip:", err)
		return
	}
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-teereplace"),
		ulog.String("message", "test-after"),
	)
	fmt.Println(ulog.NormalizeOutput(buf1.String()))
	fmt.Println(ulog.NormalizeOutput(buf2.String()))
	// Output:
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teereplace","message":"test-before","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"info","type":"log","service":"exam-service","namespace":"exam-teereplace","message":"test-after","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_constructors_newSinkFile() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-constructor/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
}
func Example_sinkfile_options_context() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-context/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_filterLevel() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-filterlevel/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileFilterLevel(ulog.LevelError),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "filtered"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_filterType() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-filtertype/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "logs", "exam-logs.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileFilterType(ulog.DataLog),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_formatter() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-formatter/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		fmt.Println("skip:", err)
		return
	}
	sinkFile, errFile := ulog.NewSinkFile(endPoint,
		ulog.WithFileFormatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
			// Custom formatting logic
			var b strings.Builder
			for i, field := range fields {
				if i > 0 {
					b.WriteString(" ")
				}
				b.WriteString("(")
				b.WriteString(field.Key())
				b.WriteString("=")
				b.WriteString(fmt.Sprintf("%v", field.Value()))
				b.WriteString(")")
			}
			b.WriteString("\n")
			return []byte(b.String()), nil
		}),
	)
	if errFile != nil {
		fmt.Println("skip:", errFile)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// (service=exam-service) (namespace=exam-file) (message=test) (environment=production) (host_id=exam-host-1) (instance_id=exam-instance-id) (version=1.0.0) (trace_id=5B8EFFF7-9803-8103-D269-B633813FC700)
}
func Example_sinkfile_options_flushInterval() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-flushinterval/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_maxAge() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-maxage/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_maxBackups() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-maxbackups/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_maxSize() {
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-maxsize/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_statsInstance() {
	stats := ulog.NewStats()
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-statsinstance/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinkfile_options_statsName() {
	reg := ulog.NewStatsRegistry()
	stats := ulog.NewStats()
	endPoint := os.Getenv("PATH_ENDPOINT")
	if endPoint == "" {
		endPoint = "tmp/sinkfile-statsname/exam.log"
		if err := os.MkdirAll(filepath.Dir(endPoint), 0o755); err != nil {
			return
		}
	}
	filePath := filepath.Join(filepath.Dir(endPoint), "all", "exam-all.log")
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(ulog.NormalizeOutput(string(data)))
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-file"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-file","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithHttpBatch(5, 5*time.Second),
		ulog.WithHttpBatchMerger(func(batch [][]byte) ([]byte, error) {
			// Custom merge logic
			parts := make([][]byte, len(batch))
			for i, item := range batch {
				parts[i] = bytes.TrimRight(item, "\n")
			}
			return bytes.Join(parts, []byte(",")), nil
		}),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test-repeat"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"},{"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test-repeat","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithHttpCircuitBreaker(10, 60*time.Second),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test-retry"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test-retry","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "filtered"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
			var b strings.Builder
			for i, field := range fields {
				if i > 0 {
					b.WriteString(" ")
				}
				b.WriteString("(")
				b.WriteString(field.Key())
				b.WriteString("=")
				b.WriteString(fmt.Sprintf("%v", field.Value()))
				b.WriteString(")")
			}
			b.WriteString("\n")
			return []byte(b.String()), nil
		}),
	)
	if errHttp != nil {
		fmt.Println("skip:", errHttp)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// (service=exam-service) (namespace=exam-http) (message=test) (environment=production) (host_id=exam-host-1) (instance_id=exam-instance-id) (version=1.0.0) (trace_id=5B8EFFF7-9803-8103-D269-B633813FC700)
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-http"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-http","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinks3_constructors_newSinkS3() {
	bucket := os.Getenv("S3_SUPABASE_BUCKET")
	endPoint := os.Getenv("S3_SUPABASE_ENDPOINT")
	region := os.Getenv("S3_SUPABASE_REGION")
	accessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
	secretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
	if endPoint == "" || region == "" || bucket == "" || accessKey == "" || secretKey == "" {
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeSync, sinkS3),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithS3Batch(5, 5*time.Second),
		ulog.WithS3BatchMerger(func(batch [][]byte) ([]byte, error) {
			// Custom merge logic
			parts := make([][]byte, len(batch))
			for i, item := range batch {
				parts[i] = bytes.TrimRight(item, "\n")
			}
			return bytes.Join(parts, []byte(",")), nil
		}),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test-repeat"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"},{"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test-repeat","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithS3CircuitBreaker(2, 60*time.Second),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinks3_options_dedupWindow() {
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
		ulog.WithS3DedupWindow(5*time.Second),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinks3_options_dedupWindowMaxSize() {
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
		ulog.WithS3DedupWindow(5*time.Second),
		ulog.WithS3DedupWindowMaxSize(50000),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "retry test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"retry test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinks3_options_fileExtension() {
	type request struct {
		body string
		path string
	}
	received := make(chan request, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		received <- request{body: string(body), path: r.URL.Path}
	}))
	defer server.Close()
	sinkS3, errS3 := ulog.NewSinkS3(server.URL, "us-east-1", "test-bucket", "test-access", "test-secret",
		ulog.WithS3BatchMerger(func(batch [][]byte) ([]byte, error) {
			parts := make([][]byte, len(batch))
			for i, item := range batch {
				parts[i] = bytes.TrimRight(item, "\n")
			}
			return bytes.Join(parts, []byte("\n")), nil
		}),
		ulog.WithS3FileExtension("csv"),
		ulog.WithS3FilterLevel(ulog.LevelError),
		ulog.WithS3Formatter(func(attributes ulog.WriteAttributes, fields []ulog.Field) ([]byte, error) {
			escape := func(s string) string {
				if !strings.ContainsAny(s, ",\"\n\r") {
					return s
				}
				return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
			}
			var b strings.Builder
			for i, field := range fields {
				if i > 0 {
					b.WriteString(",")
				}
				b.WriteString(escape(field.Key()))
				b.WriteString(",")
				b.WriteString(escape(fmt.Sprintf("%v", field.Value())))
			}
			b.WriteString("\n")
			return []byte(b.String()), nil
		}),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		select {
		case req := <-received:
			fmt.Println(ulog.NormalizeOutput(req.body))
			fmt.Println("file extension:", path.Ext(req.path))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// service,exam-service,namespace,exam-s3,message,test,environment,production,host_id,exam-host-1,instance_id,exam-instance-id,version,1.0.0,trace_id,5B8EFFF7-9803-8103-D269-B633813FC700
	// file extension: .csv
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	telemetry.Info(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "filtered"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	telemetry.Error(ulog.DefaultExamContext, ulog.DataMetric,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("name", "http_requests_total"),
		ulog.String("metric_type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
			var b strings.Builder
			for i, field := range fields {
				if i > 0 {
					b.WriteString(" ")
				}
				b.WriteString("(")
				b.WriteString(field.Key())
				b.WriteString("=")
				b.WriteString(fmt.Sprintf("%v", field.Value()))
				b.WriteString(")")
			}
			b.WriteString("\n")
			return []byte(b.String()), nil
		}),
		ulog.WithS3Gzip(false),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// (service=exam-service) (namespace=exam-s3) (message=test) (environment=production) (host_id=exam-host-1) (instance_id=exam-instance-id) (version=1.0.0) (trace_id=5B8EFFF7-9803-8103-D269-B633813FC700)
}
func Example_sinks3_options_gzip() {
	received := make(chan string, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinks3_options_sampleRate() {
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
		ulog.WithS3SampleRate(100),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
func Example_sinks3_options_sampleWindow() {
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
		ulog.WithS3SampleWindow(1*time.Minute),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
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
		ulog.WithS3Timeout(15*time.Second),
	)
	if errS3 != nil {
		fmt.Println("skip:", errS3)
		return
	}
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("environment", "host_id", "instance_id", "version", "trace_id"),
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
	telemetry.Error(ulog.DefaultExamContext, ulog.DataLog,
		ulog.String("service", "exam-service"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("message", "test"),
	)
	// Output:
	// {"level":"error","type":"log","service":"exam-service","namespace":"exam-s3","message":"test","environment":"production","host_id":"exam-host-1","instance_id":"exam-instance-id","version":"1.0.0","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700"}
}
