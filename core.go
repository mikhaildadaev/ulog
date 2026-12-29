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
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"
	"time"
)

// Public types
type TypeData int
type TypeField int
type TypeFormat int
type TypeKind int
type TypeLevel int
type TypeMode int
type TypeStatus int
type TypeTheme int

// Public constants
const (
	UlogAuthor   string = "Mikhail Dadaev"
	UlogLanguage string = "go"
	UlogName     string = "ulog"
	UlogVersion  string = "3.0.0"
)
const (
	DataLog TypeData = iota
	DataMetric
	DataTrace
)
const (
	FieldBool TypeField = iota
	FieldBools
	FieldDuration
	FieldDurations
	FieldFloat64
	FieldFloats64
	FieldInt
	FieldInts
	FieldInt64
	FieldInts64
	FieldString
	FieldStrings
	FieldTime
	FieldTimes
)
const (
	FormatJson TypeFormat = iota
	FormatText
)
const (
	KindUnspecified TypeKind = iota
	KindInternal
	KindServer
	KindClient
	KindProducer
	KindConsumer
)
const (
	LevelDebug TypeLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)
const (
	ModeAsync TypeMode = iota
	ModeSync
)
const (
	StatusUnset TypeStatus = iota
	StatusOK
	StatusError
)
const (
	ThemeDark TypeTheme = iota
	ThemeLight
)

// Public variables
var (
	DefaultBenchContext = func() context.Context {
		c := context.Background()
		for key, value := range map[string]any{
			"environment": "production",
			"host_id":     "bench-host-1",
			"instance_id": "bench-instance-id",
			"service":     "service-name",
			"version":     "1.0.0",
			"trace_id":    "5B8EFFF7-9803-8103-D269-B633813FC700",
		} {
			c = context.WithValue(c, key, value)
		}
		return c
	}()
	DefaultExamContext = func() context.Context {
		c := context.Background()
		for key, value := range map[string]any{
			"environment": "production",
			"host_id":     "exam-host-1",
			"instance_id": "exam-instance-id",
			"service":     "service-name",
			"version":     "1.0.0",
			"trace_id":    "5B8EFFF7-9803-8103-D269-B633813FC700",
		} {
			c = context.WithValue(c, key, value)
		}
		return c
	}()
	DefaultDemoContext = func() context.Context {
		c := context.Background()
		for key, value := range map[string]any{
			"environment": "production",
			"host_id":     "demo-host-1",
			"instance_id": "demo-instance-id",
			"namespace":   "demo-app-1",
			"version":     "1.0.0",
		} {
			c = context.WithValue(c, key, value)
		}
		return c
	}()
	DefaultWriterErr  = os.Stderr
	DefaultWriterNull = io.Discard
	DefaultWriterOut  = os.Stdout
)

// Public interfaces
type Telemetry interface {
	Close() error
	SetExtractor(keys ...string)
	SetFormat(format TypeFormat)
	SetLevel(level TypeLevel)
	SetStatsInstance(stats *Stats)
	SetStatsName(statsRegistry *StatsRegistry, name string)
	SetMode(mode TypeMode, writer io.Writer, bufferSize ...int)
	SetTheme(theme TypeTheme)
	Debug(ctx context.Context, typeData TypeData, fields ...Field)
	DebugWithoutContext(typeData TypeData, fields ...Field)
	Error(ctx context.Context, typeData TypeData, fields ...Field)
	ErrorWithoutContext(typeData TypeData, fields ...Field)
	Fatal(ctx context.Context, typeData TypeData, fields ...Field)
	FatalWithoutContext(typeData TypeData, fields ...Field)
	Info(ctx context.Context, typeData TypeData, fields ...Field)
	InfoWithoutContext(typeData TypeData, fields ...Field)
	Warn(ctx context.Context, typeData TypeData, fields ...Field)
	WarnWithoutContext(typeData TypeData, fields ...Field)
}
type SinkWriter interface {
	io.Writer
	WriteWithAttributes(attributes WriteAttributes, fields []Field) (n int, err error)
}

// Public structures
type Field struct {
	nameKey        string
	typeValue      TypeField
	valueBool      bool
	valueBools     []bool
	valueDuration  time.Duration
	valueDurations []time.Duration
	valueInt       int
	valueInts      []int
	valueInt64     int64
	valueInts64    []int64
	valueFloat64   float64
	valueFloats64  []float64
	valueString    string
	valueStrings   []string
	valueTime      time.Time
	valueTimes     []time.Time
}
type ContextExtractor func(ctx context.Context, fields []Field) []Field
type WriteAttributes struct {
	caller     string
	theme      colorTheme
	typeData   TypeData
	typeFormat TypeFormat
	typeLevel  TypeLevel
}

