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
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	loadEnv(".env")
	os.Exit(m.Run())
}
func Test_Telemetry(t *testing.T) {
	buf := &bytes.Buffer{}
	telemetry := NewTelemetry(
		WithFormat(FormatText),
		WithMode(ModeSync, buf),
	)
	defer telemetry.Close()
	if telemetry == nil {
		t.Fatal("NewTelemetry returned nil")
	}
	telemetry.Info(DataLog, String("message", "test info text"))
	if !strings.Contains(buf.String(), "test info text") {
		t.Errorf("Expected 'test info text', got %q", buf.String())
	}
}
func Test_Telemetry_Caller(t *testing.T) {
	buf := &bytes.Buffer{}
	telemetry := NewTelemetry(
		WithLevel(LevelDebug),
		WithFormat(FormatJson),
		WithMode(ModeSync, buf),
	)
	defer telemetry.Close()
	line := 0
	_, _, line, _ = runtime.Caller(0)
	telemetry.Debug(DataLog, String("msg", "test"))
	output := buf.String()
	expected := fmt.Sprintf(`"caller":"ulog_test.go:%d"`, line+1)
	if !strings.Contains(output, expected) {
		t.Errorf("expected %s, got %s", expected, output)
	}
}
func Test_Telemetry_Close(t *testing.T) {
	t.Run("Async", func(t *testing.T) {
		buf := &bytes.Buffer{}
		telemetry := NewTelemetry(WithMode(ModeAsync, buf, 100))
		telemetry.Info(DataLog, String("message", "test info text"))
		err := telemetry.Close()
		if err != nil {
			t.Errorf("Close() returned error: %v", err)
		}
		output := buf.String()
		if !strings.Contains(output, "test info text") {
			t.Error("Message not written after Close")
		}
	})
	t.Run("Sync", func(t *testing.T) {
		buf := &bytes.Buffer{}
		telemetry := NewTelemetry(WithMode(ModeSync, buf))
		telemetry.Info(DataLog, String("message", "test info text"))
		err := telemetry.Close()
		if err != nil {
			t.Errorf("Close() returned error: %v", err)
		}
		if buf.Len() == 0 {
			t.Error("Logger stopped working after Close in sync mode")
		}
	})
}
func Test_Telemetry_GetTime(t *testing.T) {
	var buf1 bytes.Buffer
	getTime(&buf1, time.Date(2026, 1, 15, 12, 0, 0, 0, time.FixedZone("CET", 3600)))
	var buf2 bytes.Buffer
	getTime(&buf2, time.Date(2026, 1, 15, 12, 0, 1, 0, time.FixedZone("CEST", 7200)))
	if !strings.Contains(buf1.String(), "+01:00") {
		t.Errorf("first call: expected +01:00, got %s", buf1.String())
	}
	if !strings.Contains(buf2.String(), "+02:00") {
		t.Errorf("second call: expected +02:00 (TZ changed), got %s", buf2.String())
	}
}
func Test_Telemetry_Extractor(t *testing.T) {
	tests := []struct {
		name      string
		keys      []string
		context   context.Context
		want      map[string]string
		shouldAdd bool
	}{
		{
			name:      "NullContext",
			keys:      []string{"test_empty"},
			context:   context.Background(),
			want:      map[string]string{},
			shouldAdd: false,
		},
		{
			name:      "NullKeys",
			keys:      nil,
			context:   context.WithValue(context.Background(), "trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
			want:      map[string]string{},
			shouldAdd: false,
		},
		{
			name:      "Bool",
			keys:      []string{"test_bool"},
			context:   context.WithValue(context.Background(), "test_bool", true),
			want:      map[string]string{"test_bool": "true"},
			shouldAdd: true,
		},
		{
			name:      "Duration",
			keys:      []string{"test_duration"},
			context:   context.WithValue(context.Background(), "test_duration", 5*time.Second),
			want:      map[string]string{"test_duration": "5s"},
			shouldAdd: true,
		},
		{
			name:      "Float64",
			keys:      []string{"test_float64"},
			context:   context.WithValue(context.Background(), "test_float64", 3.14159),
			want:      map[string]string{"test_float64": "3.14159"},
			shouldAdd: true,
		},
		{
			name:      "Int",
			keys:      []string{"test_int"},
			context:   context.WithValue(context.Background(), "test_int", int(12345)),
			want:      map[string]string{"test_int": "12345"},
			shouldAdd: true,
		},
		{
			name:      "Int64",
			keys:      []string{"test_int64"},
			context:   context.WithValue(context.Background(), "test_int64", int64(12345)),
			want:      map[string]string{"test_int64": "12345"},
			shouldAdd: true,
		},
		{
			name:      "String",
			keys:      []string{"test_string"},
			context:   context.WithValue(context.Background(), "test_string", "abc-123"),
			want:      map[string]string{"test_string": "abc-123"},
			shouldAdd: true,
		},
		{
			name:      "Time",
			keys:      []string{"test_time"},
			context:   context.WithValue(context.Background(), "test_time", time.Date(2026, 4, 10, 12, 0, 0, 0, time.UTC)),
			want:      map[string]string{"test_time": "2026-04-10T12:00:00.000000+00:00"},
			shouldAdd: true,
		},
		{
			name:      "Multiple",
			keys:      []string{"text", "user_id"},
			context:   context.WithValue(context.WithValue(context.Background(), "text", "test"), "user_id", int64(12345)),
			want:      map[string]string{"text": "test", "user_id": "12345"},
			shouldAdd: true,
		},
	}
	for _, elem := range tests {
		t.Run("WithExtractor/"+elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry(
				WithExtractor(elem.keys...),
				WithFormat(FormatJson),
				WithMode(ModeSync, buf),
			)
			defer telemetry.Close()
			telemetry.InfoWithContext(elem.context, DataLog, String("message", "test info text"))
			output := buf.String()
			checkExtractor(t, elem, output)
		})
		t.Run("SetExtractor/"+elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry()
			defer telemetry.Close()
			telemetry.SetExtractor(elem.keys...)
			telemetry.SetFormat(FormatJson)
			telemetry.SetMode(ModeSync, buf)
			telemetry.InfoWithContext(elem.context, DataLog, String("message", "test info text"))
			output := buf.String()
			checkExtractor(t, elem, output)
		})
	}
}
func Test_Telemetry_Field(t *testing.T) {
	t.Run("Bool", func(t *testing.T) {
		val := bool(true)
		field := Bool("test", val)
		checkFieldBool(t, field, val)
	})
	t.Run("Bools", func(t *testing.T) {
		vals := []bool{true, false}
		field := Bools("test", vals)
		checkFieldBools(t, field, vals)
	})
	t.Run("Duration", func(t *testing.T) {
		val := time.Duration(5 * time.Second)
		field := Duration("test", val)
		checkFieldDuration(t, field, val)
	})
	t.Run("Durations", func(t *testing.T) {
		vals := []time.Duration{1 * time.Second, 2 * time.Second}
		field := Durations("test", vals)
		checkFieldDurations(t, field, vals)
	})
	t.Run("Error", func(t *testing.T) {
		val := error(errors.New("err"))
		field := Error(val)
		checkFieldError(t, field, val)
	})
	t.Run("Errors", func(t *testing.T) {
		vals := []error{errors.New("err1"), errors.New("err2")}
		field := Errors(vals)
		checkFieldErrors(t, field, vals)
	})
	t.Run("Float64", func(t *testing.T) {
		val := float64(3.14159)
		field := Float64("test", val)
		checkFieldFloat64(t, field, val)
	})
	t.Run("Floats64", func(t *testing.T) {
		vals := []float64{1.1, 2.2}
		field := Floats64("test", vals)
		checkFieldFloats64(t, field, vals)
	})
	t.Run("Int", func(t *testing.T) {
		val := int(42)
		field := Int("test", val)
		checkFieldInt(t, field, val)
	})
	t.Run("Ints", func(t *testing.T) {
		vals := []int{1, 2}
		field := Ints("test", vals)
		checkFieldInts(t, field, vals)
	})
	t.Run("Int64", func(t *testing.T) {
		val := int64(1 << 62)
		field := Int64("test", val)
		checkFieldInt64(t, field, val)
	})
	t.Run("Ints64", func(t *testing.T) {
		vals := []int64{1, 2}
		field := Ints64("test", vals)
		checkFieldInts64(t, field, vals)
	})
	t.Run("String", func(t *testing.T) {
		val := string("John")
		field := String("test", val)
		checkFieldString(t, field, val)
	})
	t.Run("Strings", func(t *testing.T) {
		vals := []string{"a", "b"}
		field := Strings("test", vals)
		checkFieldStrings(t, field, vals)
	})
	t.Run("Time", func(t *testing.T) {
		val := time.Time(time.Now())
		field := Time("test", val)
		checkFieldTime(t, field, val)
	})
	t.Run("Times", func(t *testing.T) {
		vals := []time.Time{time.Now(), time.Now().Add(time.Hour)}
		field := Times("test", vals)
		checkFieldTimes(t, field, vals)
	})
}
func Test_Telemetry_Format(t *testing.T) {
	array := []struct {
		name   string
		format TypeFormat
		expect string
	}{
		{"Json", FormatJson, `"message":"test info text"`},
		{"Text", FormatText, `message="test info text"`},
	}
	for _, elem := range array {
		t.Run("WithFormat/"+elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry(
				WithFormat(elem.format),
				WithMode(ModeSync, buf, 0),
			)
			defer telemetry.Close()
			telemetry.Info(DataLog, String("message", "test info text"))
			output := buf.String()
			if !strings.Contains(output, elem.expect) {
				t.Errorf("Expected output to contain %q, got %q", elem.expect, output)
			}
		})
		t.Run("SetFormat/"+elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry()
			defer telemetry.Close()
			telemetry.SetFormat(elem.format)
			telemetry.SetMode(ModeSync, buf, 0)
			telemetry.Info(DataLog, String("message", "test info text"))
			output := buf.String()
			if !strings.Contains(output, elem.expect) {
				t.Errorf("Expected output to contain %q, got %q", elem.expect, output)
			}
		})
	}
}
func Test_Telemetry_Level(t *testing.T) {
	array := []struct {
		name         string
		level        TypeLevel
		functionTest func(Telemetry)
		responseBool bool
	}{
		{"Debug->Debug", LevelDebug, testDebug, true},
		{"Debug->Info", LevelDebug, testInfo, true},
		{"Debug->Warn", LevelDebug, testWarn, true},
		{"Debug->Error", LevelDebug, testError, true},
		{"Debug->Fatal", LevelDebug, testFatal, true},
		{"Error->Debug", LevelError, testDebug, false},
		{"Error->Info", LevelError, testInfo, false},
		{"Error->Warn", LevelError, testWarn, false},
		{"Error->Error", LevelError, testError, true},
		{"Error->Fatal", LevelError, testFatal, true},
		{"Fatal->Debug", LevelFatal, testDebug, false},
		{"Fatal->Info", LevelFatal, testInfo, false},
		{"Fatal->Warn", LevelFatal, testWarn, false},
		{"Fatal->Error", LevelFatal, testError, false},
		{"Fatal->Fatal", LevelFatal, testFatal, true},
		{"Info->Debug", LevelInfo, testDebug, false},
		{"Info->Info", LevelInfo, testInfo, true},
		{"Info->Warn", LevelInfo, testWarn, true},
		{"Info->Error", LevelInfo, testError, true},
		{"Info->Fatal", LevelInfo, testFatal, true},
		{"Warn->Debug", LevelWarn, testDebug, false},
		{"Warn->Info", LevelWarn, testInfo, false},
		{"Warn->Warn", LevelWarn, testWarn, true},
		{"Warn->Error", LevelWarn, testError, true},
		{"Warn->Fatal", LevelWarn, testFatal, true},
	}
	for _, elem := range array {
		t.Run("WithLevel/"+elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry(
				WithLevel(elem.level),
				WithMode(ModeSync, buf, 0),
			)
			defer telemetry.Close()
			elem.functionTest(telemetry)
			if elem.responseBool && buf.Len() == 0 {
				t.Error("Expected log to be written, but got nothing")
			}
			if !elem.responseBool && buf.Len() > 0 {
				t.Error("Expected no log, but got output")
			}
		})
		t.Run("SetLevel/"+elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry()
			telemetry.SetLevel(elem.level)
			telemetry.SetMode(ModeSync, buf, 0)
			elem.functionTest(telemetry)
			if elem.responseBool && buf.Len() == 0 {
				t.Error("Expected log to be written, but got nothing")
			}
			if !elem.responseBool && buf.Len() > 0 {
				t.Error("Expected no log, but got output")
			}
		})
	}
}
func Test_Telemetry_Method(t *testing.T) {
	array := []struct {
		name         string
		functionTest func(Telemetry)
		level        TypeLevel
		responseBool bool
	}{
		{"Debug", testDebug, LevelDebug, true},
		{"DebugWithContext", testDebugWithContext, LevelDebug, true},
		{"Error", testError, LevelError, true},
		{"ErrorWithContext", testErrorWithContext, LevelError, true},
		{"Fatal", testFatal, LevelFatal, true},
		{"FatalWithContext", testFatalWithContext, LevelFatal, true},
		{"Info", testInfo, LevelInfo, true},
		{"InfoWithContext", testInfoWithContext, LevelInfo, true},
		{"Warn", testWarn, LevelWarn, true},
		{"WarnWithContext", testWarnWithContext, LevelWarn, true},
	}
	for _, elem := range array {
		t.Run(elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry(
				WithMode(ModeSync, buf),
				WithLevel(elem.level),
			)
			defer telemetry.Close()
			elem.functionTest(telemetry)
			output := buf.String()
			if elem.responseBool && !strings.Contains(output, "message") {
				t.Errorf("Expected message not found in output: %q", output)
			}
		})
	}
}
func Test_Telemetry_StatsInstance(t *testing.T) {
	cases := []struct {
		name    string
		prepare func(t *testing.T) (telemetry Telemetry, action func(Telemetry), verify func(*testing.T, Telemetry), cleanup func())
	}{
		{
			name: "SetStatsInstance/nil is no-op",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				sta := NewStats()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsInstance(sta),
					WithStatsName(reg, "core"),
				)
				action := func(telemetry Telemetry) {
					telemetry.SetStatsInstance(nil)
				}
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := reg.Get("core")
					if !ok || got != sta {
						t.Errorf("registry.Get(core) = %p, want original stats %p (ok = %v)", got, sta, ok)
					}
				}
				return telemetry, action, verify, nil
			},
		},
		{
			name: "SetStatsInstance/replaces under current name, nil is no-op",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				sta1 := NewStats()
				sta2 := NewStats()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsInstance(sta1),
					WithStatsName(reg, "core"),
				)
				action := func(telemetry Telemetry) {
					telemetry.SetStatsInstance(sta2)
				}
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := reg.Get("core")
					if !ok || got != sta2 {
						t.Errorf("registry.Get(core) = %p, want new stats %p (ok = %v)", got, sta2, ok)
					}
				}
				return telemetry, action, verify, nil
			},
		},
		{
			name: "SetStatsName/empty name unregisters",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsName(reg, "a"),
				)
				action := func(telemetry Telemetry) {
					telemetry.SetStatsName(reg, "")
				}
				verify := func(t *testing.T, telemetry Telemetry) {
					if reg.Len() != 0 {
						t.Errorf("registry.Len = %d, want 0", reg.Len())
					}
				}
				return telemetry, action, verify, nil
			},
		},
		{
			name: "SetStatsName/rename unregisters old name",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				sta := NewStats()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsInstance(sta),
					WithStatsName(reg, "a"),
				)
				action := func(telemetry Telemetry) {
					telemetry.SetStatsName(reg, "b")
				}
				verify := func(t *testing.T, telemetry Telemetry) {
					if _, ok := reg.Get("a"); ok {
						t.Error("old name 'a' still registered")
					}
					got, ok := reg.Get("b")
					if !ok || got != sta {
						t.Errorf("registry.Get(b) = %p, want %p (ok = %v)", got, sta, ok)
					}
				}
				return telemetry, action, verify, nil
			},
		},
		{
			name: "SetStatsName/switch registry unregisters old registry",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				regA := NewStatsRegistry()
				regB := NewStatsRegistry()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsName(regA, "x"),
				)
				action := func(telemetry Telemetry) {
					telemetry.SetStatsName(regB, "y")
				}
				verify := func(t *testing.T, telemetry Telemetry) {
					if regA.Len() != 0 {
						t.Errorf("regA.Len = %d, want 0", regA.Len())
					}
					if _, ok := regB.Get("y"); !ok {
						t.Error("regB missing 'y'")
					}
				}
				return telemetry, action, verify, nil
			},
		},
		{
			name: "WithStatsInstance/nil is no-op",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsInstance(nil),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					universal, ok := telemetry.(*universalTelemetry)
					if !ok {
						t.Fatal("NewTelemetry must return *universalTelemetry")
					}
					if universal.stats != DefaultStats() {
						t.Errorf("stats = %p, want DefaultStats() %p", universal.stats, DefaultStats())
					}
				}
				return telemetry, nil, verify, nil
			},
		},
		{
			name: "WithStatsInstance/propagates to asyncWriter regardless of option order",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				sta := NewStats()
				telemetry := NewTelemetry(
					WithMode(ModeAsync, DefaultWriterNull),
					WithStatsInstance(sta),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					universal, ok := telemetry.(*universalTelemetry)
					if !ok {
						t.Fatal("NewTelemetry must return *universalTelemetry")
					}
					asyncWriter, ok := universal.writer.(*asyncWriter)
					if !ok {
						t.Fatal("writer must be *asyncWriter in ModeAsync")
					}
					if asyncWriter.stats != sta {
						t.Errorf("asyncWriter.stats = %p, want %p", asyncWriter.stats, sta)
					}
				}
				return telemetry, nil, verify, nil
			},
		},
		{
			name: "WithStatsName/after WithStatsInstance",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				sta := NewStats()
				telemetry := NewTelemetry(
					WithStatsInstance(sta),
					WithStatsName(reg, "core"),
					WithMode(ModeSync, DefaultWriterNull),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := reg.Get("core")
					if !ok || got != sta {
						t.Errorf("registry.Get(core) = %p, want %p (ok = %v)", got, sta, ok)
					}
				}
				return telemetry, nil, verify, nil
			},
		},
		{
			name: "WithStatsName/before WithStatsInstance",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				sta := NewStats()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsName(reg, "core"),
					WithStatsInstance(sta),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := reg.Get("core")
					if !ok || got != sta {
						t.Errorf("registry.Get(core) = %p, want %p (ok = %v)", got, sta, ok)
					}
				}
				return telemetry, nil, verify, nil
			},
		},
		{
			name: "WithStatsName/empty name does not register",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsName(reg, ""),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					if reg.Len() != 0 {
						t.Errorf("registry.Len = %d, want 0", reg.Len())
					}
				}
				return telemetry, nil, verify, nil
			},
		},
		{
			name: "WithStatsName/nil registry and no WithStatsInstance registers default pair",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				name := "ulog_test_pair_" + strconv.FormatInt(time.Now().UnixNano(), 10)
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsName(nil, name),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := DefaultStatsRegistry().Get(name)
					if !ok || got != DefaultStats() {
						t.Errorf("DefaultStatsRegistry().Get(%s) = %p, want DefaultStats() %p (ok = %v)", name, got, DefaultStats(), ok)
					}
				}
				cleanup := func() {
					DefaultStatsRegistry().Unregister(name)
				}
				return telemetry, nil, verify, cleanup
			},
		},
		{
			name: "WithStatsName/nil registry falls back to default registry",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				sta := NewStats()
				name := "ulog_test_global_" + strconv.FormatInt(time.Now().UnixNano(), 10)
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsInstance(sta),
					WithStatsName(nil, name),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := DefaultStatsRegistry().Get(name)
					if !ok || got != sta {
						t.Errorf("DefaultStatsRegistry().Get(%s) = %p, want %p (ok = %v)", name, got, sta, ok)
					}
				}
				cleanup := func() {
					DefaultStatsRegistry().Unregister(name)
				}
				return telemetry, nil, verify, cleanup
			},
		},
		{
			name: "WithStatsName/without WithStatsInstance registers default stats",
			prepare: func(t *testing.T) (Telemetry, func(Telemetry), func(*testing.T, Telemetry), func()) {
				reg := NewStatsRegistry()
				telemetry := NewTelemetry(
					WithMode(ModeSync, DefaultWriterNull),
					WithStatsName(reg, "core"),
				)
				verify := func(t *testing.T, telemetry Telemetry) {
					got, ok := reg.Get("core")
					if !ok || got != DefaultStats() {
						t.Errorf("registry.Get(core) = %p, want DefaultStats() %p (ok = %v)", got, DefaultStats(), ok)
					}
				}
				return telemetry, nil, verify, nil
			},
		},
	}
	for _, elem := range cases {
		t.Run(elem.name, func(t *testing.T) {
			telemetry, action, verify, cleanup := elem.prepare(t)
			defer telemetry.Close()
			if cleanup != nil {
				defer cleanup()
			}
			if action != nil {
				action(telemetry)
			}
			verify(t, telemetry)
		})
	}
}
func Test_Telemetry_Mode(t *testing.T) {
	t.Run("WithMode/Async", func(t *testing.T) {
		writerBuf := &bytes.Buffer{}
		telemetry := NewTelemetry(
			WithMode(ModeAsync, writerBuf, 1000),
		)
		telemetry.Info(DataLog, String("message", "test info text"))
		telemetry.Close()
		if writerBuf.Len() == 0 {
			t.Error("Async mode: expected output, got nothing")
		}
		if !strings.Contains(writerBuf.String(), "test info text") {
			t.Error("Async mode: expected message not found")
		}
	})
	t.Run("SetMode/Async", func(t *testing.T) {
		writerBuf := &bytes.Buffer{}
		telemetry := NewTelemetry()
		telemetry.SetMode(ModeAsync, writerBuf, 1000)
		telemetry.Info(DataLog, String("message", "test info text"))
		telemetry.Close()
		if writerBuf.Len() == 0 {
			t.Error("Async mode: expected output, got nothing")
		}
		if !strings.Contains(writerBuf.String(), "test info text") {
			t.Error("Async mode: expected message not found")
		}
	})
	t.Run("WithMode/Sync", func(t *testing.T) {
		writerBuf := &bytes.Buffer{}
		telemetry := NewTelemetry(
			WithMode(ModeSync, writerBuf),
		)
		telemetry.Info(DataLog, String("message", "test info text"))
		telemetry.Close()
		if writerBuf.Len() == 0 {
			t.Error("Sync mode: expected output, got nothing")
		}
		if !strings.Contains(writerBuf.String(), "test info text") {
			t.Error("Sync mode: expected message not found")
		}
	})
	t.Run("SetMode/Sync", func(t *testing.T) {
		writerBuf := &bytes.Buffer{}
		telemetry := NewTelemetry()
		telemetry.SetMode(ModeSync, writerBuf)
		telemetry.Info(DataLog, String("message", "test info text"))
		telemetry.Close()
		if writerBuf.Len() == 0 {
			t.Error("Sync mode: expected output, got nothing")
		}
		if !strings.Contains(writerBuf.String(), "test info text") {
			t.Error("Sync mode: expected message not found")
		}
	})
}
func Test_Telemetry_Theme(t *testing.T) {
	array := []struct {
		name        string
		theme       TypeTheme
		callerColor string
		dataColor   string
		prefixDebug string
		prefixError string
		prefixFatal string
		prefixInfo  string
		prefixWarn  string
		reset       string
	}{
		{
			name:        "Dark",
			theme:       ThemeDark,
			callerColor: colorDarkBlue,
			dataColor:   colorDarkWhite,
			prefixDebug: colorDarkCyan + "[DEBUG]",
			prefixError: colorDarkRed + "[ERROR]",
			prefixFatal: colorDarkPurple + "[FATAL]",
			prefixInfo:  colorDarkGreen + "[INFO]",
			prefixWarn:  colorDarkYellow + "[WARN]",
			reset:       colorReset,
		},
		{
			name:        "Light",
			theme:       ThemeLight,
			callerColor: colorLightBlue,
			dataColor:   colorLightBlack,
			prefixDebug: colorLightCyan + "[DEBUG]",
			prefixError: colorLightRed + "[ERROR]",
			prefixFatal: colorLightPurple + "[FATAL]",
			prefixInfo:  colorLightGreen + "[INFO]",
			prefixWarn:  colorLightYellow + "[WARN]",
			reset:       colorReset,
		},
	}
	for _, elem := range array {
		t.Run("WithTheme/"+elem.name, func(t *testing.T) {
			testLevel := func(level string, functionTest func(Telemetry), expectedPrefix string) {
				buf := &bytes.Buffer{}
				telemetry := NewTelemetry(
					WithFormat(FormatText),
					WithLevel(LevelDebug),
					WithMode(ModeSync, buf),
					WithTheme(elem.theme),
				)
				defer telemetry.Close()
				functionTest(telemetry)
				output := buf.String()
				checkTheme(t, level, expectedPrefix, elem, output)
			}
			testLevel("Debug", testDebug, elem.prefixDebug)
			testLevel("Error", testError, elem.prefixError)
			testLevel("Fatal", testFatal, elem.prefixFatal)
			testLevel("Info", testInfo, elem.prefixInfo)
			testLevel("Warn", testWarn, elem.prefixWarn)
		})
		t.Run("SetTheme/"+elem.name, func(t *testing.T) {
			testLevel := func(level string, functionTest func(Telemetry), expectedPrefix string) {
				buf := &bytes.Buffer{}
				telemetry := NewTelemetry()
				defer telemetry.Close()
				telemetry.SetFormat(FormatText)
				telemetry.SetLevel(LevelDebug)
				telemetry.SetMode(ModeSync, buf)
				telemetry.SetTheme(elem.theme)
				functionTest(telemetry)
				output := buf.String()
				checkTheme(t, level, expectedPrefix, elem, output)
			}
			testLevel("Debug", testDebug, elem.prefixDebug)
			testLevel("Error", testError, elem.prefixError)
			testLevel("Fatal", testFatal, elem.prefixFatal)
			testLevel("Info", testInfo, elem.prefixInfo)
			testLevel("Warn", testWarn, elem.prefixWarn)
		})
	}
}
func Test_TelemetryLog(t *testing.T) {
	buf := &bytes.Buffer{}
	telemetry := NewTelemetry(
		WithFormat(FormatText),
		WithMode(ModeSync, buf),
	)
	defer telemetry.Close()
	telemetryLog := NewTelemetryLog(LevelInfo, telemetry)
	telemetryLog.Print("test text")
	if !strings.Contains(buf.String(), "test text") {
		t.Errorf("Expected 'test text', got %q", buf.String())
	}
}
func Test_TelemetryLog_Ignore(t *testing.T) {
	array := []struct {
		name     string
		message  string
		expected bool
	}{
		{"EOF", "read: EOF", true},
		{"TLS handshake", "TLS handshake error", true},
		{"Connection refused", "dial: connection refused", true},
		{"Timeout", "i/o timeout", true},
		{"Broken pipe", "broken pipe", true},
		{"Empty", "", true},
		{"Normal message", "user logged in", false},
	}
	for _, elem := range array {
		t.Run(elem.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			telemetry := NewTelemetry(
				WithFormat(FormatText),
				WithMode(ModeSync, buf),
			)
			defer telemetry.Close()
			telemetryLog := NewTelemetryLog(LevelError, telemetry)
			telemetryLog.Print(elem.message)
			output := buf.String()
			if elem.expected {
				if output != "" {
					t.Errorf("Expected log to be ignored, but got output: %q", output)
				}
			} else {
				if output == "" {
					t.Error("Expected log to be written, but got nothing")
				}
				if !strings.Contains(output, elem.message) {
					t.Errorf("Expected message %q not found in output: %q", elem.message, output)
				}
			}
		})
	}
}
func Test_Sink(t *testing.T) {
	buf1 := &bytes.Buffer{}
	buf2 := &bytes.Buffer{}
	buf3 := &bytes.Buffer{}
	buf4 := &bytes.Buffer{}
	data := `{"message":"test"}`
	fields := []Field{
		String("message", "test"),
	}
	tee := NewTeeSink(buf1, buf2)
	if tee.Len() != 2 {
		t.Errorf("Len() = %d, want 2", tee.Len())
	}
	tee.Write([]byte(data))
	if buf1.String() != data {
		t.Errorf("buf1: expected %q, got %q", data, buf1.String())
	}
	if buf2.String() != data {
		t.Errorf("buf2: expected %q, got %q", data, buf2.String())
	}
	buf1.Reset()
	buf2.Reset()
	tee.Add(buf3)
	if tee.Len() != 3 {
		t.Errorf("After Add, Len() = %d, want 3", tee.Len())
	}
	tee.Remove(1)
	if tee.Len() != 2 {
		t.Errorf("After Remove, Len() = %d, want 2", tee.Len())
	}
	tee.Replace(0, buf4)
	if tee.Len() != 2 {
		t.Errorf("After Replace, Len() = %d, want 2", tee.Len())
	}
	attributes := WriteAttributes{
		typeData:   DataLog,
		typeFormat: FormatJson,
		typeLevel:  LevelInfo,
	}
	tee.WriteWithAttributes(attributes, fields)
	if buf3.String() == "" {
		t.Error("buf3: expected content, got empty")
	}
	if buf4.String() == "" {
		t.Error("buf4: expected content, got empty")
	}
	err := tee.Close()
	if err != nil {
		t.Errorf("Close() returned error: %v", err)
	}
}
func Test_Sink_AsyncWriterCopiesInput(t *testing.T) {
	buf := &bytes.Buffer{}
	w := newAsyncWriter(buf, 10, nil)
	payload := []byte("original message\n")
	w.Write(payload)
	for i := range payload {
		payload[i] = 'X'
	}
	if closer, ok := w.writer.(interface{ Close() error }); ok {
		closer.Close()
	}
	w.shutdown()
	if strings.Contains(buf.String(), "XXXXXXXXXXXXXXX") {
		t.Errorf("asyncWriter.Write does not copy input slice: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "original message") {
		t.Errorf("message lost: %s", buf.String())
	}
}
func Test_Sink_MixedWriters(t *testing.T) {
	var (
		mutex        sync.Mutex
		httpRequests int
		httpBody     []byte
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		mutex.Lock()
		httpRequests++
		httpBody = body
		mutex.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpDisabledCircuit(),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	var buf bytes.Buffer
	tee := NewTeeSink(sinkHttp, &buf)
	defer tee.Close()
	attributes := WriteAttributes{
		typeData:   DataLog,
		typeFormat: FormatJson,
		typeLevel:  LevelInfo,
	}
	fields := []Field{
		String("message", "test"),
		Int("count", 42),
	}
	n, err := tee.WriteWithAttributes(attributes, fields)
	if err != nil {
		t.Fatalf("WriteWithAttributes failed: %v", err)
	}
	if n == 0 {
		t.Error("expected non-zero bytes written")
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mutex.Lock()
		count := httpRequests
		mutex.Unlock()
		if count >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mutex.Lock()
	reqCount := httpRequests
	capturedBody := httpBody
	mutex.Unlock()
	if reqCount != 1 {
		t.Errorf("SinkWriter: expected 1 HTTP request, got %d", reqCount)
	}
	var httpJSON map[string]any
	if err := json.Unmarshal(capturedBody, &httpJSON); err != nil {
		t.Errorf("SinkWriter: invalid JSON: %v", err)
	}
	if httpJSON["message"] != "test" {
		t.Errorf("SinkWriter: expected message 'test', got %v", httpJSON["message"])
	}
	if httpJSON["count"] != float64(42) {
		t.Errorf("SinkWriter: expected count 42, got %v", httpJSON["count"])
	}
	output := buf.String()
	if output == "" {
		t.Fatal("io.Writer: expected content, got empty")
	}
	var bufJSON map[string]any
	if err := json.Unmarshal([]byte(output), &bufJSON); err != nil {
		t.Errorf("io.Writer: invalid JSON: %v", err)
	}
	if bufJSON["message"] != "test" {
		t.Errorf("io.Writer: expected message 'test', got %v", bufJSON["message"])
	}
	if bufJSON["count"] != float64(42) {
		t.Errorf("io.Writer: expected count 42, got %v", bufJSON["count"])
	}
	if bufJSON["type"] != "log" {
		t.Errorf("io.Writer: expected type 'log', got %v", bufJSON["type"])
	}
	if bufJSON["level"] != "info" {
		t.Errorf("io.Writer: expected level 'info', got %v", bufJSON["level"])
	}
}
func Test_Sink_Stress_TimeConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			buf := &bytes.Buffer{}
			for j := 0; j < 1000; j++ {
				buf.Reset()
				getTime(buf, time.Now())
			}
		}()
	}
	wg.Wait()
}
func Test_SinkDiscord(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		var data DiscordData
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Errorf("failed to decode JSON: %v", err)
		}
		if data.UserName != "ULOG Test Bot" {
			t.Errorf("expected username 'ULOG Test Bot', got '%s'", data.UserName)
		}
		if data.Content != "test" {
			t.Errorf("expected content 'test', got '%s'", data.Content)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	sinkDiscord, errDiscord := NewSinkDiscord(server.URL, "ULOG Test Bot", "", true)
	if errDiscord != nil {
		t.Fatalf("NewSinkDiscord: %v", errDiscord)
	}
	fields := []Field{
		String("environment", "production"),
		String("message", "test"),
	}
	_, err := sinkDiscord.WriteWithAttributes(
		WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		},
		fields,
	)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	sinkDiscord.Close()
}
func Test_SinkDiscord_Cloud(t *testing.T) {
	webhookURL := os.Getenv("DISCORD_WEBHOOK")
	if webhookURL == "" {
		t.Skip("DISCORD_WEBHOOK not set — skipping integration test")
	}
	sinkiscord, errDiscord := NewSinkDiscord(webhookURL, "ULOG Test Bot", "", true)
	if errDiscord != nil {
		t.Fatalf("NewSinkDiscord: %v", errDiscord)
	}
	defer sinkiscord.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, sinkiscord),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataLog,
		String("environment", "production"),
		String("message", "test"),
	)
}
func Test_SinkKafka(t *testing.T) {
	t.Run("all_invalid_keys_leave_empty_key", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var records struct {
				Records []KafkaData `json:"records"`
			}
			json.NewDecoder(r.Body).Decode(&records)
			if len(records.Records) != 1 {
				t.Fatal("expected 1 record")
			}
			if records.Records[0].Key != "" {
				t.Errorf("key = %q, want empty: invalid key must not be written raw", records.Records[0].Key)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkKafka, errKafka := NewSinkKafka(server.URL, "test-topic")
		if errKafka != nil {
			t.Fatalf("NewSinkKafka: %v", errKafka)
		}
		fields := []Field{
			String("trace_id", "bad"),
			String("span_id", "also-bad"),
		}
		_, err := sinkKafka.WriteWithAttributes(
			WriteAttributes{
				typeLevel: LevelError,
				typeData:  DataLog,
			},
			fields,
		)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		sinkKafka.Close()
	})
	t.Run("batch_byte_drop", func(t *testing.T) {
		var received atomic.Int64
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			received.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkKafka, errKafka := NewSinkKafka(server.URL, "test-topic")
		if errKafka != nil {
			t.Fatalf("NewSinkKafka: %v", errKafka)
		}
		for i := 0; i < 100; i++ {
			_, err := sinkKafka.WriteWithAttributes(
				WriteAttributes{
					typeLevel: LevelInfo,
					typeData:  DataLog,
				},
				[]Field{String("message", "x")},
			)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		}
		time.Sleep(100 * time.Millisecond)
		if got := received.Load(); got < 1 {
			t.Error("expected flushed batch on count (100 light records), got none")
		}
		big := strings.Repeat("x", 900*1024)
		_, err := sinkKafka.WriteWithAttributes(
			WriteAttributes{
				typeLevel: LevelInfo,
				typeData:  DataLog,
			},
			[]Field{String("message", big)},
		)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
		if got := received.Load(); got != 1 {
			t.Errorf("expected 1 batch (count-flush), got %d: 900KB record must be dropped before send, not 413-retry", got)
		}
		sinkKafka.Close()
	})
	t.Run("happy_path", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Errorf("expected POST, got %s", r.Method)
			}
			if r.Header.Get("Content-Type") != "application/vnd.kafka.json.v2+json" {
				t.Errorf("expected Content-Type 'application/vnd.kafka.json.v2+json', got '%s'", r.Header.Get("Content-Type"))
			}
			var records struct {
				Records []KafkaData `json:"records"`
			}
			json.NewDecoder(r.Body).Decode(&records)
			if len(records.Records) != 1 {
				t.Fatal("expected 1 record")
			}
			record := records.Records[0]
			var value map[string]interface{}
			json.Unmarshal(record.Value, &value)
			expectedFields := map[string]interface{}{
				"service":  "test-service",
				"message":  "test",
				"trace_id": "5b8efff798038103d269b633813fc700",
				"node_id":  "node-01",
				"count":    float64(42),
				"duration": "5s",
				"_level":   "ERROR",
				"_type":    "LOG",
			}
			for key, want := range expectedFields {
				if got := value[key]; got != want {
					t.Errorf("%s: expected '%v', got '%v'", key, want, got)
				}
			}
			if record.Key != "5b8efff798038103d269b633813fc700" {
				t.Errorf("key: expected '5b8efff798038103d269b633813fc700', got '%s'", record.Key)
			}
			if _, ok := value["_timestamp"]; !ok {
				t.Error("_timestamp missing")
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkKafka, errKafka := NewSinkKafka(server.URL, "test-topic")
		if errKafka != nil {
			t.Fatalf("NewSinkKafka: %v", errKafka)
		}
		fields := []Field{
			String("service", "test-service"),
			String("message", "test"),
			String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
			String("node_id", "node-01"),
			Int("count", 42),
			Duration("duration", 5*time.Second),
		}
		_, err := sinkKafka.WriteWithAttributes(
			WriteAttributes{
				typeLevel: LevelError,
				typeData:  DataLog,
			},
			fields,
		)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		sinkKafka.Close()
	})
	t.Run("invalid_trace_occupies_slot", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var records struct {
				Records []KafkaData `json:"records"`
			}
			json.NewDecoder(r.Body).Decode(&records)
			if len(records.Records) != 1 {
				t.Fatal("expected 1 record")
			}
			if records.Records[0].Key != "" {
				t.Errorf("key = %q, want empty: invalid trace_id must occupy slot, not yield to node_id/span_id", records.Records[0].Key)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkKafka, errKafka := NewSinkKafka(server.URL, "test-topic")
		if errKafka != nil {
			t.Fatalf("NewSinkKafka: %v", errKafka)
		}
		fields := []Field{
			String("trace_id", "not-a-trace-id"),
			String("span_id", "0000000000000002"),
			String("node_id", "node-01"),
		}
		_, err := sinkKafka.WriteWithAttributes(
			WriteAttributes{
				typeLevel: LevelError,
				typeData:  DataLog,
			},
			fields,
		)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		sinkKafka.Close()
	})
	t.Run("merge_rejects_oversized_part", func(t *testing.T) {
		big := strings.Repeat("x", 900*1024)
		valueJSON, err := json.Marshal(big)
		if err != nil {
			t.Fatalf("marshal value: %v", err)
		}
		part, err := json.Marshal(KafkaBatch{
			Records: []KafkaData{{Value: json.RawMessage(valueJSON)}},
		})
		if err != nil {
			t.Fatalf("marshal part: %v", err)
		}
		_, err = mergeKafkaBatch([][]byte{part})
		if err != nil {
			t.Errorf("mergeKafkaBatch must not drop by size (drop lives in flush, not merger); got err: %v", err)
		}
	})
}
func Test_SinkKafka_Cloud(t *testing.T) {
	endPoint := os.Getenv("KAFKA_ENDPOINT")
	instance := os.Getenv("KAFKA_INSTANCE")
	token := os.Getenv("KAFKA_TOKEN")
	topic := os.Getenv("KAFKA_TOPIC")
	if endPoint == "" || instance == "" || token == "" || topic == "" {
		t.Skip("KAFKA_ENDPOINT, KAFKA_INSTANCE, KAFKA_TOKEN and KAFKA_TOPIC not set — skipping integration test")
	}
	authorization := Base64Auth(instance, token)
	sinkKafka, errKafka := NewSinkKafka(endPoint, topic,
		WithHttpDisabledBatch(),
		WithHttpHeader("Authorization", authorization),
		WithHttpTimeout(10*time.Second),
	)
	if errKafka != nil {
		t.Fatalf("NewSinkKafka: %v", errKafka)
	}
	defer sinkKafka.Close()
	telemetry := NewTelemetry(
		WithFormat(FormatJson),
		WithMode(ModeSync, sinkKafka),
	)
	defer telemetry.Close()
	telemetry.Info(DataLog,
		String("service", "test-service"),
		String("message", "test"),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("node_id", "node-01"),
		Int("count", 42),
		Duration("duration", 5*time.Second),
	)
}
func Test_SinkLoki(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer wg.Done()
		if r.Method != http.MethodPost {
			t.Errorf("wrong method: %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/x-protobuf" {
			t.Errorf("wrong Content-Type: %s", r.Header.Get("Content-Type"))
		}
		rawBody, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read body: %v", err)
			return
		}
		writeBody(t, rawBody)
		rls, err := protobufAll(rawBody, 1)
		if err != nil || len(rls) != 1 {
			t.Fatalf("expected 1 ResourceLogs, got %d (err: %v)", len(rls), err)
		}
		rl := rls[0]
		resource, _, err := protobufFirst(rl, 1)
		if err != nil {
			t.Fatalf("resource not found: %v", err)
		}
		resAttrs, err := protobufAll(resource, 1)
		if err != nil || len(resAttrs) != 3 {
			t.Fatalf("expected 3 resource attributes, got %d (err: %v)", len(resAttrs), err)
		}
		expectedResourceAttrs := map[string]string{
			"deployment.environment.name": "production",
			"service.name":                "test-service",
			"service.namespace":           "payments",
		}
		foundResourceAttrs := make(map[string]string, len(resAttrs))
		for _, a := range resAttrs {
			k, v, err := protobufKeyValue(a)
			if err != nil {
				t.Fatalf("resource attribute: %v", err)
			}
			foundResourceAttrs[k] = v
		}
		for key, want := range expectedResourceAttrs {
			if got, ok := foundResourceAttrs[key]; !ok {
				t.Errorf("resource attribute %q not found", key)
			} else if got != want {
				t.Errorf("resource attribute %q: expected %q, got %q", key, want, got)
			}
		}
		sls, err := protobufAll(rl, 2)
		if err != nil || len(sls) != 1 {
			t.Fatalf("expected 1 ScopeLogs, got %d (err: %v)", len(sls), err)
		}
		lrs, err := protobufAll(sls[0], 2)
		if err != nil || len(lrs) != 1 {
			t.Fatalf("expected 1 LogRecord, got %d (err: %v)", len(lrs), err)
		}
		lr := lrs[0]
		bodyRaw, _, err := protobufFirst(lr, 5)
		if err != nil {
			t.Fatalf("body not found: %v", err)
		}
		bodyVal, _, err := protobufFirst(bodyRaw, 1)
		if err != nil {
			t.Fatalf("body.string_value not found: %v", err)
		}
		if string(bodyVal) != "test" {
			t.Errorf("wrong message: %q", bodyVal)
		}
		sevNumP, _, err := protobufFirst(lr, 2)
		if err != nil {
			t.Fatalf("severity_number not found: %v", err)
		}
		if protobufVarintVal(sevNumP) != 17 {
			t.Errorf("wrong severity number: %d, want 17 (ERROR)", protobufVarintVal(sevNumP))
		}
		sevTextP, _, err := protobufFirst(lr, 3)
		if err != nil {
			t.Fatalf("severity_text not found: %v", err)
		}
		if string(sevTextP) != "ERROR" {
			t.Errorf("wrong severity text: %s", sevTextP)
		}
		traceRaw, _, err := protobufFirst(lr, 9)
		if err != nil {
			t.Fatalf("trace_id not found: %v", err)
		}
		if got := hex.EncodeToString(traceRaw); got != "5b8efff798038103d269b633813fc700" {
			t.Errorf("wrong trace_id: %s", got)
		}
		spanRaw, _, err := protobufFirst(lr, 10)
		if err != nil {
			t.Fatalf("span_id not found: %v", err)
		}
		if got := hex.EncodeToString(spanRaw); got != "eee19b7ec3c1b100" {
			t.Errorf("wrong span_id: %s", got)
		}
		timeP, _, err := protobufFirst(lr, 1)
		if err != nil || protobufUint64(timeP) == 0 {
			t.Error("timeUnixNano is empty or missing")
		}
		obsP, _, err := protobufFirst(lr, 11)
		if err != nil || protobufUint64(obsP) == 0 {
			t.Error("observedTimeUnixNano is empty or missing")
		}
		flagsP, _, err := protobufFirst(lr, 8)
		if err != nil {
			t.Fatalf("flags not found: %v", err)
		}
		if protobufUint32(flagsP) != uint32(traceFlagsSampled) {
			t.Errorf("wrong flags: %d, want %d (sampled)", protobufUint32(flagsP), uint32(traceFlagsSampled))
		}
		recAttrs, err := protobufAll(lr, 6)
		if err != nil {
			t.Fatalf("record attributes: %v", err)
		}
		foundUserID := false
		for _, a := range recAttrs {
			k, v, err := protobufKeyValue(a)
			if err != nil {
				t.Fatalf("record attribute: %v", err)
			}
			switch k {
			case "service", "namespace", "environment":
				t.Errorf("resource attribute %q should NOT be in LogRecord.Attributes", k)
			case "message":
				t.Error("message should NOT be in LogRecord.Attributes (it's top-level body)")
			case "trace_id", "span_id":
				t.Errorf("%s should NOT be in LogRecord.Attributes (it's top-level)", k)
			case "flags":
				t.Error("flags should NOT be in LogRecord.Attributes (it's top-level)")
			}
			if k == "user_id" && v == "019687278c7e800087cbbdba4f634d9f" {
				foundUserID = true
			}
		}
		if !foundUserID {
			t.Error("user_id attribute not found")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkLoki, errLoki := NewSinkLoki(server.URL,
		WithHttpDisabledBatch(),
	)
	if errLoki != nil {
		t.Fatalf("NewSinkLoki: %v", errLoki)
	}
	defer sinkLoki.Close()
	fields := []Field{
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("message", "test"),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	}
	_, err := sinkLoki.WriteWithAttributes(
		WriteAttributes{
			typeData:  DataLog,
			typeLevel: LevelError,
		},
		fields,
	)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	wg.Wait()
}
func Test_SinkLoki_Cloud(t *testing.T) {
	endPoint := os.Getenv("LOKI_ENDPOINT")
	instance := os.Getenv("LOKI_INSTANCE")
	token := os.Getenv("LOKI_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		t.Skip("LOKI_ENDPOINT, LOKI_INSTANCE or LOKI_TOKEN not set — skipping integration test")
	}
	authorization := Base64Auth(instance, token)
	sinkLoki, errLoki := NewSinkLoki(endPoint,
		WithHttpHeader("Authorization", authorization),
		WithHttpDisabledBatch(),
	)
	if errLoki != nil {
		t.Fatalf("NewSinkLoki: %v", errLoki)
	}
	defer sinkLoki.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, sinkLoki),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataLog,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("message", "test"),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
}
func Test_SinkOTLP(t *testing.T) {
	var mu sync.Mutex
	payloads := make(map[string][][]byte)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read body: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		mu.Lock()
		payloads[r.URL.Path] = append(payloads[r.URL.Path], body)
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkOTLP, errOTLP := NewSinkOTLP(server.URL,
		WithHttpDisabledBatch(),
	)
	if errOTLP != nil {
		t.Fatalf("NewSinkOTLP: %v", errOTLP)
	}
	defer sinkOTLP.Close()
	telemetryLogs := NewTelemetry(
		WithMode(ModeSync, sinkOTLP.Logs),
		WithFormat(FormatJson),
	)
	defer telemetryLogs.Close()
	telemetryMetrics := NewTelemetry(
		WithMode(ModeSync, sinkOTLP.Metrics),
		WithFormat(FormatJson),
	)
	defer telemetryMetrics.Close()
	telemetryTraces := NewTelemetry(
		WithMode(ModeSync, sinkOTLP.Traces),
		WithFormat(FormatJson),
	)
	defer telemetryTraces.Close()
	telemetryLogs.Error(DataLog,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("message", "test"),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetryMetrics.Error(DataMetric,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "http_requests_total"),
		String("type", "counter"),
		Float64("value", 42.0),
		String("method", "GET"),
		String("path", "/api/users"),
	)
	telemetryMetrics.Error(DataMetric,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "cpu_usage"),
		String("type", "gauge"),
		Float64("value", 0.75),
		String("method", "GET"),
		String("path", "/api/users"),
	)
	telemetryMetrics.Error(DataMetric,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "http_request_duration_seconds"),
		String("type", "histogram"),
		Int64("count", 150),
		Float64("sum", 12.5),
		Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
		Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
		String("method", "GET"),
		String("path", "/api/users"),
	)
	telemetryTraces.Error(DataTrace,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "test"),
		Kind(KindServer),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("parent_span_id", "AAA19B7E-C3C1-B100"),
		Duration("duration", 150*time.Millisecond),
		Time("start_time", time.Now().Add(-5*time.Second)),
		String("status", "OK"),
		String("status_message", "everything is fine"),
		Strings("links", []string{
			"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
		}),
		String("http.method", "GET"),
		String("http.url", "/api/users"),
		Int("http.status_code", 200),
	)
	mu.Lock()
	defer mu.Unlock()
	for _, path := range []string{"/logs", "/metrics", "/traces"} {
		if _, ok := payloads[path]; !ok {
			t.Errorf("no payload received on %s", path)
		}
	}
	if raw, ok := payloads["/logs"]; ok {
		rls, err := protobufAll(raw[0], 1)
		if err != nil || len(rls) != 1 {
			t.Fatalf("expected 1 ResourceLogs, got %d (err: %v)", len(rls), err)
		}
		sls, err := protobufAll(rls[0], 2)
		if err != nil || len(sls) != 1 {
			t.Fatalf("expected 1 ScopeLogs, got %d (err: %v)", len(sls), err)
		}
		lrs, err := protobufAll(sls[0], 2)
		if err != nil || len(lrs) != 1 {
			t.Fatalf("expected 1 LogRecord, got %d (err: %v)", len(lrs), err)
		}
		lr := lrs[0]
		if traceRaw, _, err := protobufFirst(lr, 9); err != nil ||
			hex.EncodeToString(traceRaw) != "5b8efff798038103d269b633813fc700" {
			t.Errorf("trace_id: got %x, want hex", traceRaw)
		}
		if spanRaw, _, err := protobufFirst(lr, 10); err != nil ||
			hex.EncodeToString(spanRaw) != "eee19b7ec3c1b100" {
			t.Errorf("span_id: got %x, want hex", spanRaw)
		}
		if flagsRaw, _, err := protobufFirst(lr, 8); err != nil || protobufUint32(flagsRaw) != uint32(traceFlagsSampled) {
			t.Errorf("flags: got %d, want %d (sampled)", protobufUint32(flagsRaw), uint32(traceFlagsSampled))
		}
		if timeRaw, _, err := protobufFirst(lr, 1); err != nil || protobufUint64(timeRaw) == 0 {
			t.Error("timeUnixNano is empty or missing")
		}
		if obsRaw, _, err := protobufFirst(lr, 11); err != nil || protobufUint64(obsRaw) == 0 {
			t.Error("observedTimeUnixNano is empty or missing")
		}
		bodyRaw, _, err := protobufFirst(lr, 5)
		if err != nil {
			t.Fatalf("body not found: %v", err)
		}
		if bodyVal, _, err := protobufFirst(bodyRaw, 1); err != nil || string(bodyVal) != "test" {
			t.Errorf("body: got %q, want %q", bodyVal, "test")
		}
	}
	if raws, ok := payloads["/metrics"]; ok {
		if len(raws) != 3 {
			t.Fatalf("expected 3 metric payloads, got %d", len(raws))
		}
		for i, raw := range raws {
			rms, err := protobufAll(raw, 1)
			if err != nil || len(rms) != 1 {
				t.Fatalf("metric #%d: expected 1 ResourceMetrics, got %d (err: %v)", i, len(rms), err)
			}
			sms, err := protobufAll(rms[0], 2)
			if err != nil || len(sms) != 1 {
				t.Fatalf("metric #%d: expected 1 ScopeMetrics, got %d (err: %v)", i, len(sms), err)
			}
			ms, err := protobufAll(sms[0], 2)
			if err != nil || len(ms) != 1 {
				t.Fatalf("metric #%d: expected 1 Metric, got %d (err: %v)", i, len(ms), err)
			}
			nameRaw, _, err := protobufFirst(ms[0], 1)
			if err != nil {
				t.Fatalf("metric #%d: name not found: %v", i, err)
			}
			switch string(nameRaw) {
			case "http_requests_total":
				sumRaw, _, err := protobufFirst(ms[0], 7)
				if err != nil {
					t.Fatalf("counter: Sum not found: %v", err)
				}
				if tmp, _, err := protobufFirst(sumRaw, 2); err != nil || protobufVarintVal(tmp) != 2 {
					t.Errorf("counter: aggregation_temporality must be 2 (CUMULATIVE), got %d", protobufVarintVal(tmp))
				}
				if tmp, _, err := protobufFirst(sumRaw, 3); err != nil || protobufVarintVal(tmp) != 1 {
					t.Errorf("counter: is_monotonic must be true")
				}
				dps, err := protobufAll(sumRaw, 1)
				if err != nil || len(dps) != 1 {
					t.Fatalf("counter: expected 1 data point, got %d (err: %v)", len(dps), err)
				}
				if timeRaw, _, err := protobufFirst(dps[0], 3); err != nil || protobufUint64(timeRaw) == 0 {
					t.Error("counter: time_unix_nano is empty or missing")
				}
				if startRaw, _, err := protobufFirst(dps[0], 2); err != nil || protobufUint64(startRaw) == 0 {
					t.Error("counter: start_time_unix_nano is empty or missing")
				}
				if valRaw, _, err := protobufFirst(dps[0], 4); err != nil || math.Float64frombits(protobufUint64(valRaw)) != 42.0 {
					t.Errorf("counter value: got %f, want 42", math.Float64frombits(protobufUint64(valRaw)))
				}
			case "cpu_usage":
				if _, _, err := protobufFirst(ms[0], 5); err != nil {
					t.Errorf("gauge: expected Gauge, got nil")
				}
				if _, _, err := protobufFirst(ms[0], 7); err == nil {
					t.Error("gauge: should not have Sum")
				}
				if _, _, err := protobufFirst(ms[0], 9); err == nil {
					t.Error("gauge: should not have Histogram")
				}
				gaugeRaw, _, err := protobufFirst(ms[0], 5)
				if err != nil {
					t.Fatalf("gauge: %v", err)
				}
				dps, err := protobufAll(gaugeRaw, 1)
				if err != nil || len(dps) != 1 {
					t.Fatalf("gauge: expected 1 data point, got %d (err: %v)", len(dps), err)
				}
				if valRaw, _, err := protobufFirst(dps[0], 4); err != nil || math.Float64frombits(protobufUint64(valRaw)) != 0.75 {
					t.Errorf("gauge value: got %f, want 0.75", math.Float64frombits(protobufUint64(valRaw)))
				}
			case "http_request_duration_seconds":
				histRaw, _, err := protobufFirst(ms[0], 9)
				if err != nil {
					t.Fatalf("histogram: %v", err)
				}
				if tmp, _, err := protobufFirst(histRaw, 2); err != nil || protobufVarintVal(tmp) != 2 {
					t.Errorf("histogram temporality: got %d, want 2 (CUMULATIVE)", protobufVarintVal(tmp))
				}
				dps, err := protobufAll(histRaw, 1)
				if err != nil || len(dps) != 1 {
					t.Fatalf("histogram: expected 1 data point, got %d (err: %v)", len(dps), err)
				}
				dp := dps[0]
				if cntRaw, _, err := protobufFirst(dp, 4); err != nil || protobufUint64(cntRaw) != 150 {
					t.Errorf("histogram count: got %d, want 150", protobufUint64(cntRaw))
				}
				if sumRaw, _, err := protobufFirst(dp, 5); err != nil || math.Float64frombits(protobufUint64(sumRaw)) != 12.5 {
					t.Errorf("histogram sum: got %f, want 12.5", math.Float64frombits(protobufUint64(sumRaw)))
				}
				bucketsRaw, err := protobufAll(dp, 6)
				if err != nil {
					t.Fatalf("histogram bucketCounts: %v", err)
				}
				var buckets []uint64
				if len(bucketsRaw) == 1 && len(bucketsRaw[0]) > 0 && len(bucketsRaw[0])%8 == 0 {
					for i := 0; i < len(bucketsRaw[0]); i += 8 {
						buckets = append(buckets, binary.LittleEndian.Uint64(bucketsRaw[0][i:i+8]))
					}
				} else {
					for _, b := range bucketsRaw {
						buckets = append(buckets, protobufUint64(b))
					}
				}
				wantBuckets := []uint64{10, 40, 70, 30, 0}
				if len(buckets) != len(wantBuckets) {
					t.Fatalf("histogram bucketCounts: got %d, want %d", len(buckets), len(wantBuckets))
				}
				for j, want := range wantBuckets {
					if got := buckets[j]; got != want {
						t.Errorf("histogram bucketCounts[%d]: got %d, want %d", j, got, want)
					}
				}
				boundsRaw, err := protobufAll(dp, 7)
				if err != nil {
					t.Fatalf("histogram explicitBounds: %v", err)
				}
				var bounds []float64
				if len(boundsRaw) == 1 && len(boundsRaw[0]) > 0 && len(boundsRaw[0])%8 == 0 {
					for i := 0; i < len(boundsRaw[0]); i += 8 {
						bounds = append(bounds, math.Float64frombits(binary.LittleEndian.Uint64(boundsRaw[0][i:i+8])))
					}
				} else {
					for _, b := range boundsRaw {
						bounds = append(bounds, math.Float64frombits(protobufUint64(b)))
					}
				}
				if len(bounds) != 4 {
					t.Errorf("histogram explicitBounds: got %d, want 4", len(bounds))
				}
			default:
				t.Errorf("unexpected metric name: %q", nameRaw)
			}
		}
	}
	if raw, ok := payloads["/traces"]; ok {
		rss, err := protobufAll(raw[0], 1)
		if err != nil || len(rss) != 1 {
			t.Fatalf("expected 1 ResourceSpans, got %d (err: %v)", len(rss), err)
		}
		sss, err := protobufAll(rss[0], 2)
		if err != nil || len(sss) != 1 {
			t.Fatalf("expected 1 ScopeSpans, got %d (err: %v)", len(sss), err)
		}
		spans, err := protobufAll(sss[0], 2)
		if err != nil || len(spans) != 1 {
			t.Fatalf("expected 1 Span, got %d (err: %v)", len(spans), err)
		}
		span := spans[0]
		if traceRaw, _, err := protobufFirst(span, 1); err != nil ||
			hex.EncodeToString(traceRaw) != "5b8efff798038103d269b633813fc700" {
			t.Errorf("trace_id: got %x, want hex", traceRaw)
		}
		if spanRaw, _, err := protobufFirst(span, 2); err != nil ||
			hex.EncodeToString(spanRaw) != "eee19b7ec3c1b100" {
			t.Errorf("span_id: got %x, want hex", spanRaw)
		}
		if parentRaw, _, err := protobufFirst(span, 4); err != nil ||
			hex.EncodeToString(parentRaw) != "aaa19b7ec3c1b100" {
			t.Errorf("parent_span_id: got %x, want hex", parentRaw)
		}
		if kindRaw, _, err := protobufFirst(span, 6); err != nil || protobufVarintVal(kindRaw) != 2 {
			t.Errorf("kind: got %d, want 2 (SERVER)", protobufVarintVal(kindRaw))
		}
		startRaw, _, err := protobufFirst(span, 7)
		if err != nil {
			t.Fatalf("start_time not found: %v", err)
		}
		endRaw, _, err := protobufFirst(span, 8)
		if err != nil {
			t.Fatalf("end_time not found: %v", err)
		}
		dur := time.Duration(protobufUint64(endRaw) - protobufUint64(startRaw))
		if dur < 140*time.Millisecond || dur > 200*time.Millisecond {
			t.Errorf("duration: got %v, want ~150ms", dur)
		}
		attrs, err := protobufAll(span, 9)
		if err != nil || len(attrs) != 3 {
			t.Errorf("attributes: got %d, want 3 (err: %v)", len(attrs), err)
		}
		links, err := protobufAll(span, 13)
		if err != nil || len(links) != 1 {
			t.Fatalf("links: got %d, want 1 (err: %v)", len(links), err)
		}
		if traceRaw, _, err := protobufFirst(links[0], 1); err != nil ||
			hex.EncodeToString(traceRaw) != "5b8efff798038103d269b633813fc701" {
			t.Errorf("link trace_id: got %x, want hex", traceRaw)
		}
		if lspanRaw, _, err := protobufFirst(links[0], 2); err != nil ||
			hex.EncodeToString(lspanRaw) != "eee19b7ec3c1b101" {
			t.Errorf("link span_id: got %x, want hex", lspanRaw)
		}
		statusRaw, _, err := protobufFirst(span, 15)
		if err != nil {
			t.Fatalf("status not found: %v", err)
		}
		if msgRaw, _, err := protobufFirst(statusRaw, 2); err != nil || string(msgRaw) != "everything is fine" {
			t.Errorf("wrong status.message: expected %q, got %q", "everything is fine", msgRaw)
		}
		if codeRaw, _, err := protobufFirst(statusRaw, 3); err != nil || protobufVarintVal(codeRaw) != uint64(StatusOK) {
			t.Errorf("wrong status code: %d, want %d (OK)", protobufVarintVal(codeRaw), uint64(StatusOK))
		}
	}
}
func Test_SinkOTLP_Cloud(t *testing.T) {
	endPoint := os.Getenv("OTLP_GRAFANA_ENDPOINT")
	instance := os.Getenv("OTLP_GRAFANA_INSTANCE")
	token := os.Getenv("OTLP_GRAFANA_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		t.Skip("OTLP_GRAFANA_ENDPOINT, OTLP_GRAFANA_INSTANCE or OTLP_GRAFANA_TOKEN not set — skipping integration test")
	}
	authorization := Base64Auth(instance, token)
	sinkOTLP, errOTLP := NewSinkOTLP(endPoint,
		WithHttpHeader("Authorization", authorization),
		WithHttpDisabledBatch(),
	)
	if errOTLP != nil {
		t.Fatalf("NewSinkOTLP: %v", errOTLP)
	}
	defer sinkOTLP.Close()
	telemetryLogs := NewTelemetry(
		WithMode(ModeSync, sinkOTLP.Logs),
		WithFormat(FormatJson),
	)
	defer telemetryLogs.Close()
	telemetryMetrics := NewTelemetry(
		WithMode(ModeSync, sinkOTLP.Metrics),
		WithFormat(FormatJson),
	)
	defer telemetryMetrics.Close()
	telemetryTraces := NewTelemetry(
		WithMode(ModeSync, sinkOTLP.Traces),
		WithFormat(FormatJson),
	)
	defer telemetryTraces.Close()
	telemetryLogs.Error(DataLog,
		String("environment", "otlp"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("message", "test"),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("user_id", "019687278c7e800087cbbdba4f634d9f"),
	)
	telemetryMetrics.Error(DataMetric,
		String("environment", "otlp"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "http_requests_total"),
		String("type", "counter"),
		Float64("value", 42.0),
		String("method", "GET"),
		String("path", "/api/users"),
	)
	telemetryTraces.Error(DataTrace,
		String("environment", "otlp"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "test"),
		Kind(KindServer),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("parent_span_id", "AAA19B7E-C3C1-B100"),
		Duration("duration", 150*time.Millisecond),
		Time("start_time", time.Now().Add(-5*time.Second)),
		String("status", "OK"),
		String("status_message", "everything is fine"),
		Strings("links", []string{
			"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
		}),
		String("http.method", "GET"),
		String("http.url", "/api/users"),
		Int("http.status_code", 200),
	)
}
func Test_SinkPrometheus(t *testing.T) {
	tests := []struct {
		name         string
		metricName   string
		expectedTemp int
		expectedMono bool
	}{
		{
			name:         "counter",
			metricName:   "http_requests_total",
			expectedTemp: 2,
			expectedMono: true,
		},
		{
			name:         "histogram",
			metricName:   "http_request_duration_seconds",
			expectedTemp: 2,
			expectedMono: false,
		},
		{
			name:         "gauge",
			metricName:   "cpu_usage",
			expectedTemp: 0,
			expectedMono: false,
		},
	}
	skipKeys := map[string]bool{
		"name":            true,
		"value":           true,
		"type":            true,
		"count":           true,
		"sum":             true,
		"bucket_counts":   true,
		"explicit_bounds": true,
		"service":         true,
		"namespace":       true,
		"environment":     true,
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requestCount atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				if r.Method != http.MethodPost {
					t.Errorf("wrong method: %s", r.Method)
				}
				if r.Header.Get("Content-Type") != "application/x-protobuf" {
					t.Errorf("wrong Content-Type: %s", r.Header.Get("Content-Type"))
				}
				rawBody, err := io.ReadAll(r.Body)
				if err != nil {
					t.Errorf("failed to read body: %v", err)
					return
				}
				writeBody(t, rawBody)
				rms, err := protobufAll(rawBody, 1)
				if err != nil || len(rms) != 1 {
					t.Fatalf("expected 1 ResourceMetrics, got %d (err: %v)", len(rms), err)
				}
				rm := rms[0]
				resource, _, err := protobufFirst(rm, 1)
				if err != nil {
					t.Fatalf("resource not found: %v", err)
				}
				resAttrs, err := protobufAll(resource, 1)
				if err != nil || len(resAttrs) != 3 {
					t.Fatalf("expected 3 resource attributes, got %d (err: %v)", len(resAttrs), err)
				}
				expectedResourceAttrs := map[string]string{
					"deployment.environment.name": "production",
					"service.name":                "test-service",
					"service.namespace":           "payments",
				}
				foundResourceAttrs := make(map[string]string, len(resAttrs))
				for _, a := range resAttrs {
					k, v, err := protobufKeyValue(a)
					if err != nil {
						t.Fatalf("resource attribute: %v", err)
					}
					foundResourceAttrs[k] = v
				}
				for key, want := range expectedResourceAttrs {
					if got, ok := foundResourceAttrs[key]; !ok {
						t.Errorf("resource attribute %q not found", key)
					} else if got != want {
						t.Errorf("resource attribute %q: expected %q, got %q", key, want, got)
					}
				}
				sms, err := protobufAll(rm, 2)
				if err != nil || len(sms) != 1 {
					t.Fatalf("expected 1 ScopeMetrics, got %d (err: %v)", len(sms), err)
				}
				sm := sms[0]
				scope, _, err := protobufFirst(sm, 1)
				if err != nil {
					t.Fatalf("scope not found: %v", err)
				}
				scopeName, _, err := protobufFirst(scope, 1)
				if err != nil || string(scopeName) != "ulog" {
					t.Errorf("expected scope.name=ulog, got %q", scopeName)
				}
				scopeVer, _, err := protobufFirst(scope, 2)
				if err != nil || string(scopeVer) != Version {
					t.Errorf("expected scope.version=%s, got %q", Version, scopeVer)
				}
				ms, err := protobufAll(sm, 2)
				if err != nil || len(ms) != 1 {
					t.Fatalf("expected 1 metric, got %d (err: %v)", len(ms), err)
				}
				metric := ms[0]
				nameRaw, _, err := protobufFirst(metric, 1)
				if err != nil || string(nameRaw) != tt.metricName {
					t.Errorf("wrong metric name: expected %q, got %q", tt.metricName, nameRaw)
				}
				checkDataPointAttrs := func(dp []byte, attrField int) {
					attrs, err := protobufAll(dp, attrField)
					if err != nil {
						t.Fatalf("dataPoint attributes: %v", err)
					}
					found := make(map[string]string, len(attrs))
					for _, a := range attrs {
						k, v, err := protobufKeyValue(a)
						if err != nil {
							t.Fatalf("dataPoint attribute: %v", err)
						}
						if skipKeys[k] {
							t.Errorf("attribute %q should NOT be in DataPoint.Attributes", k)
						}
						found[k] = v
					}
					for key, want := range map[string]string{
						"method": "GET",
						"path":   "/api/users",
					} {
						if got, ok := found[key]; !ok {
							t.Errorf("attribute %q not found in dataPoint", key)
						} else if got != want {
							t.Errorf("attribute %q: expected %q, got %q", key, want, got)
						}
					}
				}
				asDouble := func(dp []byte) float64 {
					raw, _, err := protobufFirst(dp, 4)
					if err != nil {
						t.Fatalf("as_double not found: %v", err)
					}
					return math.Float64frombits(protobufUint64(raw))
				}
				unpackUint64 := func(fieldRaw [][]byte) []uint64 {
					var out []uint64
					if len(fieldRaw) == 1 && len(fieldRaw[0]) > 0 && len(fieldRaw[0])%8 == 0 {
						for i := 0; i < len(fieldRaw[0]); i += 8 {
							out = append(out, binary.LittleEndian.Uint64(fieldRaw[0][i:i+8]))
						}
						return out
					}
					for _, b := range fieldRaw {
						out = append(out, protobufUint64(b))
					}
					return out
				}
				unpackFloat64 := func(fieldRaw [][]byte) []float64 {
					var out []float64
					if len(fieldRaw) == 1 && len(fieldRaw[0]) > 0 && len(fieldRaw[0])%8 == 0 {
						for i := 0; i < len(fieldRaw[0]); i += 8 {
							out = append(out, math.Float64frombits(binary.LittleEndian.Uint64(fieldRaw[0][i:i+8])))
						}
						return out
					}
					for _, b := range fieldRaw {
						out = append(out, math.Float64frombits(protobufUint64(b)))
					}
					return out
				}
				switch tt.name {
				case "counter":
					if _, _, err := protobufFirst(metric, 5); err == nil {
						t.Error("Counter should not have Gauge")
					}
					if _, _, err := protobufFirst(metric, 9); err == nil {
						t.Error("Counter should not have Histogram")
					}
					sumRaw, _, err := protobufFirst(metric, 7)
					if err != nil {
						t.Fatalf("expected Sum (Counter), got none: %v", err)
					}
					if tmpRaw, _, err := protobufFirst(sumRaw, 2); err != nil || protobufVarintVal(tmpRaw) != uint64(tt.expectedTemp) {
						t.Errorf("expected temporality %d, got %d", tt.expectedTemp, protobufVarintVal(tmpRaw))
					}
					monoRaw, _, err := protobufFirst(sumRaw, 3)
					if err != nil || (protobufVarintVal(monoRaw) != 0) != tt.expectedMono {
						t.Errorf("expected monotonic %v, got %d", tt.expectedMono, protobufVarintVal(monoRaw))
					}
					dps, err := protobufAll(sumRaw, 1)
					if err != nil || len(dps) != 1 {
						t.Fatalf("expected 1 dataPoint, got %d (err: %v)", len(dps), err)
					}
					dp := dps[0]
					if got := asDouble(dp); got != 42.0 {
						t.Errorf("wrong value: %f", got)
					}
					if startRaw, _, err := protobufFirst(dp, 2); err != nil || protobufUint64(startRaw) == 0 {
						t.Error("start_time_unix_nano is empty")
					}
					if timeRaw, _, err := protobufFirst(dp, 3); err != nil || protobufUint64(timeRaw) == 0 {
						t.Error("timeUnixNano is empty")
					}
					checkDataPointAttrs(dp, 7)
				case "gauge":
					if _, _, err := protobufFirst(metric, 7); err == nil {
						t.Error("Gauge should not have Sum")
					}
					if _, _, err := protobufFirst(metric, 9); err == nil {
						t.Error("Gauge should not have Histogram")
					}
					gaugeRaw, _, err := protobufFirst(metric, 5)
					if err != nil {
						t.Fatalf("expected Gauge, got none: %v", err)
					}
					dps, err := protobufAll(gaugeRaw, 1)
					if err != nil || len(dps) != 1 {
						t.Fatalf("expected 1 dataPoint, got %d (err: %v)", len(dps), err)
					}
					dp := dps[0]
					if got := asDouble(dp); got != 0.75 {
						t.Errorf("wrong value: %f", got)
					}
					if timeRaw, _, err := protobufFirst(dp, 3); err != nil || protobufUint64(timeRaw) == 0 {
						t.Error("timeUnixNano is empty")
					}
					checkDataPointAttrs(dp, 7)
				case "histogram":
					if _, _, err := protobufFirst(metric, 7); err == nil {
						t.Error("Histogram should not have Sum")
					}
					if _, _, err := protobufFirst(metric, 5); err == nil {
						t.Error("Histogram should not have Gauge")
					}
					histRaw, _, err := protobufFirst(metric, 9)
					if err != nil {
						t.Fatalf("expected Histogram, got none: %v", err)
					}
					if tmpRaw, _, err := protobufFirst(histRaw, 2); err != nil || protobufVarintVal(tmpRaw) != uint64(tt.expectedTemp) {
						t.Errorf("expected temporality %d, got %d", tt.expectedTemp, protobufVarintVal(tmpRaw))
					}
					dps, err := protobufAll(histRaw, 1)
					if err != nil || len(dps) != 1 {
						t.Fatalf("expected 1 dataPoint, got %d (err: %v)", len(dps), err)
					}
					dp := dps[0]
					if cntRaw, _, err := protobufFirst(dp, 4); err != nil || protobufUint64(cntRaw) != 150 {
						t.Errorf("expected count 150, got %d", protobufUint64(cntRaw))
					}
					if sumRaw, _, err := protobufFirst(dp, 5); err != nil || math.Float64frombits(protobufUint64(sumRaw)) != 12.5 {
						t.Errorf("expected sum 12.5, got %f", math.Float64frombits(protobufUint64(sumRaw)))
					}
					bucketsRaw, err := protobufAll(dp, 6)
					if err != nil {
						t.Fatalf("histogram bucketCounts: %v", err)
					}
					buckets := unpackUint64(bucketsRaw)
					wantBuckets := []uint64{10, 40, 70, 30, 0}
					if len(buckets) != len(wantBuckets) {
						t.Errorf("expected %d bucket counts, got %d", len(wantBuckets), len(buckets))
					} else {
						for j, want := range wantBuckets {
							if got := buckets[j]; got != want {
								t.Errorf("histogram bucketCounts[%d]: got %d, want %d", j, got, want)
							}
						}
					}
					boundsRaw, err := protobufAll(dp, 7)
					if err != nil {
						t.Fatalf("histogram explicitBounds: %v", err)
					}
					bounds := unpackFloat64(boundsRaw)
					wantBounds := []float64{0.1, 0.5, 1.0, 5.0}
					if len(bounds) != len(wantBounds) {
						t.Errorf("expected %d explicit bounds, got %d", len(wantBounds), len(bounds))
					} else {
						for j, want := range wantBounds {
							if got := bounds[j]; got != want {
								t.Errorf("histogram explicitBounds[%d]: got %f, want %f", j, got, want)
							}
						}
					}
					if startRaw, _, err := protobufFirst(dp, 2); err != nil || protobufUint64(startRaw) == 0 {
						t.Error("start_time_unix_nano is empty")
					}
					if timeRaw, _, err := protobufFirst(dp, 3); err != nil || protobufUint64(timeRaw) == 0 {
						t.Error("timeUnixNano is empty")
					}
					checkDataPointAttrs(dp, 9)
				}
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			sinkPrometheus, errPrometheus := NewSinkPrometheus(server.URL,
				WithHttpDisabledBatch(),
			)
			if errPrometheus != nil {
				t.Fatalf("NewSinkPrometheus: %v", errPrometheus)
			}
			defer sinkPrometheus.Close()
			fields := []Field{
				String("environment", "production"),
				String("service", "test-service"),
				String("namespace", "payments"),
				String("name", tt.metricName),
			}
			switch tt.name {
			case "counter":
				fields = append(fields,
					String("type", "counter"),
					Float64("value", 42.0),
					String("method", "GET"),
					String("path", "/api/users"),
				)
			case "gauge":
				fields = append(fields,
					String("type", "gauge"),
					Float64("value", 0.75),
					String("method", "GET"),
					String("path", "/api/users"),
				)
			case "histogram":
				fields = append(fields,
					String("type", "histogram"),
					Int64("count", 150),
					Float64("sum", 12.5),
					Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
					Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
					String("method", "GET"),
					String("path", "/api/users"),
				)
			}
			_, err := sinkPrometheus.WriteWithAttributes(
				WriteAttributes{
					typeData:  DataMetric,
					typeLevel: LevelError,
				},
				fields,
			)
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) && requestCount.Load() < 1 {
				time.Sleep(10 * time.Millisecond)
			}
			if requestCount.Load() < 1 {
				t.Fatal("no request received")
			}
		})
	}
}
func Test_SinkPrometheus_Cloud(t *testing.T) {
	endPoint := os.Getenv("PROMETHEUS_ENDPOINT")
	instance := os.Getenv("PROMETHEUS_INSTANCE")
	token := os.Getenv("PROMETHEUS_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		t.Skip("PROMETHEUS_ENDPOINT, PROMETHEUS_INSTANCE or PROMETHEUS_TOKEN not set — skipping integration test")
	}
	authorization := Base64Auth(instance, token)
	t.Run("Counter", func(t *testing.T) {
		sinkPrometheus, errPrometheus := NewSinkPrometheus(endPoint,
			WithHttpHeader("Authorization", authorization),
			WithHttpDisabledBatch(),
		)
		if errPrometheus != nil {
			t.Fatalf("NewSinkPrometheus: %v", errPrometheus)
		}
		defer sinkPrometheus.Close()
		telemetry := NewTelemetry(
			WithMode(ModeSync, sinkPrometheus),
			WithFormat(FormatJson),
		)
		defer telemetry.Close()
		telemetry.Error(DataMetric,
			String("environment", "production"),
			String("service", "test-service"),
			String("namespace", "payments"),
			String("name", "http_requests_total"),
			String("type", "counter"),
			Float64("value", 42.0),
			String("method", "GET"),
			String("path", "/api/users"),
		)
	})
	t.Run("Gauge", func(t *testing.T) {
		sinkPrometheus, errPrometheus := NewSinkPrometheus(endPoint,
			WithHttpHeader("Authorization", authorization),
			WithHttpDisabledBatch(),
		)
		if errPrometheus != nil {
			t.Fatalf("NewSinkPrometheus: %v", errPrometheus)
		}
		defer sinkPrometheus.Close()
		telemetry := NewTelemetry(
			WithMode(ModeSync, sinkPrometheus),
			WithFormat(FormatJson),
		)
		defer telemetry.Close()
		telemetry.Error(DataMetric,
			String("environment", "production"),
			String("service", "test-service"),
			String("namespace", "payments"),
			String("name", "cpu_usage_ratio"),
			String("type", "gauge"),
			Float64("value", 0.75),
			String("method", "GET"),
			String("path", "/api/users"),
		)
	})
	t.Run("Histogram", func(t *testing.T) {
		sinkPrometheus, errPrometheus := NewSinkPrometheus(endPoint,
			WithHttpHeader("Authorization", authorization),
			WithHttpDisabledBatch(),
		)
		if errPrometheus != nil {
			t.Fatalf("NewSinkPrometheus: %v", errPrometheus)
		}
		defer sinkPrometheus.Close()
		telemetry := NewTelemetry(
			WithMode(ModeSync, sinkPrometheus),
			WithFormat(FormatJson),
		)
		defer telemetry.Close()
		telemetry.Error(DataMetric,
			String("environment", "production"),
			String("service", "test-service"),
			String("namespace", "payments"),
			String("name", "http_request_duration_seconds"),
			String("type", "histogram"),
			Int64("count", 150),
			Float64("sum", 12.5),
			Ints64("bucket_counts", []int64{10, 40, 70, 30, 0}),
			Floats64("explicit_bounds", []float64{0.1, 0.5, 1.0, 5.0}),
			String("method", "GET"),
			String("path", "/api/users"),
		)
	})
}
func Test_SinkSlack(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var data SlackData
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Errorf("failed to decode JSON: %v", err)
		}
		if data.Channel != "#alert" {
			t.Errorf("expected channel '#alert', got '%s'", data.Channel)
		}
		if data.UserName != "ULOG Test Bot" {
			t.Errorf("expected username 'ULOG Test Bot', got '%s'", data.UserName)
		}
		if data.Text != "test" {
			t.Errorf("expected text 'test', got '%s'", data.Text)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkSlack, errSlack := NewSinkSlack(server.URL, "ULOG Test Bot", "", "", "#alert")
	if errSlack != nil {
		t.Fatalf("NewSinkSlack: %v", errSlack)
	}
	fields := []Field{
		String("message", "test"),
	}
	_, err := sinkSlack.WriteWithAttributes(
		WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		},
		fields,
	)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	sinkSlack.Close()
}
func Test_SinkSlack_Cloud(t *testing.T) {
	webhookURL := os.Getenv("SLACK_WEBHOOK")
	if webhookURL == "" {
		t.Skip("SLACK_WEBHOOK not set — skipping integration test")
	}
	sink, errSlack := NewSinkSlack(webhookURL, "ULOG Test Bot", "", "", "#alert")
	if errSlack != nil {
		t.Fatalf("NewSinkSlack: %v", errSlack)
	}
	defer sink.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, sink),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataLog,
		String("environment", "production"),
		String("message", "test"),
	)
}
func Test_SinkTelegram(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type: application/json, got %s", r.Header.Get("Content-Type"))
		}
		var data TelegramData
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Errorf("failed to decode JSON: %v", err)
		}
		if data.ChatID != "chat-123" {
			t.Errorf("expected chat_id 'chat-123', got '%s'", data.ChatID)
		}
		if data.Text != "test" {
			t.Errorf("expected text 'test', got '%s'", data.Text)
		}
		if data.ParseMode != "HTML" {
			t.Errorf("expected parse_mode 'HTML', got '%s'", data.ParseMode)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkTelegram, errTelegram := NewSinkTelegram(server.URL, "chat-123")
	if errTelegram != nil {
		t.Fatalf("NewSinkTelegram: %v", errTelegram)
	}
	fields := []Field{
		String("message", "test"),
	}
	_, err := sinkTelegram.WriteWithAttributes(
		WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		},
		fields,
	)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	sinkTelegram.Close()
}
func Test_SinkTelegram_Cloud(t *testing.T) {
	webhookURL := os.Getenv("TELEGRAM_WEBHOOK")
	chatID := os.Getenv("TELEGRAM_CHATID")
	if webhookURL == "" || chatID == "" {
		t.Skip("TELEGRAM_WEBHOOK or TELEGRAM_CHAT_ID not set — skipping integration test")
	}
	sinkTelegram, errTelegram := NewSinkTelegram(webhookURL, chatID)
	if errTelegram != nil {
		t.Fatalf("NewSinkTelegram: %v", errTelegram)
	}
	defer sinkTelegram.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, sinkTelegram),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataLog,
		String("environment", "production"),
		String("message", "test"),
	)
}
func Test_SinkTempo(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer wg.Done()
		if r.Method != http.MethodPost {
			t.Errorf("wrong method: %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/x-protobuf" {
			t.Errorf("wrong Content-Type: %s", r.Header.Get("Content-Type"))
		}
		rawBody, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read body: %v", err)
			return
		}
		writeBody(t, rawBody)
		rss, err := protobufAll(rawBody, 1)
		if err != nil || len(rss) != 1 {
			t.Fatalf("expected 1 ResourceSpans, got %d (err: %v)", len(rss), err)
		}
		rs := rss[0]
		resource, _, err := protobufFirst(rs, 1)
		if err != nil {
			t.Fatalf("resource not found: %v", err)
		}
		resAttrs, err := protobufAll(resource, 1)
		if err != nil || len(resAttrs) != 3 {
			t.Fatalf("expected 3 resource attributes, got %d (err: %v)", len(resAttrs), err)
		}
		expectedResourceAttrs := map[string]string{
			"deployment.environment.name": "production",
			"service.name":                "test-service",
			"service.namespace":           "payments",
		}
		foundResourceAttrs := make(map[string]string, len(resAttrs))
		for _, a := range resAttrs {
			k, v, err := protobufKeyValue(a)
			if err != nil {
				t.Fatalf("resource attribute: %v", err)
			}
			foundResourceAttrs[k] = v
		}
		for key, want := range expectedResourceAttrs {
			if got, ok := foundResourceAttrs[key]; !ok {
				t.Errorf("resource attribute %q not found", key)
			} else if got != want {
				t.Errorf("resource attribute %q: expected %q, got %q", key, want, got)
			}
		}
		sss, err := protobufAll(rs, 2)
		if err != nil || len(sss) != 1 {
			t.Fatalf("expected 1 ScopeSpans, got %d (err: %v)", len(sss), err)
		}
		spans, err := protobufAll(sss[0], 2)
		if err != nil || len(spans) != 1 {
			t.Fatalf("expected 1 Span, got %d (err: %v)", len(spans), err)
		}
		span := spans[0]
		if nameRaw, _, err := protobufFirst(span, 5); err != nil || string(nameRaw) != "test" {
			t.Errorf("wrong name: got %q, want %q", nameRaw, "test")
		}
		if spanRaw, _, err := protobufFirst(span, 2); err != nil ||
			hex.EncodeToString(spanRaw) != "eee19b7ec3c1b100" {
			t.Errorf("wrong span_id: got %x", spanRaw)
		}
		if traceRaw, _, err := protobufFirst(span, 1); err != nil ||
			hex.EncodeToString(traceRaw) != "5b8efff798038103d269b633813fc700" {
			t.Errorf("wrong trace_id: got %x", traceRaw)
		}
		if parentRaw, _, err := protobufFirst(span, 4); err != nil ||
			hex.EncodeToString(parentRaw) != "aaa19b7ec3c1b100" {
			t.Errorf("wrong parent_span_id: got %x", parentRaw)
		}
		if kindRaw, _, err := protobufFirst(span, 6); err != nil || protobufVarintVal(kindRaw) != uint64(KindServer) {
			t.Errorf("wrong kind: %d, want %d (Server)", protobufVarintVal(kindRaw), uint64(KindServer))
		}
		statusRaw, _, err := protobufFirst(span, 15)
		if err != nil {
			t.Fatalf("status not found: %v", err)
		}
		if msgRaw, _, err := protobufFirst(statusRaw, 2); err != nil || string(msgRaw) != "everything is fine" {
			t.Errorf("wrong status.message: expected %q, got %q", "everything is fine", msgRaw)
		}
		if codeRaw, _, err := protobufFirst(statusRaw, 3); err != nil || protobufVarintVal(codeRaw) != uint64(StatusOK) {
			t.Errorf("wrong status code: %d, want %d (OK)", protobufVarintVal(codeRaw), uint64(StatusOK))
		}
		startRaw, _, err := protobufFirst(span, 7)
		if err != nil {
			t.Fatalf("startTimeUnixNano not found: %v", err)
		}
		endRaw, _, err := protobufFirst(span, 8)
		if err != nil {
			t.Fatalf("endTimeUnixNano not found: %v", err)
		}
		if protobufUint64(startRaw) == 0 {
			t.Error("startTimeUnixNano is empty")
		}
		if protobufUint64(endRaw) == 0 {
			t.Error("endTimeUnixNano is empty")
		}
		duration := protobufUint64(endRaw) - protobufUint64(startRaw)
		if duration/1_000_000 != 150 {
			t.Errorf("duration: expected 150ms, got %dms", duration/1_000_000)
		}
		links, err := protobufAll(span, 13)
		if err != nil || len(links) != 1 {
			t.Fatalf("expected 1 link, got %d (err: %v)", len(links), err)
		}
		if lTrace, _, err := protobufFirst(links[0], 1); err != nil ||
			hex.EncodeToString(lTrace) != "5b8efff798038103d269b633813fc701" {
			t.Errorf("link[0].TraceID: got %x, want hex", lTrace)
		}
		if lSpan, _, err := protobufFirst(links[0], 2); err != nil ||
			hex.EncodeToString(lSpan) != "eee19b7ec3c1b101" {
			t.Errorf("link[0].SpanID: got %x, want hex", lSpan)
		}
		attrsRaw, err := protobufAll(span, 9)
		if err != nil {
			t.Fatalf("span attributes: %v", err)
		}
		getValue := func(kv []byte) (string, string, int64, bool) {
			kp, _, err := protobufFirst(kv, 1)
			if err != nil {
				t.Errorf("attribute key: %v", err)
				return "", "", 0, false
			}
			vp, _, err := protobufFirst(kv, 2)
			if err != nil {
				t.Errorf("attribute value: %v", err)
				return "", "", 0, false
			}
			if sv, _, err := protobufFirst(vp, 1); err == nil {
				return string(kp), string(sv), 0, false
			}
			if iv, _, err := protobufFirst(vp, 3); err == nil {
				return string(kp), "", int64(protobufVarintVal(iv)), true
			}
			t.Errorf("attribute %q has neither string_value nor int_value: %x", kp, vp)
			return "", "", 0, false
		}
		attrs := make(map[string]string, len(attrsRaw))
		intAttrs := make(map[string]int64, len(attrsRaw))
		for _, a := range attrsRaw {
			k, s, i, isInt := getValue(a)
			switch k {
			case "":
				continue
			case "service", "namespace", "environment":
				t.Errorf("resource attribute %q should NOT be in Span.Attributes", k)
			case "parent_span_id", "status", "status_message", "kind", "links", "trace_id", "span_id", "name", "duration", "trace_state", "flags":
				t.Errorf("special field %q should NOT be in Span.Attributes", k)
			}
			if isInt {
				intAttrs[k] = i
			} else {
				attrs[k] = s
			}
		}
		if v, ok := attrs["http.method"]; !ok || v != "GET" {
			t.Errorf("http.method: got %q, want %q", v, "GET")
		}
		if v, ok := attrs["http.url"]; !ok || v != "/api/users" {
			t.Errorf("http.url: got %q, want %q", v, "/api/users")
		}
		if v, ok := intAttrs["http.status_code"]; !ok || v != 200 {
			t.Errorf("http.status_code: got %d, want 200", v)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkTempo, errTempo := NewSinkTempo(server.URL,
		WithHttpDisabledBatch(),
	)
	if errTempo != nil {
		t.Fatalf("NewSinkTempo: %v", errTempo)
	}
	defer sinkTempo.Close()
	fields := []Field{
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "test"),
		Kind(KindServer),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("parent_span_id", "AAA19B7E-C3C1-B100"),
		Duration("duration", 150*time.Millisecond),
		Time("start_time", time.Now().Add(-5*time.Second)),
		String("status", "OK"),
		String("status_message", "everything is fine"),
		Strings("links", []string{
			"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
		}),
		String("http.method", "GET"),
		String("http.url", "/api/users"),
		Int("http.status_code", 200),
	}
	_, err := sinkTempo.WriteWithAttributes(
		WriteAttributes{
			typeData:  DataTrace,
			typeLevel: LevelError,
		},
		fields,
	)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	wg.Wait()
}
func Test_SinkTempo_Cloud(t *testing.T) {
	endPoint := os.Getenv("TEMPO_ENDPOINT")
	instance := os.Getenv("TEMPO_INSTANCE")
	token := os.Getenv("TEMPO_TOKEN")
	if endPoint == "" || instance == "" || token == "" {
		t.Skip("TEMPO_ENDPOINT, TEMPO_INSTANCE or TEMPO_TOKEN not set — skipping integration test")
	}
	authorization := Base64Auth(instance, token)
	sinkTempo, errTempo := NewSinkTempo(endPoint,
		WithHttpHeader("Authorization", authorization),
		WithHttpDisabledBatch(),
	)
	if errTempo != nil {
		t.Fatalf("NewSinkTempo: %v", errTempo)
	}
	defer sinkTempo.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, sinkTempo),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataTrace,
		String("environment", "production"),
		String("service", "test-service"),
		String("namespace", "payments"),
		String("name", "test"),
		Kind(KindServer),
		String("trace_id", "5B8EFFF7-9803-8103-D269-B633813FC700"),
		String("span_id", "EEE19B7E-C3C1-B100"),
		String("parent_span_id", "AAA19B7E-C3C1-B100"),
		Duration("duration", 150*time.Millisecond),
		Time("start_time", time.Now().Add(-5*time.Second)),
		String("status", "OK"),
		String("status_message", "everything is fine"),
		Strings("links", []string{
			"5B8EFFF7-9803-8103-D269-B633813FC701:EEE19B7EC3C1B101",
		}),
		String("http.method", "GET"),
		String("http.url", "/api/users"),
		Int("http.status_code", 200),
	)
}
func Test_SinkWeCom(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type: application/json, got %s", r.Header.Get("Content-Type"))
		}
		var data WeComData
		if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
			t.Errorf("failed to decode JSON: %v", err)
		}
		if data.MsgType != "markdown" {
			t.Errorf("expected msgtype 'markdown', got '%s'", data.MsgType)
		}
		if data.Content != "test" {
			t.Errorf("expected content 'test', got '%s'", data.Content)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkWeCom, errWeCom := NewSinkWeCom(server.URL)
	if errWeCom != nil {
		t.Fatalf("NewSinkWeCom: %v", errWeCom)
	}
	fields := []Field{
		String("message", "test"),
	}
	_, err := sinkWeCom.WriteWithAttributes(
		WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		},
		fields,
	)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	sinkWeCom.Close()
}
func Test_SinkFile(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")
	sinkFile, err := NewSinkFile(path)
	if err != nil {
		t.Fatalf("NewFileSink failed: %v", err)
	}
	defer sinkFile.Close()
	data := []byte("test\n")
	n, err := sinkFile.Write(data)
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if n != len(data) {
		t.Errorf("Expected %d bytes written, got %d", len(data), n)
	}
	if err := sinkFile.Flush(); err != nil {
		t.Fatalf("Flush failed: %v", err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}
	if string(content) != string(data) {
		t.Errorf("Expected %q, got %q", data, content)
	}
}
func Test_SinkFile_CleanupByAge(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")
	sinkFile, err := NewSinkFile(path,
		WithFileMaxAge(1),
		WithFileMaxSize(1),
	)
	if err != nil {
		t.Fatalf("NewFileSink failed: %v", err)
	}
	defer sinkFile.Close()
	data := make([]byte, 1024)
	for i := 0; i < 3; i++ {
		_, err := sinkFile.Write(data)
		if err != nil {
			t.Fatalf("Write failed: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
	files, err := filepath.Glob(filepath.Join(tmpDir, "test*.log*"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}
	if len(files) == 0 {
		t.Error("No log files created")
	}
}
func Test_SinkFile_CleanupByCount(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")
	sinkFile, err := NewSinkFile(path,
		WithFileMaxSize(1),
		WithFileMaxBackups(2),
	)
	if err != nil {
		t.Fatalf("NewFileSink failed: %v", err)
	}
	defer sinkFile.Close()
	data := make([]byte, 1024)
	for i := 0; i < 5; i++ {
		_, err := sinkFile.Write(data)
		if err != nil {
			t.Fatalf("Write failed: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
	files, err := filepath.Glob(filepath.Join(tmpDir, "test*.log*"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}
	if len(files) > 3 {
		t.Errorf("Expected max 3 files, got %d", len(files))
	}
}
func Test_SinkFile_Concurrent(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")
	sinkFile, err := NewSinkFile(path,
		WithFileMaxSize(1),
		WithFileMaxBackups(5),
	)
	if err != nil {
		t.Fatalf("NewSinkFile failed: %v", err)
	}
	defer sinkFile.Close()
	const (
		goroutines   = 50
		perGoroutine = 200
	)
	var wg sync.WaitGroup
	var writeErrors atomic.Int64
	var bytesWritten atomic.Int64
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perGoroutine; j++ {
				line := fmt.Sprintf("goroutine=%d iteration=%d\n", id, j)
				n, err := sinkFile.Write([]byte(line))
				if err != nil {
					writeErrors.Add(1)
					continue
				}
				bytesWritten.Add(int64(n))
			}
		}(i)
	}
	wg.Wait()
	if n := writeErrors.Load(); n != 0 {
		t.Errorf("unexpected write errors: %d", n)
	}
	if err := sinkFile.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	totalBytes := int64(0)
	files, err := filepath.Glob(filepath.Join(tmpDir, "test*.log*"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}
	for _, f := range files {
		info, err := os.Stat(f)
		if err != nil {
			continue
		}
		totalBytes += info.Size()
	}
	if totalBytes == 0 {
		t.Error("no bytes written to any log file")
	}
	if bytesWritten.Load() == 0 {
		t.Error("sinkFile.Write returned 0 bytes for all calls")
	}
}
func Test_SinkFile_Rotate(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test.log")
	sinkFile, err := NewSinkFile(path,
		WithFileMaxBackups(3),
		WithFileMaxSize(1),
	)
	if err != nil {
		t.Fatalf("NewFileSink failed: %v", err)
	}
	defer sinkFile.Close()
	data := make([]byte, 1024*1024)
	for i := range data {
		data[i] = 'A'
	}
	for i := 0; i < 2; i++ {
		_, err := sinkFile.Write(data)
		if err != nil {
			t.Fatalf("Write failed at iteration %d: %v", i, err)
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err := sinkFile.Close(); err != nil {
		t.Errorf("Sync error: %v", err)
	}
	time.Sleep(1 * time.Second)
	files, err := filepath.Glob(filepath.Join(tmpDir, "test*.log*"))
	if err != nil {
		t.Fatalf("Glob failed: %v", err)
	}
	if len(files) == 0 {
		t.Error("No log files created")
	}
}
func Test_SinkFile_WriteWithAttributes(t *testing.T) {
	t.Run("Json", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.log")
		sinkFile, err := NewSinkFile(path)
		if err != nil {
			t.Fatalf("NewSinkFile failed: %v", err)
		}
		defer sinkFile.Close()
		attributes := WriteAttributes{
			typeData:   DataLog,
			typeFormat: FormatJson,
			typeLevel:  LevelInfo,
		}
		fields := []Field{
			String("message", "test"),
			Int("count", 42),
		}
		n, err := sinkFile.WriteWithAttributes(attributes, fields)
		if err != nil {
			t.Fatalf("WriteWithAttributes failed: %v", err)
		}
		if n == 0 {
			t.Error("expected non-zero bytes written")
		}
		if err := sinkFile.Flush(); err != nil {
			t.Fatalf("Flush failed: %v", err)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		output := string(content)
		var record map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &record); err != nil {
			t.Fatalf("output is not valid JSON: %v\noutput: %q", err, output)
		}
		if record["level"] != "info" {
			t.Errorf("level: expected 'info', got %v", record["level"])
		}
		if record["type"] != "log" {
			t.Errorf("type: expected 'log', got %v", record["type"])
		}
		if record["message"] != "test" {
			t.Errorf("message: expected 'test', got %v", record["message"])
		}
		if record["count"] != float64(42) {
			t.Errorf("count: expected 42, got %v", record["count"])
		}
		if _, ok := record["timestamp"]; !ok {
			t.Error("timestamp missing")
		}
	})
	t.Run("Text", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.log")
		sinkFile, err := NewSinkFile(path)
		if err != nil {
			t.Fatalf("NewSinkFile failed: %v", err)
		}
		defer sinkFile.Close()
		attributes := WriteAttributes{
			typeData:   DataLog,
			typeFormat: FormatText,
			typeLevel:  LevelInfo,
			theme:      themeDark,
		}
		fields := []Field{
			String("message", "test"),
			Int("count", 42),
		}
		_, err = sinkFile.WriteWithAttributes(attributes, fields)
		if err != nil {
			t.Fatalf("WriteWithAttributes failed: %v", err)
		}
		if err := sinkFile.Flush(); err != nil {
			t.Fatalf("Flush failed: %v", err)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		output := string(content)
		if !strings.Contains(output, "message=\"test\"") {
			t.Errorf("message not found in output: %q", output)
		}
		if !strings.Contains(output, "count=42") {
			t.Errorf("count not found in output: %q", output)
		}
		if !strings.Contains(output, `type="log"`) {
			t.Errorf("type not found in output: %q", output)
		}
		if !strings.Contains(output, "[INFO]") {
			t.Errorf("level prefix not found in output: %q", output)
		}
	})
	t.Run("UnsupportedFormat", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.log")
		sinkFile, err := NewSinkFile(path)
		if err != nil {
			t.Fatalf("NewSinkFile failed: %v", err)
		}
		defer sinkFile.Close()
		attributes := WriteAttributes{
			typeData:   DataLog,
			typeFormat: TypeFormat(999),
			typeLevel:  LevelInfo,
		}
		fields := []Field{String("message", "test")}
		_, err = sinkFile.WriteWithAttributes(attributes, fields)
		if err == nil {
			t.Error("expected error for unsupported format")
		}
		if !strings.Contains(err.Error(), "unsupported format") {
			t.Errorf("expected 'unsupported format' error, got: %v", err)
		}
	})
	t.Run("Rotation", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.log")
		sinkFile, err := NewSinkFile(path,
			WithFileMaxSize(1),
			WithFileMaxBackups(3),
		)
		if err != nil {
			t.Fatalf("NewSinkFile failed: %v", err)
		}
		defer sinkFile.Close()
		attributes := WriteAttributes{
			typeData:   DataLog,
			typeFormat: FormatJson,
			typeLevel:  LevelInfo,
		}
		bigMessage := strings.Repeat("A", 512*1024)
		fields := []Field{String("message", bigMessage)}
		for i := 0; i < 2; i++ {
			_, err := sinkFile.WriteWithAttributes(attributes, fields)
			if err != nil {
				t.Fatalf("WriteWithAttributes #%d failed: %v", i, err)
			}
		}
		files, err := filepath.Glob(filepath.Join(tmpDir, "test*.log*"))
		if err != nil {
			t.Fatalf("Glob failed: %v", err)
		}
		if len(files) < 2 {
			t.Errorf("expected at least 2 files after rotation, got %d: %v", len(files), files)
		}
	})
	t.Run("ViaTelemetry", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "test.log")
		sinkFile, err := NewSinkFile(path)
		if err != nil {
			t.Fatalf("NewSinkFile failed: %v", err)
		}
		defer sinkFile.Close()
		telemetry := NewTelemetry(
			WithMode(ModeSync, sinkFile),
			WithFormat(FormatJson),
			WithLevel(LevelDebug),
		)
		defer telemetry.Close()
		telemetry.Info(DataLog,
			String("message", "hello from telemetry"),
			Int("user_id", 12345),
		)
		if err := sinkFile.Flush(); err != nil {
			t.Fatalf("Flush failed: %v", err)
		}
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		output := strings.TrimSpace(string(content))
		var record map[string]any
		if err := json.Unmarshal([]byte(output), &record); err != nil {
			t.Fatalf("output is not valid JSON: %v\noutput: %q", err, output)
		}
		if record["message"] != "hello from telemetry" {
			t.Errorf("message: expected 'hello from telemetry', got %v", record["message"])
		}
		if record["user_id"] != float64(12345) {
			t.Errorf("user_id: expected 12345, got %v", record["user_id"])
		}
		if record["level"] != "info" {
			t.Errorf("level: expected 'info', got %v", record["level"])
		}
	})
}
func Test_SinkHttp(t *testing.T) {
	var mutex sync.Mutex
	var receivedBody []byte
	var receivedMethod string
	var receivedHeaders http.Header
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()
		receivedMethod = r.Method
		receivedHeaders = r.Header.Clone()
		body, _ := io.ReadAll(r.Body)
		receivedBody = body
		r.Body.Close()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelDebug),
		WithHttpHeader("Content-Type", "application/json"),
		WithHttpMethod("POST"),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	fields := []Field{String("message", "test")}
	_, err := sinkHttp.WriteWithAttributes(attributes, fields)
	if err != nil {
		t.Fatalf("WriteWithAttributes failed: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	mutex.Lock()
	defer mutex.Unlock()
	if receivedMethod != "POST" {
		t.Errorf("Expected POST, got %s", receivedMethod)
	}
	if receivedHeaders.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type application/json, got %s", receivedHeaders.Get("Content-Type"))
	}
	var body map[string]interface{}
	if err := json.Unmarshal(receivedBody, &body); err != nil {
		t.Errorf("Failed to decode body: %v", err)
	}
	if body["message"] != "test" {
		t.Errorf("Expected message 'test', got %v", body["message"])
	}
}
func Test_SinkHttp_Batch(t *testing.T) {
	var (
		mutex    sync.Mutex
		requests [][]byte
	)
	batchInterval := 10 * time.Second
	batchSize := 3
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()
		mutex.Lock()
		requests = append(requests, body)
		mutex.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpBatch(batchSize, batchInterval),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	for i := 0; i < batchSize; i++ {
		fields := []Field{
			String("message", fmt.Sprintf("test-%d", i)),
			Int("count", i),
		}
		_, err := sinkHttp.WriteWithAttributes(attributes, fields)
		if err != nil {
			t.Fatalf("WriteWithAttributes failed: %v", err)
		}
	}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mutex.Lock()
		count := len(requests)
		mutex.Unlock()
		if count >= 1 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mutex.Lock()
	requestCount := len(requests)
	capturedRequests := make([][]byte, len(requests))
	copy(capturedRequests, requests)
	mutex.Unlock()
	if requestCount != 1 {
		t.Fatalf("expected 1 batch request, got %d", requestCount)
	}
	body := capturedRequests[0]
	lines := bytes.Split(bytes.TrimSpace(body), []byte{'\n'})
	if len(lines) != batchSize {
		t.Fatalf("expected %d records in batch, got %d: %s", batchSize, len(lines), body)
	}
	if bytes.Contains(body, []byte("\n\n")) {
		t.Errorf("body contains empty lines (not NDJSON): %q", body)
	}
	expectedCounts := map[int]bool{0: false, 1: false, 2: false}
	expectedMessages := map[string]bool{
		"test-0": false,
		"test-1": false,
		"test-2": false,
	}
	for _, line := range lines {
		var record map[string]any
		if err := json.Unmarshal(line, &record); err != nil {
			t.Fatalf("failed to unmarshal record %q: %v", line, err)
		}
		countFloat, ok := record["count"].(float64)
		if !ok {
			t.Errorf("record missing 'count': %v", record)
			continue
		}
		msg, ok := record["message"].(string)
		if !ok {
			t.Errorf("record missing 'message': %v", record)
		} else if _, exists := expectedMessages[msg]; !exists {
			t.Errorf("unexpected message %q in record: %v", msg, record)
		} else {
			expectedMessages[msg] = true
		}
		countInt := int(countFloat)
		if _, exists := expectedCounts[countInt]; !exists {
			t.Errorf("unexpected count %d in record: %v", countInt, record)
			continue
		}
		expectedCounts[countInt] = true
	}
	for count, found := range expectedCounts {
		if !found {
			t.Errorf("count %d not found in batch", count)
		}
	}
	for msg, found := range expectedMessages {
		if !found {
			t.Errorf("message %q not found in batch", msg)
		}
	}
}
func Test_SinkHttp_Circuit(t *testing.T) {
	newServer := func(behavior func(count int) int) (*httptest.Server, *atomic.Int32) {
		var count atomic.Int32
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := int(count.Add(1))
			if behavior(c) >= 400 {
				w.WriteHeader(behavior(c))
			} else {
				w.WriteHeader(http.StatusOK)
			}
		})), &count
	}
	t.Run("Close", func(t *testing.T) {
		srv, _ := newServer(func(c int) int {
			if c <= 2 {
				return 500
			}
			return 200
		})
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpCircuitBreaker(2, 50*time.Millisecond),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		sinkHttp.WriteWithAttributes(attributes, fields)
		time.Sleep(120 * time.Millisecond)
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitState.Load() != circuitStateClosed {
			t.Error("should be Closed")
		}
	})
	t.Run("Disabled", func(t *testing.T) {
		srv, cnt := newServer(func(int) int { return 500 })
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpDisabledCircuit(),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		for i := 0; i < 10; i++ {
			sinkHttp.WriteWithAttributes(attributes, fields)
		}
		if cnt.Load() != 10 {
			t.Errorf("requests = %d, want 10", cnt.Load())
		}
	})
	t.Run("HalfOpen", func(t *testing.T) {
		srv, _ := newServer(func(c int) int {
			return 500
		})
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpCircuitBreaker(2, 50*time.Millisecond),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		sinkHttp.WriteWithAttributes(attributes, fields)
		time.Sleep(120 * time.Millisecond)
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitState.Load() != circuitStateOpen {
			t.Error("should stay Open after HalfOpen failure")
		}
	})
	t.Run("HalfOpenOnlyOneProbe", func(t *testing.T) {
		var requestCount atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestCount.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpCircuitBreaker(2, 50*time.Millisecond),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitState.Load() != circuitStateOpen {
			t.Fatalf("should be Open, got %d", sinkHttp.circuitState.Load())
		}
		time.Sleep(120 * time.Millisecond)
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				sinkHttp.WriteWithAttributes(attributes, fields)
			}()
		}
		wg.Wait()
		if got := requestCount.Load(); got != 3 {
			t.Errorf("request count = %d, want 3 (2 failures + exactly 1 probe)", got)
		}
		if sinkHttp.circuitState.Load() != circuitStateOpen {
			t.Errorf("after failed probe: state = %d, want Open (%d)",
				sinkHttp.circuitState.Load(), circuitStateOpen)
		}
	})
	t.Run("HalfOpenRecovery", func(t *testing.T) {
		var requestCount atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c := requestCount.Add(1)
			if c <= 2 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpCircuitBreaker(2, 50*time.Millisecond),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitState.Load() != circuitStateOpen {
			t.Fatalf("after 2 failures: state = %d, want Open (%d)",
				sinkHttp.circuitState.Load(), circuitStateOpen)
		}
		time.Sleep(120 * time.Millisecond)
		_, err := sinkHttp.WriteWithAttributes(attributes, fields)
		if err != nil {
			t.Fatalf("probe request failed: %v", err)
		}
		if sinkHttp.circuitState.Load() != circuitStateClosed {
			t.Errorf("after successful probe: state = %d, want Closed (%d)",
				sinkHttp.circuitState.Load(), circuitStateClosed)
		}
		if got := requestCount.Load(); got != 3 {
			t.Errorf("request count = %d, want 3 (2 failures + 1 probe)", got)
		}
	})
	t.Run("Open", func(t *testing.T) {
		srv, cnt := newServer(func(int) int { return 500 })
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpCircuitBreaker(2, time.Hour),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitState.Load() != circuitStateOpen {
			t.Error("should be Open")
		}
		_, err := sinkHttp.WriteWithAttributes(attributes, fields)
		if !errors.Is(err, errSinkHttpCircuitBreakerOpen) {
			t.Error("should be blocked")
		}
		if cnt.Load() != 2 {
			t.Errorf("requests = %d, want 2", cnt.Load())
		}
	})
	t.Run("Reset", func(t *testing.T) {
		srv, _ := newServer(func(c int) int {
			if c == 1 {
				return 500
			}
			return 200
		})
		defer srv.Close()
		sinkHttp, errHttp := NewSinkHttp(srv.URL,
			WithHttpDisabledBatch(),
			WithHttpCircuitBreaker(5, time.Hour),
			WithHttpRetry(0, 0),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		attributes := WriteAttributes{
			typeLevel: LevelError,
			typeData:  DataLog,
		}
		fields := []Field{String("msg", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitFailures.Load() != 1 {
			t.Error("failures should be 1")
		}
		sinkHttp.WriteWithAttributes(attributes, fields)
		if sinkHttp.circuitFailures.Load() != 0 {
			t.Error("failures should be 0")
		}
		if sinkHttp.circuitState.Load() != circuitStateClosed {
			t.Error("state should be Closed")
		}
	})
}
func Test_SinkHttp_CloseDuringWrite(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(1 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpDisabledCircuit(),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	const (
		goroutines   = 50
		perGoroutine = 50
		totalWrites  = goroutines * perGoroutine
	)
	var (
		wg            sync.WaitGroup
		successWrites atomic.Int64
		closedErrors  atomic.Int64
		otherErrors   atomic.Int64
	)
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perGoroutine; j++ {
				attributes := WriteAttributes{
					typeData:  DataLog,
					typeLevel: LevelInfo,
				}
				fields := []Field{
					String("message", fmt.Sprintf("test-%d-%d", id, j)),
					Int("id", id),
					Int("j", j),
				}
				_, err := sinkHttp.WriteWithAttributes(attributes, fields)
				switch {
				case err == nil:
					successWrites.Add(1)
				case errors.Is(err, errSinkHttpClosed):
					closedErrors.Add(1)
				default:
					otherErrors.Add(1)
					t.Logf("unexpected error: %v", err)
				}
			}
		}(i)
	}
	time.Sleep(10 * time.Millisecond)
	if err := sinkHttp.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("goroutines did not finish after Close — possible deadlock")
	}
	success := successWrites.Load()
	closed := closedErrors.Load()
	other := otherErrors.Load()
	if success == 0 || closed == 0 || other != 0 || int64(totalWrites) != success+closed+other {
		t.Logf("success: %d, closed: %d, other errors: %d (total: %d)", success, closed, other, totalWrites)
	}
	if success == 0 {
		t.Error("expected some successful writes before Close, got 0")
	}
	if closed == 0 {
		t.Error("expected some writes to be rejected after Close, got 0")
	}
	if other != 0 {
		t.Errorf("expected 0 unexpected errors, got %d", other)
	}
	if int64(totalWrites) != success+closed+other {
		t.Errorf("total mismatch: %d != %d + %d + %d",
			totalWrites, success, closed, other)
	}
}
func Test_SinkHttp_Deduplication(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		var mutex sync.Mutex
		var requestCount int
		deduplication := 1 * time.Second
		shortDelay := 10 * time.Millisecond
		mediumDelay := 100 * time.Millisecond
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mutex.Lock()
			requestCount++
			mutex.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkHttp, errHttp := NewSinkHttp(server.URL,
			WithHttpDedupWindow(deduplication),
			WithHttpDisabledBatch(),
			WithHttpFilterLevel(LevelDebug),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeData:  DataLog,
			typeLevel: LevelInfo,
		}
		fields := []Field{String("message", "test")}
		sinkHttp.WriteWithAttributes(attributes, fields)
		time.Sleep(shortDelay)
		sinkHttp.WriteWithAttributes(attributes, fields)
		time.Sleep(mediumDelay)
		mutex.Lock()
		count := requestCount
		mutex.Unlock()
		if count != 1 {
			t.Errorf("Expected 1 request (deduplication), got %d", count)
		}
	})
	t.Run("MaxSize", func(t *testing.T) {
		var mutex sync.Mutex
		var requestCount int
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mutex.Lock()
			requestCount++
			mutex.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkHttp, errHttp := NewSinkHttp(server.URL,
			WithHttpDedupWindow(1*time.Second),
			WithHttpDedupWindowMaxSize(2),
			WithHttpDisabledBatch(),
			WithHttpFilterLevel(LevelDebug),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeData:  DataLog,
			typeLevel: LevelInfo,
		}
		for i := 0; i < 5; i++ {
			fields := []Field{String("message", fmt.Sprintf("test-%d", i))}
			sinkHttp.WriteWithAttributes(attributes, fields)
		}
		time.Sleep(50 * time.Millisecond)
		mutex.Lock()
		count := requestCount
		mutex.Unlock()
		if count != 5 {
			t.Errorf("Expected 5 requests (all unique), got %d", count)
		}
	})
}
func Test_SinkHttp_RateLimit(t *testing.T) {
	var mutex sync.Mutex
	attempt := 0
	backoff := 100 * time.Millisecond
	retryMax := 2
	retryAfterSeconds := 1
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		attempt++
		mutex.Unlock()
		if attempt == 1 {
			w.Header().Set("Retry-After", strconv.Itoa(retryAfterSeconds))
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	start := time.Now()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelDebug),
		WithHttpRetry(retryMax, backoff),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	fields := []Field{String("message", "test")}
	_, err := sinkHttp.WriteWithAttributes(attributes, fields)
	if err != nil {
		t.Fatalf("WriteWithAttributes failed: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	elapsed := time.Since(start)
	expectedDuration := time.Duration(retryAfterSeconds) * time.Second
	mutex.Lock()
	finalAttempt := attempt
	mutex.Unlock()
	if finalAttempt != 2 {
		t.Errorf("Expected 2 attempts, got %d", attempt)
	}
	if elapsed < expectedDuration {
		t.Errorf("Expected to wait at least 1 second due to Retry-After, got %v", elapsed)
	}
}
func Test_SinkHttp_Retry(t *testing.T) {
	attempt := 0
	backoff := 10 * time.Millisecond
	retry := 3
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempt++
		if attempt < retry {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelDebug),
		WithHttpRetry(retry, backoff),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	fields := []Field{String("message", "test")}
	sinkHttp.WriteWithAttributes(attributes, fields)
	if attempt != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempt)
	}
}
func Test_SinkHttp_Sampling(t *testing.T) {
	var mutex sync.Mutex
	var requestCount int
	counts := 100
	rate := int32(10)
	expected := counts / int(rate)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requestCount++
		mutex.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelDebug),
		WithHttpSampleRate(rate),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	fields := []Field{String("message", "test")}
	for i := 0; i < counts; i++ {
		sinkHttp.WriteWithAttributes(attributes, fields)
	}
	time.Sleep(100 * time.Millisecond)
	mutex.Lock()
	count := requestCount
	mutex.Unlock()
	if count != expected {
		t.Errorf("Expected exactly %d requests (deterministic sampling), got %d",
			expected, count)
	}
}
func Test_SinkHttp_Stress_ConcurrentWrite(t *testing.T) {
	var (
		mutex        sync.Mutex
		requestCount int
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		requestCount++
		mutex.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpDisabledCircuit(),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	const (
		goroutines   = 100
		perGoroutine = 100
	)
	var wg sync.WaitGroup
	wg.Add(goroutines)
	var writeErrors atomic.Int64
	for i := 0; i < goroutines; i++ {
		go func(id int) {
			defer wg.Done()
			for j := 0; j < perGoroutine; j++ {
				fields := []Field{
					String("message", fmt.Sprintf("test-%d-%d", id, j)),
					Int("id", id),
					Int("j", j),
				}
				if _, err := sinkHttp.WriteWithAttributes(attributes, fields); err != nil {
					writeErrors.Add(1)
				}
			}
		}(i)
	}
	wg.Wait()
	if n := writeErrors.Load(); n != 0 {
		t.Errorf("unexpected write errors: %d", n)
	}
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		mutex.Lock()
		count := requestCount
		mutex.Unlock()
		if count >= goroutines*perGoroutine {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	mutex.Lock()
	finalCount := requestCount
	mutex.Unlock()
	if finalCount != goroutines*perGoroutine {
		t.Errorf("expected %d requests, got %d", goroutines*perGoroutine, finalCount)
	}
}
func Test_SinkHttp_Stress_BatchTickerStress(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpBatch(10, 100*time.Millisecond),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	for i := 0; i < 100; i++ {
		WithHttpBatch(10, time.Duration(50+i)*time.Millisecond)(sinkHttp)
	}
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	fields := []Field{String("message", "test")}
	_, err := sinkHttp.WriteWithAttributes(attributes, fields)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	time.Sleep(300 * time.Millisecond)
	sinkHttp.batchMutex.Lock()
	ticker := sinkHttp.batchTicker
	sinkHttp.batchMutex.Unlock()
	if ticker == nil {
		t.Error("ticker is nil after stress")
	}
}
func Test_SinkHttp_Stress_BatchToggle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpBatch(10, 50*time.Millisecond),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	fields := []Field{String("message", "test")}
	sinkHttp.WriteWithAttributes(attributes, fields)
	WithHttpDisabledBatch()(sinkHttp)
	sinkHttp.WriteWithAttributes(attributes, fields)
	WithHttpBatch(5, 50*time.Millisecond)(sinkHttp)
	for i := 0; i < 5; i++ {
		sinkHttp.WriteWithAttributes(attributes, fields)
	}
	time.Sleep(200 * time.Millisecond)
	sinkHttp.batchMutex.Lock()
	ticker := sinkHttp.batchTicker
	sinkHttp.batchMutex.Unlock()
	if ticker == nil {
		t.Error("ticker should be set")
	}
}
func Test_SinkHttp_Stress_CircuitStuckProbe(t *testing.T) {
	var requestCount atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount.Add(1)
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpCircuitBreaker(2, 50*time.Millisecond),
		WithHttpRetry(0, 0),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeLevel: LevelError,
		typeData:  DataLog,
	}
	fields := []Field{String("msg", "test")}
	sinkHttp.WriteWithAttributes(attributes, fields)
	sinkHttp.WriteWithAttributes(attributes, fields)
	if sinkHttp.circuitState.Load() != circuitStateOpen {
		t.Fatalf("should be Open, got %d", sinkHttp.circuitState.Load())
	}
	time.Sleep(60 * time.Millisecond)
	done := make(chan struct{})
	go func() {
		defer close(done)
		sinkHttp.WriteWithAttributes(attributes, fields)
	}()
	deadline := time.Now().Add(500 * time.Millisecond)
	for sinkHttp.circuitHalfOpenProbeInFlight.Load() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if sinkHttp.circuitHalfOpenProbeInFlight.Load() {
		t.Error("probe should be reset after timeout")
	}
	<-done
}
func Test_SinkHttp_Stress_CircuitToggle(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpDisabledBatch(),
		WithHttpCircuitBreaker(2, 50*time.Millisecond),
		WithHttpRetry(0, 0),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeLevel: LevelError,
		typeData:  DataLog,
	}
	fields := []Field{String("msg", "test")}
	sinkHttp.WriteWithAttributes(attributes, fields)
	sinkHttp.WriteWithAttributes(attributes, fields)
	if sinkHttp.circuitState.Load() != circuitStateOpen {
		t.Fatal("should be Open")
	}
	WithHttpDisabledCircuit()(sinkHttp)
	if sinkHttp.circuitState.Load() != circuitStateClosed {
		t.Error("state should be Closed after disable")
	}
	if sinkHttp.circuitFailures.Load() != 0 {
		t.Error("failures should be 0")
	}
	_, err := sinkHttp.WriteWithAttributes(attributes, fields)
	if errors.Is(err, errSinkHttpCircuitBreakerOpen) {
		t.Error("circuit breaker should be disabled")
	}
}
func Test_SinkHttp_Stress_Deduplication_EvictionStress(t *testing.T) {
	t.Run("SizeEviction", func(t *testing.T) {
		var (
			mutex        sync.Mutex
			requestCount int
		)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mutex.Lock()
			requestCount++
			mutex.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		const (
			maxSize    = 100
			totalWrite = 1200
		)
		sinkHttp, errHttp := NewSinkHttp(server.URL,
			WithHttpDedupWindow(1*time.Hour),
			WithHttpDedupWindowMaxSize(maxSize),
			WithHttpDisabledBatch(),
			WithHttpDisabledCircuit(),
			WithHttpFilterLevel(LevelDebug),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeData:  DataLog,
			typeLevel: LevelInfo,
		}
		for i := 0; i < totalWrite; i++ {
			fields := []Field{String("message", fmt.Sprintf("unique-%d", i))}
			sinkHttp.WriteWithAttributes(attributes, fields)
		}
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			if sinkHttp.dedupCacheCount.Load() <= maxSize {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		cacheSize := sinkHttp.dedupCacheCount.Load()
		if cacheSize > maxSize {
			t.Errorf("dedupCacheCount = %d, want <= %d after size-based eviction",
				cacheSize, maxSize)
		}
		if cacheSize == 0 {
			t.Error("dedupCacheCount = 0 — eviction removed everything (unexpected)")
		}
	})
	t.Run("TTLEviction", func(t *testing.T) {
		var (
			mutex        sync.Mutex
			requestCount int
		)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mutex.Lock()
			requestCount++
			mutex.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkHttp, errHttp := NewSinkHttp(server.URL,
			WithHttpDedupWindow(100*time.Millisecond),
			WithHttpDedupWindowMaxSize(10),
			WithHttpDisabledBatch(),
			WithHttpDisabledCircuit(),
			WithHttpFilterLevel(LevelDebug),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeData:  DataLog,
			typeLevel: LevelInfo,
		}
		for i := 0; i < 50; i++ {
			fields := []Field{String("message", fmt.Sprintf("unique-%d", i))}
			sinkHttp.WriteWithAttributes(attributes, fields)
		}
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if sinkHttp.dedupCacheCount.Load() == 0 {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		cacheSize := sinkHttp.dedupCacheCount.Load()
		if cacheSize != 0 {
			t.Errorf("dedupCacheCount = %d, want 0 after TTL eviction", cacheSize)
		}
	})
	t.Run("UniqueInWindow", func(t *testing.T) {
		var (
			mutex        sync.Mutex
			requestCount int
		)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mutex.Lock()
			requestCount++
			mutex.Unlock()
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()
		sinkHttp, errHttp := NewSinkHttp(server.URL,
			WithHttpDedupWindow(500*time.Millisecond),
			WithHttpDisabledBatch(),
			WithHttpDisabledCircuit(),
			WithHttpFilterLevel(LevelDebug),
		)
		if errHttp != nil {
			t.Fatal(errHttp)
		}
		defer sinkHttp.Close()
		attributes := WriteAttributes{
			typeData:  DataLog,
			typeLevel: LevelInfo,
		}
		for i := 0; i < 100; i++ {
			fields := []Field{String("message", fmt.Sprintf("unique-%d", i))}
			sinkHttp.WriteWithAttributes(attributes, fields)
		}
		time.Sleep(100 * time.Millisecond)
		mutex.Lock()
		count := requestCount
		mutex.Unlock()
		if count != 100 {
			t.Errorf("expected 100 requests, got %d", count)
		}
		cacheSize := sinkHttp.dedupCacheCount.Load()
		if cacheSize != 100 {
			t.Errorf("dedupCacheCount = %d, want 100 (TTL not yet triggered)", cacheSize)
		}
	})
}
func Test_SinkHttp_Stress_LongRun(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping long run test in short mode")
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkHttp, errHttp := NewSinkHttp(server.URL,
		WithHttpBatch(10, 50*time.Millisecond),
		WithHttpDedupWindow(100*time.Millisecond),
		WithHttpCircuitBreaker(10, 100*time.Millisecond),
		WithHttpFilterLevel(LevelDebug),
	)
	if errHttp != nil {
		t.Fatal(errHttp)
	}
	defer sinkHttp.Close()
	attributes := WriteAttributes{
		typeData:  DataLog,
		typeLevel: LevelInfo,
	}
	deadline := time.Now().Add(5 * time.Second)
	var count atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for time.Now().Before(deadline) {
				fields := []Field{
					String("message", "test-"+strconv.Itoa(id)),
					Int("id", id),
				}
				sinkHttp.WriteWithAttributes(attributes, fields)
				count.Add(1)
			}
		}(i)
	}
	wg.Wait()
	t.Logf("wrote %d messages in 5 seconds", count.Load())
	if count.Load() == 0 {
		t.Error("expected messages to be written")
	}
	if sinkHttp.closed {
		t.Error("sink should not be closed")
	}
}
func Test_SinkS3(t *testing.T) {
	var mu sync.Mutex
	var gotAuth, gotPath string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		body, err := io.ReadAll(r.Body)
		if err != nil {
			mu.Unlock()
			t.Errorf("failed to read body: %v", err)
			return
		}
		gotBody = body
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkS3, errS3 := NewSinkS3(server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
		WithS3Batch(1, 0),
		WithS3Gzip(false),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	_, err := sinkS3.WriteWithAttributes(
		WriteAttributes{typeData: DataLog, typeLevel: LevelError},
		[]Field{
			String("environment", "production"),
			String("service", "test-service"),
			String("message", "test"),
		},
	)
	if err != nil {
		t.Fatalf("WriteWithAttributes: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		done := len(gotBody) > 0
		mu.Unlock()
		if done {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timeout waiting for S3 PUT")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.HasPrefix(gotAuth, "AWS4-HMAC-SHA256 Credential=AKID/") {
		t.Errorf("unexpected Authorization: %q", gotAuth)
	}
	if !strings.Contains(gotAuth, "/us-east-1/s3/aws4_request") {
		t.Errorf("Authorization missing scope: %q", gotAuth)
	}
	if !strings.HasPrefix(gotPath, "/my-bucket/") {
		t.Errorf("expected path-style, got %q", gotPath)
	}
	if !strings.HasSuffix(gotPath, ".jsonl") {
		t.Errorf("expected .jsonl suffix, got %q", gotPath)
	}
	var rec map[string]any
	if err := json.Unmarshal(gotBody, &rec); err != nil {
		t.Fatalf("body is not valid JSON: %v (body=%q)", err, string(gotBody))
	}
	if rec["message"] != "test" {
		t.Errorf("message mismatch: %v", rec["message"])
	}
}
func Test_SinkS3_Cloud(t *testing.T) {
	bucket := os.Getenv("S3_SUPABASE_BUCKET")
	endPoint := os.Getenv("S3_SUPABASE_ENDPOINT")
	region := os.Getenv("S3_SUPABASE_REGION")
	accessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
	secretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
	if endPoint == "" || bucket == "" || accessKey == "" || secretKey == "" || region == "" {
		t.Skip("S3_SUPABASE_ENDPOINT, S3_SUPABASE_REGION, S3_SUPABASE_BUCKET, S3_SUPABASE_ACCESSKEY, S3_SUPABASE_SECRETKEY not set — skipping integration test")
	}
	sinkS3, errS3 := NewSinkS3(endPoint, region, bucket, accessKey, secretKey,
		WithS3Batch(1, 0),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, sinkS3),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataLog,
		String("service", "test-service"),
		String("message", "s3 integration test"),
	)
}
func Test_SinkS3_Batch(t *testing.T) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var lines [][]byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read body: %v", err)
			return
		}
		mu.Lock()
		lines = bytes.Split(raw, []byte{'\n'})
		mu.Unlock()
		wg.Done()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkS3, errS3 := NewSinkS3(server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
		WithS3Batch(3, 0),
		WithS3Gzip(false),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	wg.Add(1)
	for i := 0; i < 3; i++ {
		_, err := sinkS3.WriteWithAttributes(
			WriteAttributes{typeData: DataLog, typeLevel: LevelInfo},
			[]Field{String("message", "batch-test")},
		)
		if err != nil {
			t.Fatalf("WriteWithAttributes: %v", err)
		}
	}
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for batch flush")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(lines) != 3 {
		t.Errorf("expected 3 lines, got %d", len(lines))
	}
}
func Test_SinkS3_Circuit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	sinkS3, errS3 := NewSinkS3(server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
		WithS3Batch(1, 1*time.Millisecond),
		WithS3CircuitBreaker(2, 10*time.Second),
		WithS3Gzip(false),
		WithS3Retry(0, 0),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	for i := 0; i < 2; i++ {
		_, _ = sinkS3.WriteWithAttributes(
			WriteAttributes{typeData: DataLog, typeLevel: LevelError},
			[]Field{String("message", "cb-test")},
		)
		time.Sleep(200 * time.Millisecond)
	}
	deadline := time.Now().Add(2 * time.Second)
	for sinkS3.stats.CircuitState() != circuitStateOpen {
		if time.Now().After(deadline) {
			t.Fatalf("circuit did not open, state=%d", sinkS3.stats.CircuitState())
		}
		time.Sleep(10 * time.Millisecond)
	}
	before := sinkS3.stats.CircuitBlockedTotal()
	_, _ = sinkS3.WriteWithAttributes(
		WriteAttributes{typeData: DataLog, typeLevel: LevelError},
		[]Field{String("message", "cb-test")},
	)
	deadline = time.Now().Add(2 * time.Second)
	for sinkS3.stats.CircuitBlockedTotal() == before {
		if time.Now().After(deadline) {
			t.Fatalf("circuit did not block, blocked=%d", sinkS3.stats.CircuitBlockedTotal())
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func Test_SinkS3_Gzip(t *testing.T) {
	var mu sync.Mutex
	var gotBody []byte
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("failed to read body: %v", err)
			return
		}
		mu.Lock()
		gotPath = r.URL.Path
		gotBody = body
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkS3, errS3 := NewSinkS3(server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
		WithS3Batch(1, 0),
		WithS3Gzip(true),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	_, err := sinkS3.WriteWithAttributes(
		WriteAttributes{typeData: DataLog, typeLevel: LevelError},
		[]Field{String("message", "gzip-test")},
	)
	if err != nil {
		t.Fatalf("WriteWithAttributes: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		mu.Lock()
		done := len(gotBody) > 0
		mu.Unlock()
		if done {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timeout waiting for S3 PUT")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if !strings.HasSuffix(gotPath, ".jsonl.gz") {
		t.Errorf("expected .jsonl.gz, got %q", gotPath)
	}
	zr, err := gzip.NewReader(bytes.NewReader(gotBody))
	if err != nil {
		t.Fatalf("body is not gzip: %v", err)
	}
	plain, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gzip read: %v", err)
	}
	var rec map[string]any
	if err := json.Unmarshal(plain, &rec); err != nil {
		t.Fatalf("decompressed body is not valid JSON: %v", err)
	}
	if rec["message"] != "gzip-test" {
		t.Errorf("message mismatch: %v", rec["message"])
	}
}
func Test_SinkS3_ObjectKey(t *testing.T) {
	sinkS3, errS3 := NewSinkS3("https://s3.us-east-1.amazonaws.com", "us-east-1", "my-bucket", "AKID", "SECRET",
		WithS3Prefix("logs"),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	key := sinkS3.objectKey(1)
	if !strings.HasPrefix(key, "logs/") {
		t.Errorf("expected prefix logs/, got %q", key)
	}
	if !strings.HasSuffix(key, ".jsonl") {
		t.Errorf("expected .jsonl, got %q", key)
	}
}
func Test_SinkS3_ObjectURLPathStyle(t *testing.T) {
	sinkS3, errS3 := NewSinkS3("https://minio:9000", "us-east-1", "my-bucket", "AKID", "SECRET")
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	url := sinkS3.objectURL("k")
	if !strings.HasPrefix(url, "https://minio:9000/my-bucket/") {
		t.Errorf("expected path-style, got %q", url)
	}
}
func Test_SinkS3_Retry(t *testing.T) {
	var attempts atomic.Int32
	var wg sync.WaitGroup
	wg.Add(1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		defer wg.Done()
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	sinkS3, errS3 := NewSinkS3(server.URL, "us-east-1", "my-bucket", "AKID", "SECRET",
		WithS3Batch(1, 0),
		WithS3DisabledCircuit(),
		WithS3Gzip(false),
		WithS3Retry(3, 10*time.Millisecond),
	)
	if errS3 != nil {
		t.Fatalf("NewSinkS3: %v", errS3)
	}
	defer sinkS3.Close()
	_, err := sinkS3.WriteWithAttributes(
		WriteAttributes{typeData: DataLog, typeLevel: LevelError},
		[]Field{String("message", "retry-test")},
	)
	if err != nil {
		t.Fatalf("WriteWithAttributes: %v", err)
	}
	wg.Wait()
	if got := attempts.Load(); got < 3 {
		t.Errorf("expected at least 3 attempts, got %d", got)
	}
}
func Test_TeeSink(t *testing.T) {
	var (
		mu     sync.Mutex
		got    = map[string]int{}
		bodies = map[string][]byte{}
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		got[r.URL.Path]++
		bodies[r.URL.Path] = body
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	sinkLogs, err := NewSinkHttp(srv.URL+"/v1/logs",
		WithHttpDisabledBatch(),
	)
	if err != nil {
		t.Fatalf("NewSinkHttp(logs): %v", err)
	}
	sinkMetrics, err := NewSinkHttp(srv.URL+"/v1/metrics",
		WithHttpDisabledBatch(),
	)
	if err != nil {
		t.Fatalf("NewSinkHttp(metrics): %v", err)
	}
	sinkTraces, err := NewSinkHttp(srv.URL+"/v1/traces",
		WithHttpDisabledBatch(),
	)
	if err != nil {
		t.Fatalf("NewSinkHttp(traces): %v", err)
	}
	teeSink := NewTeeSink(sinkLogs, sinkMetrics, sinkTraces)
	defer teeSink.Close()
	telemetry := NewTelemetry(
		WithMode(ModeSync, teeSink),
		WithFormat(FormatJson),
	)
	defer telemetry.Close()
	telemetry.Error(DataLog,
		String("service", "test-service-loki"),
		String("message", "test log"),
	)
	telemetry.Error(DataMetric,
		String("service", "test-service-prometheus"),
		String("name", "http_requests_total"),
		String("type", "counter"),
		Float64("value", 42.0),
	)
	telemetry.Error(DataTrace,
		String("service", "test-service-tempo"),
		String("name", "test"),
		Kind(KindServer),
		Duration("duration", 150*time.Millisecond),
		String("status", "OK"),
	)
	mu.Lock()
	defer mu.Unlock()
	for path, want := range map[string]int{
		"/v1/logs":    1,
		"/v1/metrics": 1,
		"/v1/traces":  1,
	} {
		if got[path] != want {
			t.Errorf("path %s: got %d requests, want %d", path, got[path], want)
		}
	}
	for path, body := range bodies {
		if len(body) == 0 {
			t.Errorf("path %s: empty body", path)
		}
	}
}
func Test_TeeSink_Stress_CloseIdempotent(t *testing.T) {
	var closeCount atomic.Int32
	fake := &fakeCloser{closeCount: &closeCount}
	tee := NewTeeSink(fake)
	err1 := tee.Close()
	err2 := tee.Close()
	if err1 != nil {
		t.Errorf("first Close: %v", err1)
	}
	if err2 != nil {
		t.Errorf("second Close: %v", err2)
	}
	if closeCount.Load() != 1 {
		t.Errorf("Close called %d times, want 1", closeCount.Load())
	}
}
func Test_TeeSink_Stress_ReplaceDoesNotClose(t *testing.T) {
	var closeCount atomic.Int32
	fake := &fakeCloser{closeCount: &closeCount}
	tee := NewTeeSink(fake)
	defer tee.Close()

	tee.Replace(0, &bytes.Buffer{})

	if closeCount.Load() != 0 {
		t.Errorf("Replace should not close old writer, closed %d times", closeCount.Load())
	}
}

// Private structures
type fakeCloser struct {
	closeCount *atomic.Int32
}

// Private functions
func loadEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		if key == "" {
			continue
		}
		value := strings.TrimSpace(parts[1])
		if i := strings.Index(value, " #"); i != -1 {
			value = strings.TrimSpace(value[:i])
		}
		value = strings.Trim(value, `"'`)
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		os.Setenv(key, value)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "ulog: error reading .env: %v\n", err)
	}
}
func checkExtractor(t *testing.T, elem struct {
	name      string
	keys      []string
	context   context.Context
	want      map[string]string
	shouldAdd bool
}, output string) {
	t.Helper()
	if elem.shouldAdd {
		for key, value := range elem.want {
			if !strings.Contains(output, key) {
				t.Errorf("extractor with keys %v: expected field %q not found in output: %s",
					elem.keys, key, output)
			}
			if !strings.Contains(output, value) {
				t.Errorf("extractor with keys %v: expected value %q for key %q not found in output: %s",
					elem.keys, value, key, output)
			}
		}
	} else {
		for _, key := range elem.keys {
			if strings.Contains(output, key) {
				t.Errorf("extractor with keys %v: unexpected field %q found in output: %s",
					elem.keys, key, output)
			}
		}
		if elem.keys == nil && strings.Contains(output, "trace_id") {
			t.Errorf("extractor with nil keys: unexpected field 'trace_id' found in output: %s", output)
		}
	}
}
func checkFieldBool(t *testing.T, field Field, val bool) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldBool {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueBool != val {
		t.Errorf("Expected valueBool, got %v", field.valueBool)
	}
}
func checkFieldBools(t *testing.T, field Field, vals []bool) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldBools {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueBools) != len(vals) {
		t.Errorf("Expected valueBools, got %v", len(field.valueBools))
	}
}
func checkFieldDuration(t *testing.T, field Field, val time.Duration) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldDuration {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueDuration != val {
		t.Errorf("Expected valueDuration, got %v", field.valueDuration)
	}
}
func checkFieldDurations(t *testing.T, field Field, vals []time.Duration) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldDurations {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueDurations) != len(vals) {
		t.Errorf("Expected valueDurations, got %v", field.valueDurations)
	}
}
func checkFieldError(t *testing.T, field Field, val error) {
	t.Helper()
	if field.nameKey != "error" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldString {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueString != val.Error() {
		t.Errorf("Expected valueString, got %v", field.valueString)
	}
}
func checkFieldErrors(t *testing.T, field Field, vals []error) {
	t.Helper()
	if field.nameKey != "errors" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldStrings {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueStrings) != len(vals) {
		t.Errorf("Expected valueStrings, got %v", field.valueStrings)
	}
}
func checkFieldFloat64(t *testing.T, field Field, val float64) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldFloat64 {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueFloat64 != val {
		t.Errorf("Expected valueFloat64, got %v", field.valueFloat64)
	}
}
func checkFieldFloats64(t *testing.T, field Field, vals []float64) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldFloats64 {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueFloats64) != len(vals) {
		t.Errorf("Expected valueFloats64, got %v", field.valueFloats64)
	}
}
func checkFieldInt(t *testing.T, field Field, val int) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldInt {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueInt != val {
		t.Errorf("Expected valueInt, got %v", field.valueInt)
	}
}
func checkFieldInts(t *testing.T, field Field, vals []int) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldInts {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueInts) != len(vals) {
		t.Errorf("Expected valueInts, got %v", field.valueInts)
	}
}
func checkFieldInt64(t *testing.T, field Field, val int64) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldInt64 {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueInt64 != val {
		t.Errorf("Expected valueInt64, got %v", field.valueInt64)
	}
}
func checkFieldInts64(t *testing.T, field Field, vals []int64) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldInts64 {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueInts64) != len(vals) {
		t.Errorf("Expected valueInts64, got %v", field.valueInts64)
	}
}
func checkFieldString(t *testing.T, field Field, val string) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldString {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueString != val {
		t.Errorf("Expected valueString, got %v", field.valueString)
	}
}
func checkFieldStrings(t *testing.T, field Field, vals []string) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldStrings {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueStrings) != len(vals) {
		t.Errorf("Expected valueStrings, got %v", field.valueStrings)
	}
}
func checkFieldTime(t *testing.T, field Field, val time.Time) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldTime {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if field.valueTime != val {
		t.Errorf("Expected valueTime, got %v", field.valueTime)
	}
}
func checkFieldTimes(t *testing.T, field Field, vals []time.Time) {
	t.Helper()
	if field.nameKey != "test" {
		t.Errorf("Expected nameKey, got '%s'", field.nameKey)
	}
	if field.typeValue != FieldTimes {
		t.Errorf("Expected typeValue, got %d", field.typeValue)
	}
	if len(field.valueTimes) != len(vals) {
		t.Errorf("Expected valueTimes, got %v", field.valueTimes)
	}
}
func checkTheme(t *testing.T, level, expectedPrefix string, elem struct {
	name        string
	theme       TypeTheme
	callerColor string
	dataColor   string
	prefixDebug string
	prefixError string
	prefixFatal string
	prefixInfo  string
	prefixWarn  string
	reset       string
}, output string) {
	t.Helper()
	if !strings.Contains(output, elem.callerColor) && level == "DEBUG" {
		t.Errorf("%s: expected prefix %q not found in %q", level, elem.callerColor, output)
	}
	if !strings.Contains(output, expectedPrefix) {
		t.Errorf("%s: expected prefix %q not found in %q", level, expectedPrefix, output)
	}
	if !strings.Contains(output, elem.dataColor) {
		t.Errorf("%s: expected data color %q not found", level, elem.dataColor)
	}
	if !strings.Contains(output, elem.reset) {
		t.Errorf("%s: expected data color %q not found", level, elem.reset)
	}
}
func testDebug(telemetry Telemetry) {
	telemetry.Debug(DataLog, String("message", "test debug text"))
}
func testDebugWithContext(telemetry Telemetry) {
	telemetry.DebugWithContext(context.Background(), DataLog, String("message", "test debug text"))
}
func testError(telemetry Telemetry) {
	telemetry.Error(DataLog, String("message", "test error text"))
}
func testErrorWithContext(telemetry Telemetry) {
	telemetry.ErrorWithContext(context.Background(), DataLog, String("message", "test error text"))
}
func testFatal(telemetry Telemetry) {
	oldExit := osExit
	osExit = func(int) {}
	defer func() { osExit = oldExit }()
	telemetry.Fatal(DataLog, String("message", "test fatal text"))
}
func testFatalWithContext(telemetry Telemetry) {
	oldExit := osExit
	osExit = func(int) {}
	defer func() { osExit = oldExit }()
	telemetry.FatalWithContext(context.Background(), DataLog, String("message", "test fatal text"))
}
func testInfo(telemetry Telemetry) {
	telemetry.Info(DataLog, String("message", "test info text"))
}
func testInfoWithContext(telemetry Telemetry) {
	telemetry.InfoWithContext(context.Background(), DataLog, String("message", "test info text"))
}
func testWarn(telemetry Telemetry) {
	telemetry.Warn(DataLog, String("message", "test warn text"))
}
func testWarnWithContext(telemetry Telemetry) {
	telemetry.WarnWithContext(context.Background(), DataLog, String("message", "test warn text"))
}
func protobufAll(b []byte, field int) ([][]byte, error) {
	var out [][]byte
	err := protobufScan(b, func(f, w int, p []byte) error {
		if f == field {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}
func protobufFirst(b []byte, field int) ([]byte, int, error) {
	var found []byte
	var fwire int
	var have bool
	err := protobufScan(b, func(f, w int, p []byte) error {
		if f == field && !have {
			found, fwire, have = p, w, true
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	if !have {
		return nil, 0, fmt.Errorf("field %d not found", field)
	}
	return found, fwire, nil
}
func protobufUint32(p []byte) uint32 { return binary.LittleEndian.Uint32(p) }
func protobufUint64(p []byte) uint64 { return binary.LittleEndian.Uint64(p) }
func protobufKeyValue(b []byte) (string, string, error) {
	kp, _, err := protobufFirst(b, 1)
	if err != nil {
		return "", "", fmt.Errorf("key: %w", err)
	}
	vp, _, err := protobufFirst(b, 2)
	if err != nil {
		return "", "", fmt.Errorf("value: %w", err)
	}
	sv, _, err := protobufFirst(vp, 1)
	if err != nil {
		return "", "", fmt.Errorf("string_value: %w", err)
	}
	return string(kp), string(sv), nil
}
func protobufScan(b []byte, fn func(field, wire int, payload []byte) error) error {
	for len(b) > 0 {
		key, n := binary.Uvarint(b)
		if n <= 0 {
			return fmt.Errorf("bad tag")
		}
		b = b[n:]
		field, wire := int(key>>3), int(key&7)
		switch wire {
		case 0:
			_, n := binary.Uvarint(b)
			if n <= 0 {
				return fmt.Errorf("bad varint (field %d)", field)
			}
			if err := fn(field, wire, b[:n]); err != nil {
				return err
			}
			b = b[n:]
		case 1:
			if len(b) < 8 {
				return fmt.Errorf("truncated fixed64 (field %d)", field)
			}
			if err := fn(field, wire, b[:8]); err != nil {
				return err
			}
			b = b[8:]
		case 2:
			l, n := binary.Uvarint(b)
			if n <= 0 || uint64(len(b)-n) < l {
				return fmt.Errorf("bad length (field %d)", field)
			}
			if err := fn(field, wire, b[n:n+int(l)]); err != nil {
				return err
			}
			b = b[n+int(l):]
		case 5:
			if len(b) < 4 {
				return fmt.Errorf("truncated fixed32 (field %d)", field)
			}
			if err := fn(field, wire, b[:4]); err != nil {
				return err
			}
			b = b[4:]
		default:
			return fmt.Errorf("unsupported wire type %d (field %d)", wire, field)
		}
	}
	return nil
}
func protobufVarintVal(p []byte) uint64 { v, _ := binary.Uvarint(p); return v }
func writeBody(t *testing.T, rawBody []byte) {
	t.Helper()
	var debugBody = false
	if !debugBody {
		return
	}
	t.Logf("Body (raw): %s", string(rawBody))
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, rawBody, "", "  "); err == nil {
		t.Logf("Body (pretty):\n%s", prettyJSON.String())
	}
}

// Private methods
func (fakeCloser *fakeCloser) Close() error {
	fakeCloser.closeCount.Add(1)
	return nil
}
func (*fakeCloser) Write(p []byte) (int, error) { return len(p), nil }
