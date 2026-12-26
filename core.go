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
	Author  = "Mikhail Dadaev"
	Version = "2.2.0"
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
	Debug(typeData TypeData, fields ...Field)
	DebugWithContext(ctx context.Context, typeData TypeData, fields ...Field)
	Error(typeData TypeData, fields ...Field)
	ErrorWithContext(ctx context.Context, typeData TypeData, fields ...Field)
	Fatal(typeData TypeData, fields ...Field)
	FatalWithContext(ctx context.Context, typeData TypeData, fields ...Field)
	Info(typeData TypeData, fields ...Field)
	InfoWithContext(ctx context.Context, typeData TypeData, fields ...Field)
	Warn(typeData TypeData, fields ...Field)
	WarnWithContext(ctx context.Context, typeData TypeData, fields ...Field)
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
type ContextExtractor func(context context.Context) []Field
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
		mode:   defaultMode,
		stats:  defaultStats,
		theme:  getDefaultTheme(),
		writer: DefaultWriterOut,
	}
	universalTelemetry.format.Store(int32(defaultFormat))
	universalTelemetry.level.Store(int32(getDefaultLevel()))
	for _, option := range options {
		option(universalTelemetry)
	}
	if universalTelemetry.statsRegistry != nil && universalTelemetry.statsName != "" {
		universalTelemetry.statsRegistry.Register(universalTelemetry.statsName, universalTelemetry.stats)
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
	return Author
}
func GetCopyright() string {
	return fmt.Sprintf("Copyright © 2026-%d %s. Dual-licensed under AGPL-3.0-only or commercial license.", time.Now().Year(), Author)
}
func GetVersion() string {
	return Version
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
		universalTelemetry.extractor = newExtractor(keys...)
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
			universalTelemetry.writer = newAsyncWriter(writer, size, universalTelemetry.stats)
		case ModeSync:
			universalTelemetry.mode = ModeSync
			universalTelemetry.writer = writer
		}
	}
}
func WithTheme(theme TypeTheme) universalTelemetryOptions {
	return func(universalTelemetry *universalTelemetry) {
		switch theme {
		case ThemeDark:
			universalTelemetry.theme = themeDark
		case ThemeLight:
			universalTelemetry.theme = themeLight
		}
	}
}