// Public constructors
func NewTelemetry(options ...universalTelemetryOptions) Telemetry {
	universalTelemetry := &universalTelemetry{
		mode: defaultMode,
	}
	universalTelemetry.format.Store(int32(defaultFormat))
	universalTelemetry.level.Store(int32(getDefaultLevel()))
	universalTelemetry.stats.Store(defaultStats)
	universalTelemetry.theme.Store(getDefaultTheme())
	writer := io.Writer(DefaultWriterOut)
	universalTelemetry.writer.Store(&writer)
	for _, option := range options {
		option(universalTelemetry)
	}
	if universalTelemetry.statsRegistry != nil && universalTelemetry.statsName != "" {
		universalTelemetry.statsRegistry.Register(universalTelemetry.statsName, universalTelemetry.stats.Load())
	}
	return universalTelemetry
}
func NewTelemetryLogger(level TypeLevel, telemetry Telemetry, options ...standardTelemetryOptions) *log.Logger {
	standardTelemetry := &standardTelemetry{
		telemetry: telemetry,
	}
	standardTelemetry.level.Store(int32(level))
	for _, option := range options {
		option(standardTelemetry)
	}
	return log.New(standardTelemetry, "", 0)
}
func Bool(nameKey string, valueBool bool) Field {
	return Field{
		nameKey:   nameKey,
		typeValue: FieldBool,
		valueBool: valueBool,
	}
}
func Bools(nameKey string, valueBools []bool) Field {
	return Field{
		nameKey:    nameKey,
		typeValue:  FieldBools,
		valueBools: valueBools,
	}
}
func Duration(nameKey string, valueDuration time.Duration) Field {
	return Field{
		nameKey:       nameKey,
		typeValue:     FieldDuration,
		valueDuration: valueDuration,
	}
}
func Durations(nameKey string, valueDurations []time.Duration) Field {
	return Field{
		nameKey:        nameKey,
		typeValue:      FieldDurations,
		valueDurations: valueDurations,
	}
}
func Error(valueError error) Field {
	if valueError == nil {
		return Field{
			nameKey:     "error",
			typeValue:   FieldString,
			valueString: "nil",
		}
	}
	return Field{
		nameKey:     "error",
		typeValue:   FieldString,
		valueString: valueError.Error(),
	}
}
func Errors(valueErrors []error) Field {
	valueStrings := make([]string, len(valueErrors))
	for i, err := range valueErrors {
		if err == nil {
			valueStrings[i] = "nil"
		} else {
			valueStrings[i] = err.Error()
		}
	}
	return Field{
		nameKey:      "errors",
		typeValue:    FieldStrings,
		valueStrings: valueStrings,
	}
}
func Float64(nameKey string, valueFloat64 float64) Field {
	return Field{
		nameKey:      nameKey,
		typeValue:    FieldFloat64,
		valueFloat64: valueFloat64,
	}
}
func Floats64(nameKey string, valueFloats64 []float64) Field {
	return Field{
		nameKey:       nameKey,
		typeValue:     FieldFloats64,
		valueFloats64: valueFloats64,
	}
}
func Int(nameKey string, valueInt int) Field {
	return Field{
		nameKey:   nameKey,
		typeValue: FieldInt,
		valueInt:  valueInt,
	}
}
func Ints(nameKey string, valueInts []int) Field {
	return Field{
		nameKey:   nameKey,
		typeValue: FieldInts,
		valueInts: valueInts,
	}
}
func Int64(nameKey string, valueInt64 int64) Field {
	return Field{
		nameKey:    nameKey,
		typeValue:  FieldInt64,
		valueInt64: valueInt64,
	}
}
func Ints64(nameKey string, valueInts64 []int64) Field {
	return Field{
		nameKey:     nameKey,
		typeValue:   FieldInts64,
		valueInts64: valueInts64,
	}
}
func Kind(kind TypeKind) Field {
	return Int("kind", int(kind))
}
func String(nameKey string, valueString string) Field {
	return Field{
		nameKey:     nameKey,
		typeValue:   FieldString,
		valueString: valueString,
	}
}
func Strings(nameKey string, valueStrings []string) Field {
	return Field{
		nameKey:      nameKey,
		typeValue:    FieldStrings,
		valueStrings: valueStrings,
	}
}
func Time(nameKey string, valueTime time.Time) Field {
	return Field{
		nameKey:   nameKey,
		typeValue: FieldTime,
		valueTime: valueTime,
	}
}
func Times(nameKey string, valueTimes []time.Time) Field {
	return Field{
		nameKey:    nameKey,
		typeValue:  FieldTimes,
		valueTimes: valueTimes,
	}
}

