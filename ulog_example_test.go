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
	"regexp"
	"strings"
	"time"

	"github.com/mikhaildadaev/ulog/v2"
)

func Example_core_constructors_newTelemetry() {
	buf := &bytes.Buffer{}
	ctx := context.Background()
	ctx = context.WithValue(ctx, "node_id", "123-abc")
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("node_id", "trace_id"),
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithLevel(ulog.LevelDebug),
		ulog.WithMode(ulog.ModeAsync, buf, 1000),
		ulog.WithTheme(ulog.ThemeDark),
	)
	defer telemetry.Close()
	telemetry.InfoWithContext(ctx, ulog.DataLog,
		ulog.String("message", "info text"),
	)
	telemetry.InfoWithContext(ctx, ulog.DataMetric,
		ulog.String("name", "payments"),
		ulog.Float64("value", 99.99),
	)
	telemetry.InfoWithContext(ctx, ulog.DataTrace,
		ulog.String("name", "payment_processing"),
		ulog.Int64("duration", 150),
		ulog.String("span_id", "span-456"),
	)
	telemetry.SetExtractor()
	telemetry.SetFormat(ulog.FormatText)
	telemetry.SetLevel(ulog.LevelDebug)
	telemetry.SetMode(ulog.ModeSync, buf)
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "info text"),
	)
	telemetry.Info(ulog.DataMetric,
		ulog.String("name", "payments"),
		ulog.Float64("value", 99.99),
	)
	telemetry.Info(ulog.DataTrace,
		ulog.String("name", "payment_processing"),
		ulog.Int64("duration", 150),
		ulog.String("span_id", "span-456"),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","message":"info text","node_id":"123-abc","trace_id":"abc-123"}
	// {"level":"info","type":"metric","name":"payments","value":99.99,"node_id":"123-abc","trace_id":"abc-123"}
	// {"level":"info","type":"trace","name":"payment_processing","duration":150,"span_id":"span-456","node_id":"123-abc","trace_id":"abc-123"}
	// [INFO] type="log" message="info text"
	// [INFO] type="metric" name="payments" value=99.99
	// [INFO] type="trace" name="payment_processing" duration=150 span_id="span-456"
}
func Example_core_constructors_newTelemetryLog() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, buf),
		ulog.WithFormat(ulog.FormatText),
	)
	defer telemetry.Close()
	telemetryLog := ulog.NewTelemetryLog(ulog.LevelError, telemetry)
	telemetryLog.Println("this will be logged as ERROR")
	telemetryLog.Printf("user %s failed to login", "john")
	telemetryLog.Println("another error message")
	output := formatOutput(buf.String())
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
	ctx = context.WithValue(ctx, "trace_id", "abc-123")
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("node_id"),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.InfoWithContext(ctx, ulog.DataLog,
		ulog.String("message", "user login"),
	)
	telemetry.InfoWithContext(ctx, ulog.DataMetric,
		ulog.String("name", "logins"),
		ulog.Float64("value", 1.0),
	)
	telemetry.InfoWithContext(ctx, ulog.DataTrace,
		ulog.String("span_id", "def"),
		ulog.String("name", "login"),
		ulog.Int64("duration", 150),
	)
	telemetry.SetExtractor("trace_id")
	telemetry.InfoWithContext(ctx, ulog.DataLog,
		ulog.String("message", "user login"),
	)
	telemetry.InfoWithContext(ctx, ulog.DataMetric,
		ulog.String("name", "logins"),
		ulog.Float64("value", 1.0),
	)
	telemetry.InfoWithContext(ctx, ulog.DataTrace,
		ulog.String("span_id", "def"),
		ulog.String("name", "login"),
		ulog.Int64("duration", 150),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","message":"user login","node_id":"123-abc"}
	// {"level":"info","type":"metric","name":"logins","value":1.0,"node_id":"123-abc"}
	// {"level":"info","type":"trace","span_id":"def","name":"login","duration":150,"node_id":"123-abc"}
	// {"level":"info","type":"log","message":"user login","trace_id":"abc-123"}
	// {"level":"info","type":"metric","name":"logins","value":1.0,"trace_id":"abc-123"}
	// {"level":"info","type":"trace","span_id":"def","name":"login","duration":150,"trace_id":"abc-123"}
}
func Example_core_options_format() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "json message"),
	)
	telemetry.SetFormat(ulog.FormatText)
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "text message"),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","message":"json message"}
	// [INFO] type="log" message="text message"
}
func Example_core_options_level() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithLevel(ulog.LevelDebug),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Debug(ulog.DataLog,
		ulog.String("message", "debug message"),
	)
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "error message"),
	)
	telemetry.SetLevel(ulog.LevelInfo)
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "info message"),
	)
	telemetry.Warn(ulog.DataLog,
		ulog.String("message", "warn message"),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"debug","type":"log","message":"debug message"}
	// {"level":"error","type":"log","message":"error message"}
	// {"level":"info","type":"log","message":"info message"}
	// {"level":"warn","type":"log","message":"warn message"}
}
func Example_core_options_mode() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeAsync, buf, 1000),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "async message"),
	)
	telemetry.SetMode(ulog.ModeSync, buf)
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "sync message"),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","message":"async message"}
	// {"level":"info","type":"log","message":"sync message"}
}
func Example_core_options_statsInstance() {
	// Alternative: expose both instances as Prometheus endpoints
	// http.Handle("/stats1", ulog.StatsHandler(stats1))
	// http.Handle("/stats2", ulog.StatsHandler(stats2))
	stats1 := ulog.NewStats()
	stats2 := ulog.NewStats()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithStatsInstance(stats1),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "first"),
	)
	telemetry.SetStatsInstance(stats2)
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "second"),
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
		ulog.WithStatsName(reg, "oldname"),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "first"),
	)
	telemetry.SetStatsName(reg, "newname")
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "second"),
	)
	fmt.Println(reg.Len())
	statsOld, okOld := reg.Get("oldname")
	fmt.Println(okOld && statsOld == stats)
	statsNew, okNew := reg.Get("newname")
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
		ulog.String("message", "dark message"),
	)
	telemetry.SetTheme(ulog.ThemeLight)
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "light message"),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// [INFO] type="log" message="dark message"
	// [INFO] type="log" message="light message"
}
func Example_core_types_datas() {
	buf := &bytes.Buffer{}
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, buf),
	)
	defer telemetry.Close()
	telemetry.Info(ulog.DataLog,
		ulog.String("message", "user login"),
	)
	telemetry.Info(ulog.DataMetric,
		ulog.String("name", "logins"),
		ulog.Float64("value", 1.0),
	)
	telemetry.Info(ulog.DataTrace,
		ulog.String("span_id", "def"),
		ulog.String("name", "login"),
		ulog.Int64("duration", 150),
	)
	output := formatOutput(buf.String())
	fmt.Println(output)
	// Output:
	// {"level":"info","type":"log","message":"user login"}
	// {"level":"info","type":"metric","name":"logins","value":1.0}
	// {"level":"info","type":"trace","span_id":"def","name":"login","duration":150}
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
		ulog.Time("time", time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC)),
	)
	telemetry.Info(ulog.DataLog,
		ulog.Times("times", []time.Time{time.Date(2026, 4, 22, 12, 0, 0, 0, time.UTC), time.Date(2025, 4, 22, 12, 0, 0, 0, time.UTC)}),
	)
	output := formatOutput(buf.String())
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
	// {"level":"info","type":"log","time":"2026-04-22T12:00:00.000000+00:00"}
	// {"level":"info","type":"log","times":["2026-04-22T12:00:00.000000+00:00","2025-04-22T12:00:00.000000+00:00"]}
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
		return
	}
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_params_flushInterval() {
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
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_params_maxAge() {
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
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_params_maxBackups() {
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
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_params_maxSize() {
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
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_params_statsInstance() {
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
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinkfile_params_statsName() {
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
	defer sinkFile.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkFile, 1000),
	)
	defer func() {
		data, err := os.ReadFile(endPoint)
		if err != nil {
			fmt.Println("skip: cannot read file")
			return
		}
		fmt.Println(formatOutput(string(data)))
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-file"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-file","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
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
		return
	}
	defer sinkHttp.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-http"),
		ulog.String("service", "payments"),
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
	defer sinkDiscord.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkDiscord),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-discord"),
		ulog.String("service", "payments"),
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
	defer sinkKafka.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkKafka),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-kafka"),
		ulog.String("service", "payments"),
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
	defer sinkLoki.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkLoki),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-loki"),
		ulog.String("service", "payments"),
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
	defer sinkOTLP.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkOTLP.Logs),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryMetric := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkOTLP.Metrics),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryMetric.Close()
	telemetryTrace := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkOTLP.Traces),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryTrace.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetryMetric.Error(ulog.DataMetric,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("service", "payments"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	telemetryTrace.Error(ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-otlp"),
		ulog.String("service", "payments"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
		ulog.Duration("duration", 150*time.Millisecond),
		ulog.Time("start_time", time.Now().Add(-5*time.Second)),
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
		defer sinkPrometheus.Close()
		telemetryMetric := ulog.NewTelemetry(
			ulog.WithMode(ulog.ModeSync, sinkPrometheus),
			ulog.WithFormat(ulog.FormatJson),
		)
		defer telemetryMetric.Close()
		telemetryMetric.Error(ulog.DataMetric, fields...)
	}
	// Counter
	sendMetric(
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("service", "payments"),
		ulog.String("name", "http_requests_total"),
		ulog.String("type", "counter"),
		ulog.Float64("value", 42.0),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Gauge
	sendMetric(
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("service", "payments"),
		ulog.String("name", "cpu_usage_ratio"),
		ulog.String("type", "gauge"),
		ulog.Float64("value", 0.75),
		ulog.String("method", "GET"),
		ulog.String("path", "/api/users"),
	)
	// Histogram
	sendMetric(
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-prometheus"),
		ulog.String("service", "payments"),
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
	defer sink.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sink),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-slack"),
		ulog.String("service", "payments"),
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
	defer sinkTelegram.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkTelegram),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-telegram"),
		ulog.String("service", "payments"),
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
	defer sinkTempo.Close()
	telemetryTrace := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkTempo),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryTrace.Close()
	telemetryTrace.Error(ulog.DataTrace,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-tempo"),
		ulog.String("service", "payments"),
		ulog.String("name", "test"),
		ulog.Kind(ulog.KindServer),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("parent_span_id", "AAA19B7E-C3C1-B100"),
		ulog.Duration("duration", 150*time.Millisecond),
		ulog.Time("start_time", time.Now().Add(-5*time.Second)),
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
	defer sinkWeCom.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkWeCom),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-wecom"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinkhttp_params_batch() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_batchBytes() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_batchMerger() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_circuitBreaker() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_dedupWindow() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_dedupWindowMaxSize() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_disabledBatch() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		for i := 0; i < 2; i++ {
			select {
			case body := <-received:
				fmt.Println(formatOutput(body))
			case <-time.After(2 * time.Second):
				fmt.Println("skip: no request received")
				return
			}
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	telemetry.Warn(ulog.DataLog,
		ulog.String("message", "retry exceeded"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
	// {"level":"warn","type":"log","message":"retry exceeded","service":"billing"}
}
func Example_sinkhttp_params_disabledCircuit() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_disabledKeepAlive() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_filterLevel() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_filterType() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_formatter() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_header() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_method() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_retry() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_sampleRate() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_sampleWindow() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_statsInstance() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_statsName() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
}
func Example_sinkhttp_params_timeout() {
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
	defer sinkHttp.Close()
	telemetry := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkHttp, 1000),
	)
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer telemetry.Close()
	telemetry.Error(ulog.DataLog,
		ulog.String("message", "payment failed"),
		ulog.String("service", "billing"),
	)
	// Output:
	// {"level":"error","type":"log","message":"payment failed","service":"billing"}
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
		return
	}
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithMode(ulog.ModeSync, sinkS3),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
}
func Example_sinks3_params_batch() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_batchBytes() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_batchMerger() {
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
	defer server.Close()
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeSync, sinkS3),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "refund test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"refund test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_circuitBreaker() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_disabledBatch() {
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
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer func() {
		for i := 0; i < 2; i++ {
			select {
			case body := <-received:
				fmt.Println(formatOutput(body))
			case <-time.After(2 * time.Second):
				fmt.Println("skip: no request received")
				return
			}
		}
	}()
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "retry test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"retry test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_disabledCircuit() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_disabledKeepAlive() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_filterLevel() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_filterType() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_formatter() {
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
	defer server.Close()
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_gzip() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_pathStyle() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_prefix() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}

func Example_sinks3_params_retry() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_sessionToken() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_statsInstance() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_statsName() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}
func Example_sinks3_params_timeout() {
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
	defer func() {
		select {
		case body := <-received:
			fmt.Println(formatOutput(body))
		case <-time.After(2 * time.Second):
			fmt.Println("skip: no request received")
		}
	}()
	defer sinkS3.Close()
	telemetryLog := ulog.NewTelemetry(
		ulog.WithFormat(ulog.FormatJson),
		ulog.WithMode(ulog.ModeAsync, sinkS3, 1000),
	)
	defer telemetryLog.Close()
	telemetryLog.Error(ulog.DataLog,
		ulog.String("environment", "production"),
		ulog.String("namespace", "exam-s3"),
		ulog.String("service", "payments"),
		ulog.String("message", "test"),
		ulog.String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		ulog.String("span_id", "EEE19B7E-C3C1-B100"),
		ulog.String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	// Output:
	// {"level":"error","type":"log","environment":"production","namespace":"exam-s3","service":"payments","message":"test","trace_id":"5B8EFFF7-9803-8103-D269-B633813FC700","span_id":"EEE19B7E-C3C1-B100","user_id":"019687278c7e800087cbbdba4f634d9f"}
}

// Private functions
func formatOutput(str string) string {
	lines := strings.Split(str, "\n")
	var result []string
	ansiRegex := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	for _, line := range lines {
		if line == "" {
			continue
		}
		line = ansiRegex.ReplaceAllString(line, "")
		if strings.HasPrefix(line, "{") {
			re := regexp.MustCompile(`"(?:timestamp|caller)":"[^"]*",?`)
			line = re.ReplaceAllString(line, "")
			result = append(result, line)
			continue
		}
		bracketStart := strings.Index(line, "[")
		if bracketStart == -1 {
			result = append(result, line)
			continue
		}
		bracketEnd := strings.Index(line[bracketStart:], "]")
		if bracketEnd == -1 {
			result = append(result, line[bracketStart:])
			continue
		}
		level := line[bracketStart : bracketStart+bracketEnd+1]
		remaining := line[bracketStart+bracketEnd+1:]
		goIdx := strings.Index(remaining, ".go:")
		if goIdx != -1 {
			afterGo := remaining[goIdx+4:]
			spaceIdx := strings.Index(afterGo, " ")
			if spaceIdx != -1 {
				remaining = afterGo[spaceIdx+1:]
			} else {
				remaining = afterGo
			}
		} else {
			remaining = strings.TrimSpace(remaining)
		}
		result = append(result, level+" "+remaining)
	}
	output := strings.Join(result, "\n")
	output = strings.ReplaceAll(output, "}{", "}\n{")
	return output
}