// Public methods
func (asyncWriter *asyncWriter) Close() error {
	var err error
	asyncWriter.once.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("ulog: panic during asyncWriter.Close(): %v", r)
			}
		}()
		asyncWriter.shutdown()
		err = closeWriter(asyncWriter.writer)
	})
	return err
}
func (asyncWriter *asyncWriter) Write(p []byte) (n int, err error) {
	buf := make([]byte, len(p))
	copy(buf, p)
	asyncWriter.mutex.RLock()
	if asyncWriter.closed {
		asyncWriter.mutex.RUnlock()
		asyncWriter.stats.incAsyncDropped()
		return asyncWriter.fallbackWrite(buf)
	}
	asyncWriter.wg.Add(1)
	select {
	case asyncWriter.ch <- buf:
		asyncWriter.mutex.RUnlock()
		return len(p), nil
	default:
		asyncWriter.wg.Done()
		asyncWriter.mutex.RUnlock()
		asyncWriter.stats.incAsyncDropped()
		return asyncWriter.fallbackWrite(buf)
	}
}
func (standardTelemetry *standardTelemetry) Write(p []byte) (n int, err error) {
	standardTelemetry.mutex.Lock()
	defer standardTelemetry.mutex.Unlock()
	start := 0
	end := len(p)
	for start < end && p[start] <= ' ' {
		start++
	}
	for end > start && p[end-1] <= ' ' {
		end--
	}
	if start >= end {
		return 0, nil
	}
	if standardTelemetry.isIgnored(p[start:end]) {
		return len(p), nil
	}
	message := string(p[start:end])
	switch TypeLevel(standardTelemetry.level.Load()) {
	case LevelDebug:
		standardTelemetry.telemetry.Debug(DataLog, String("message", message))
	case LevelInfo:
		standardTelemetry.telemetry.Info(DataLog, String("message", message))
	case LevelWarn:
		standardTelemetry.telemetry.Warn(DataLog, String("message", message))
	case LevelError:
		standardTelemetry.telemetry.Error(DataLog, String("message", message))
	case LevelFatal:
		if universal, ok := standardTelemetry.telemetry.(*universalTelemetry); ok {
			attributes := WriteAttributes{
				typeData:   DataLog,
				typeFormat: TypeFormat(universal.format.Load()),
				typeLevel:  LevelFatal,
			}
			universal.route(context.Background(), attributes, []Field{String("message", message)})
		} else {
			standardTelemetry.telemetry.Fatal(DataLog, String("message", message))
		}
	}
	return len(p), nil
}
func (universalTelemetry *universalTelemetry) Close() error {
	universalTelemetry.mutex.RLock()
	statsRegistry := universalTelemetry.statsRegistry
	statsName := universalTelemetry.statsName
	mode := universalTelemetry.mode
	writer := universalTelemetry.writer
	universalTelemetry.mutex.RUnlock()
	if statsRegistry != nil && statsName != "" {
		statsRegistry.Unregister(statsName)
	}
	if mode == ModeAsync {
		if asyncWriter, ok := writer.(*asyncWriter); ok {
			return asyncWriter.Close()
		}
	}
	return closeWriter(writer)
}
func (universalTelemetry *universalTelemetry) Debug(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelDebug,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) DebugWithContext(context context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelDebug,
	}
	universalTelemetry.route(context, attributes, fields)
}
func (universalTelemetry *universalTelemetry) Error(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelError,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) ErrorWithContext(context context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelError,
	}
	universalTelemetry.route(context, attributes, fields)
}
func (universalTelemetry *universalTelemetry) Fatal(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelFatal,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
	universalTelemetry.mutex.RLock()
	mode := universalTelemetry.mode
	writer := universalTelemetry.writer
	universalTelemetry.mutex.RUnlock()
	if mode == ModeAsync {
		if asyncWriter, ok := writer.(*asyncWriter); ok {
			asyncWriter.sync()
		}
	}
	if flusher, ok := writer.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
	osExit(1)
}
func (universalTelemetry *universalTelemetry) FatalWithContext(context context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelFatal,
	}
	universalTelemetry.route(context, attributes, fields)
	universalTelemetry.mutex.RLock()
	mode := universalTelemetry.mode
	writer := universalTelemetry.writer
	universalTelemetry.mutex.RUnlock()
	if mode == ModeAsync {
		if asyncWriter, ok := writer.(*asyncWriter); ok {
			asyncWriter.sync()
		}
	}
	if flusher, ok := writer.(interface{ Flush() error }); ok {
		_ = flusher.Flush()
	}
	osExit(1)
}
func (universalTelemetry *universalTelemetry) Info(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelInfo,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) InfoWithContext(context context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelInfo,
	}
	universalTelemetry.route(context, attributes, fields)
}
func (universalTelemetry *universalTelemetry) SetExtractor(keys ...string) {
	universalTelemetry.mutex.Lock()
	defer universalTelemetry.mutex.Unlock()
	universalTelemetry.extractor = newExtractor(keys...)
}
func (universalTelemetry *universalTelemetry) SetFormat(format TypeFormat) {
	universalTelemetry.format.Store(int32(format))
}
func (universalTelemetry *universalTelemetry) SetLevel(level TypeLevel) {
	universalTelemetry.level.Store(int32(level))
}
func (universalTelemetry *universalTelemetry) SetStatsInstance(stats *Stats) {
	universalTelemetry.mutex.Lock()
	defer universalTelemetry.mutex.Unlock()
	if stats == nil {
		return
	}
	universalTelemetry.stats = stats
	if asyncWriter, ok := universalTelemetry.writer.(*asyncWriter); ok {
		asyncWriter.stats = stats
	}
	if universalTelemetry.statsRegistry != nil && universalTelemetry.statsName != "" {
		universalTelemetry.statsRegistry.Register(universalTelemetry.statsName, stats)
	}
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
	statsRegistry.Register(statsName, universalTelemetry.stats)
}
func (universalTelemetry *universalTelemetry) SetMode(mode TypeMode, writer io.Writer, bufferSize ...int) {
	universalTelemetry.mutex.Lock()
	defer universalTelemetry.mutex.Unlock()
	if universalTelemetry.mode == ModeAsync {
		if asyncWriter, ok := universalTelemetry.writer.(*asyncWriter); ok {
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
		universalTelemetry.writer = newAsyncWriter(writer, size, universalTelemetry.stats)
	case ModeSync:
		universalTelemetry.mode = ModeSync
		universalTelemetry.writer = writer
	}
}
func (universalTelemetry *universalTelemetry) SetTheme(theme TypeTheme) {
	universalTelemetry.mutex.Lock()
	defer universalTelemetry.mutex.Unlock()
	switch theme {
	case ThemeDark:
		universalTelemetry.theme = themeDark
	case ThemeLight:
		universalTelemetry.theme = themeLight
	}
}
func (universalTelemetry *universalTelemetry) Warn(typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelWarn,
	}
	universalTelemetry.route(context.Background(), attributes, fields)
}
func (universalTelemetry *universalTelemetry) WarnWithContext(context context.Context, typeData TypeData, fields ...Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelWarn,
	}
	universalTelemetry.route(context, attributes, fields)
}
func (universalTelemetry *universalTelemetry) Write(p []byte) (n int, err error) {
	universalTelemetry.mutex.RLock()
	writer := universalTelemetry.writer
	universalTelemetry.mutex.RUnlock()
	return writer.Write(p)
}

// Private functions
func closeWriter(writer io.Writer) error {
	switch writer {
	case nil, io.Discard, os.Stdout, os.Stderr,
		DefaultWriterOut, DefaultWriterErr, DefaultWriterNull:
		return nil
	}
	if closer, ok := writer.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

// Private methods
func (universalTelemetry *universalTelemetry) setStatsInstance(stats *Stats) {
	if stats == nil {
		return
	}
	universalTelemetry.stats = stats
	if asyncWriter, ok := universalTelemetry.writer.(*asyncWriter); ok {
		asyncWriter.stats = stats
	}
}