// Public functions
func GetAuthor() string {
	return UlogAuthor
}
func GetCopyright() string {
	return fmt.Sprintf("Copyright © 2026-%d %s. Dual-licensed under AGPL-3.0-only or commercial license.", time.Now().Year(), UlogAuthor)
}
func GetVersion() string {
	return UlogVersion
}
func NormalizeOutput(str string) string {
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
func WithIgnoredErrors(patterns ...string) standardTelemetryOptions {
	return func(standardTelemetry *standardTelemetry) {
		standardTelemetry.ignored = make([][]byte, len(patterns))
		for i, p := range patterns {
			standardTelemetry.ignored[i] = []byte(p)
		}
	}
}
func WithoutIgnoredErrors() standardTelemetryOptions {
	return func(standardTelemetry *standardTelemetry) {
		standardTelemetry.ignored = [][]byte{}
	}
}
func WithExtractor(keys ...string) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		universalTelemetry.setExtractor(keys...)
	}
}
func WithFormat(format TypeFormat) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		universalTelemetry.format.Store(int32(format))
	}
}
func WithLevel(level TypeLevel) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		universalTelemetry.level.Store(int32(level))
	}
}
func WithStatsInstance(stats *Stats) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		universalTelemetry.setStatsInstance(stats)
	}
}
func WithStatsName(statsRegistry *StatsRegistry, name string) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		if name == "" {
			return
		}
		if statsRegistry == nil {
			statsRegistry = defaultStatsRegistry
		}
		universalTelemetry.statsName = name
		universalTelemetry.statsRegistry = statsRegistry
		if stats, ok := statsRegistry.Get(name); ok {
			universalTelemetry.setStatsInstance(stats)
		}
	}
}
func WithMode(mode TypeMode, writer io.Writer, bufferSize ...int) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		if writer == nil {
			writer = io.Discard
		}
		switch mode {
		case ModeAsync:
			size := defaultBufferSize
			if len(bufferSize) > 0 && bufferSize[0] >= 0 {
				size = bufferSize[0]
			}
			universalTelemetry.mode = ModeAsync
			aw := io.Writer(newAsyncWriter(writer, size, universalTelemetry.stats.Load()))
			universalTelemetry.writer.Store(&aw)
		case ModeSync:
			universalTelemetry.mode = ModeSync
			w := io.Writer(writer)
			universalTelemetry.writer.Store(&w)
		}
	}
}
func WithTheme(theme TypeTheme) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		switch theme {
		case ThemeDark:
			universalTelemetry.theme.Store(themeDark)
		case ThemeLight:
			universalTelemetry.theme.Store(themeLight)
		}
	}
}

// Public methods
func (field Field) Key() string {
	return field.nameKey
}
func (field Field) Value() any {
	if extract, ok := fieldExtractor[field.typeValue]; ok {
		return extract(field)
	}
	return nil
}
func (universalTelemetry *universalTelemetry) Close() error {
	universalTelemetry.mutex.RLock()
	statsRegistry := universalTelemetry.statsRegistry
	statsName := universalTelemetry.statsName
	mode := universalTelemetry.mode
	universalTelemetry.mutex.RUnlock()
	if statsRegistry != nil && statsName != "" {
		statsRegistry.Unregister(statsName)
	}
	writerPtr := universalTelemetry.writer.Load()
	if writerPtr == nil {
		return nil
	}
	writer := *writerPtr
	if mode == ModeAsync {
		if asyncWriter, ok := writer.(*asyncWriter); ok {
			return asyncWriter.Close()
		}
	}
	return closeWriter(writer)
}
func (universalTelemetry *universalTelemetry) Debug(ctx context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelDebug,
	}
	universalTelemetry.route(ctx, attributes, fields)
}
func (universalTelemetry *universalTelemetry) DebugWithoutContext(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelDebug,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) Error(ctx context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelError,
	}
	universalTelemetry.route(ctx, attributes, fields)
}
func (universalTelemetry *universalTelemetry) ErrorWithoutContext(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelError,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) Fatal(ctx context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelFatal,
	}
	universalTelemetry.route(ctx, attributes, fields)
	universalTelemetry.mutex.RLock()
	mode := universalTelemetry.mode
	universalTelemetry.mutex.RUnlock()
	writerPtr := universalTelemetry.writer.Load()
	if writerPtr != nil {
		writer := *writerPtr
		if mode == ModeAsync {
			if asyncWriter, ok := writer.(*asyncWriter); ok {
				asyncWriter.sync()
			}
		}
		if flusher, ok := writer.(interface{ Flush() error }); ok {
			_ = flusher.Flush()
		}
	}
	osExit(1)
}
func (universalTelemetry *universalTelemetry) FatalWithoutContext(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelFatal,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
	universalTelemetry.mutex.RLock()
	mode := universalTelemetry.mode
	universalTelemetry.mutex.RUnlock()
	writerPtr := universalTelemetry.writer.Load()
	if writerPtr != nil {
		writer := *writerPtr
		if mode == ModeAsync {
			if asyncWriter, ok := writer.(*asyncWriter); ok {
				asyncWriter.sync()
			}
		}
		if flusher, ok := writer.(interface{ Flush() error }); ok {
			_ = flusher.Flush()
		}
	}
	osExit(1)
}
func (universalTelemetry *universalTelemetry) Info(ctx context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelInfo,
	}
	universalTelemetry.route(ctx, attributes, fields)
}
func (universalTelemetry *universalTelemetry) InfoWithoutContext(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelInfo,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) SetExtractor(keys ...string) {
	universalTelemetry.setExtractor(keys...)
}
func (universalTelemetry *universalTelemetry) SetFormat(format TypeFormat) {
	universalTelemetry.format.Store(int32(format))
}
func (universalTelemetry *universalTelemetry) SetLevel(level TypeLevel) {
	universalTelemetry.level.Store(int32(level))
}
func (universalTelemetry *universalTelemetry) SetStatsInstance(stats *Stats) {
	universalTelemetry.setStatsInstance(stats)
}
func (universalTelemetry *universalTelemetry) SetStatsName(statsRegistry *StatsRegistry, statsName string) {
	universalTelemetry.mutex.Lock()
	defer universalTelemetry.mutex.Unlock()
	if universalTelemetry.statsRegistry != nil && universalTelemetry.statsName != "" {
		universalTelemetry.statsRegistry.Unregister(universalTelemetry.statsName)
	}
	if statsName == "" {
		universalTelemetry.statsName = ""
		universalTelemetry.statsRegistry = nil
		return
	}
	if statsRegistry == nil {
		statsRegistry = defaultStatsRegistry
	}
	universalTelemetry.statsName = statsName
	universalTelemetry.statsRegistry = statsRegistry
	statsRegistry.Register(statsName, universalTelemetry.stats.Load())
}
func (universalTelemetry *universalTelemetry) SetMode(mode TypeMode, writer io.Writer, bufferSize ...int) {
	universalTelemetry.mutex.Lock()
	defer universalTelemetry.mutex.Unlock()
	oldMode := universalTelemetry.mode
	oldWriterPtr := universalTelemetry.writer.Load()
	if oldMode == ModeAsync && oldWriterPtr != nil {
		if asyncWriter, ok := (*oldWriterPtr).(*asyncWriter); ok {
			_ = asyncWriter.Close()
		}
	}
	if writer == nil {
		writer = io.Discard
	}
	switch mode {
	case ModeAsync:
		size := defaultBufferSize
		if len(bufferSize) > 0 && bufferSize[0] >= 0 {
			size = bufferSize[0]
		}
		universalTelemetry.mode = ModeAsync
		aw := io.Writer(newAsyncWriter(writer, size, universalTelemetry.stats.Load()))
		universalTelemetry.writer.Store(&aw)
	case ModeSync:
		universalTelemetry.mode = ModeSync
		w := io.Writer(writer)
		universalTelemetry.writer.Store(&w)
	}
}
func (universalTelemetry *universalTelemetry) SetTheme(theme TypeTheme) {
	switch theme {
	case ThemeDark:
		universalTelemetry.theme.Store(themeDark)
	case ThemeLight:
		universalTelemetry.theme.Store(themeLight)
	}
}
func (universalTelemetry *universalTelemetry) Warn(ctx context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelWarn,
	}
	universalTelemetry.route(ctx, attributes, fields)
}
func (universalTelemetry *universalTelemetry) WarnWithoutContext(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelWarn,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
