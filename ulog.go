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
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Private constants
const (
	// Caller
	callerDepth = 4
	// Themes
	colorReset = "\033[0m"
	// Dark theme (ANSI code 90-97)
	colorDarkRed    = "\033[91m"
	colorDarkGreen  = "\033[92m"
	colorDarkYellow = "\033[93m"
	colorDarkBlue   = "\033[94m"
	colorDarkPurple = "\033[95m"
	colorDarkCyan   = "\033[96m"
	colorDarkWhite  = "\033[97m"
	// Light theme (ANSI code 30-37)
	colorLightBlack  = "\033[30m"
	colorLightRed    = "\033[31m"
	colorLightGreen  = "\033[32m"
	colorLightYellow = "\033[33m"
	colorLightBlue   = "\033[34m"
	colorLightPurple = "\033[35m"
	colorLightCyan   = "\033[36m"
	// Limitations
	maxWaitFile = 30 * time.Second
	maxWaitHttp = 5 * time.Second
)

// Private variables
var (
	defaultBufferSize = 10000
	defaultFormat     = FormatJson
	defaultLevel      = LevelInfo
	defaultMode       = ModeSync
	defaultType       = DataAll
)
var defaultIgnoredErrors = [][]byte{
	[]byte("EOF"),
	[]byte("TLS handshake error"),
	[]byte("connection refused"),
	[]byte("timeout"),
	[]byte("broken pipe"),
	[]byte("i/o timeout"),
	[]byte("no such host"),
}
var (
	ansiRegexp = regexp.MustCompile(`\x1b\[[0-9;]*m`)
	hexEscape  = [32]string{
		`\u0000`, `\u0001`, `\u0002`, `\u0003`, `\u0004`, `\u0005`, `\u0006`, `\u0007`, `\b`, `\t`, `\n`, `\u000b`, `\f`, `\r`, `\u000e`, `\u000f`, `\u0010`, `\u0011`, `\u0012`, `\u0013`, `\u0014`, `\u0015`, `\u0016`, `\u0017`, `\u0018`, `\u0019`, `\u001a`, `\u001b`, `\u001c`, `\u001d`, `\u001e`, `\u001f`,
	}
	jsonStripRegexp = regexp.MustCompile(`"(?:timestamp|caller)":"[^"]*",?`)
)
var (
	jsonHeadTime     = []byte(`{"timestamp":"`)
	jsonLevelDebug   = []byte(`debug`)
	jsonLevelInfo    = []byte(`info`)
	jsonLevelWarn    = []byte(`warn`)
	jsonLevelError   = []byte(`error`)
	jsonLevelFatal   = []byte(`fatal`)
	jsonLevelUnknown = []byte(`unknown`)
	jsonMidLevel     = []byte(`","level":"`)
	jsonMidCaller    = []byte(`","caller":"`)
	jsonMidType      = []byte(`,"type":"`)
	jsonTypeLog      = []byte(`log`)
	jsonTypeMetric   = []byte(`metric`)
	jsonTypeTrace    = []byte(`trace`)
	jsonTypeUnknown  = []byte(`unknown`)
)
var (
	dataPool = sync.Pool{
		New: func() any {
			return new(bytes.Buffer)
		},
	}
	fieldsPool = sync.Pool{
		New: func() any {
			s := make([]Field, 0, 8)
			return &s
		},
	}
	osExit         = os.Exit
	packagePathDot = generatePackagePath() + "."
	themeDark      = colorTheme{
		caller:        colorDarkBlue,
		data:          colorDarkWhite,
		prefixDebug:   colorDarkCyan + "[DEBUG]",
		prefixError:   colorDarkRed + "[ERROR]",
		prefixFatal:   colorDarkPurple + "[FATAL]",
		prefixInfo:    colorDarkGreen + "[INFO]",
		prefixWarn:    colorDarkYellow + "[WARN]",
		prefixUnknown: "[UNKNOWN]",
		reset:         colorReset,
	}
	themeLight = colorTheme{
		caller:        colorLightBlue,
		data:          colorLightBlack,
		prefixDebug:   colorLightCyan + "[DEBUG]",
		prefixError:   colorLightRed + "[ERROR]",
		prefixFatal:   colorLightPurple + "[FATAL]",
		prefixInfo:    colorLightGreen + "[INFO]",
		prefixWarn:    colorLightYellow + "[WARN]",
		prefixUnknown: "[UNKNOWN]",
		reset:         colorReset,
	}
	timeStamp atomic.Pointer[timeCache]
)

// Private interfaces
type sinkPreparer interface {
	prepareEntry(attributes WriteAttributes, fields []Field) (body []byte, keep bool, meta entryMeta, err error)
}
type sinkRouter interface {
	routeAttributes(attributes WriteAttributes, fields []Field) (int, error)
}

// Private structures
type asyncWriter struct {
	ch       chan *bytes.Buffer
	closeErr error
	closed   atomic.Bool
	draining atomic.Bool
	mutex    sync.RWMutex
	once     sync.Once
	stats    *Stats
	wg       sync.WaitGroup
	writer   io.Writer
}
type callerCache struct {
	m     atomic.Pointer[map[uintptr]string]
	mutex sync.Mutex
}
type colorTheme struct {
	caller        string
	data          string
	prefixDebug   string
	prefixError   string
	prefixFatal   string
	prefixInfo    string
	prefixWarn    string
	prefixUnknown string
	reset         string
}
type entryMeta struct {
	dedupMisses bool
	sampled     bool
}
type standardTelemetry struct {
	ignored   [][]byte
	level     atomic.Int32
	mutex     sync.Mutex
	telemetry Telemetry
}
type timeCache struct {
	prefix string
	sec    int64
	tz     string
}
type universalTelemetry struct {
	caller        callerCache
	extractor     atomic.Pointer[ContextExtractor]
	format        atomic.Int32
	level         atomic.Int32
	mode          TypeMode
	mutex         sync.RWMutex
	stats         atomic.Pointer[Stats]
	statsName     string
	statsRegistry *StatsRegistry
	theme         atomic.Value
	writer        atomic.Pointer[io.Writer]
}
type standardTelemetryOptions func(*standardTelemetry)
type universalTelemetryOptions func(*universalTelemetry)

// Private constructors
func newAsyncWriter(writer io.Writer, bufferSize int, stats *Stats) *asyncWriter {
	if stats == nil {
		stats = defaultStats
	}
	asyncWriter := &asyncWriter{
		ch:     make(chan *bytes.Buffer, bufferSize),
		stats:  stats,
		writer: writer,
	}
	go asyncWriter.run()
	return asyncWriter
}
func newExtractor(keys ...string) ContextExtractor {
	if len(keys) == 0 {
		return nil
	}
	keysAny := make([]any, len(keys))
	for i, k := range keys {
		keysAny[i] = k
	}
	return func(ctx context.Context, fields []Field) []Field {
		if ctx == nil {
			return fields
		}
		for _, key := range keysAny {
			if val := ctx.Value(key); val != nil {
				switch v := val.(type) {
				case string:
					fields = append(fields, String(key.(string), v))
				case int:
					fields = append(fields, Int(key.(string), v))
				case int64:
					fields = append(fields, Int64(key.(string), v))
				case float32:
					fields = append(fields, Float64(key.(string), float64(v)))
				case float64:
					fields = append(fields, Float64(key.(string), v))
				case bool:
					fields = append(fields, Bool(key.(string), v))
				case time.Time:
					fields = append(fields, Time(key.(string), v))
				case time.Duration:
					fields = append(fields, Duration(key.(string), v))
				default:
					fields = append(fields, String(key.(string), fmt.Sprintf("%v", v)))
				}
			}
		}
		return fields
	}
}

// Private functions
func closeWriter(writer io.Writer) error {
	switch writer {
	case nil, io.Discard, os.Stdout, os.Stderr, DefaultWriterOut, DefaultWriterErr, DefaultWriterNull:
		return nil
	}
	if closer, ok := writer.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}
func escapeJson(buf *bytes.Buffer, s string) {
	i := 0
	for ; i < len(s); i++ {
		if ch := s[i]; ch < 0x20 || ch == '"' || ch == '\\' {
			break
		}
	}
	if i == len(s) {
		buf.WriteString(s)
		return
	}
	start := 0
	for j := i; j < len(s); j++ {
		ch := s[j]
		if ch >= 0x20 && ch != '"' && ch != '\\' {
			continue
		}
		if start < j {
			buf.WriteString(s[start:j])
		}
		switch ch {
		case '"':
			buf.WriteString(`\"`)
		case '\\':
			buf.WriteString(`\\`)
		default:
			buf.WriteString(hexEscape[ch])
		}
		start = j + 1
	}
	if start < len(s) {
		buf.WriteString(s[start:])
	}
}
func formatAttributes(buf *bytes.Buffer, attributes WriteAttributes, fields []Field) error {
	switch attributes.typeFormat {
	case FormatJson:
		formatBaseJson(buf, attributes, fields)
		return nil
	case FormatText:
		formatBaseText(buf, attributes, fields)
		return nil
	default:
		return fmt.Errorf("ulog: unsupported format: %v", attributes.typeFormat)
	}
}
func formatBaseJson(buf *bytes.Buffer, attributes WriteAttributes, fields []Field) {
	timeNow := time.Now()
	buf.Write(jsonHeadTime)
	getTime(buf, timeNow)
	buf.Write(jsonMidLevel)
	formatPrefixJson(buf, attributes.typeLevel, attributes.caller)
	buf.Write(jsonMidType)
	formatDataJson(buf, attributes.typeData, fields)
	buf.WriteByte('}')
	buf.WriteByte('\n')
}
func formatBaseText(buf *bytes.Buffer, attributes WriteAttributes, fields []Field) {
	timeNow := time.Now()
	getTime(buf, timeNow)
	buf.WriteByte(' ')
	formatPrefixText(buf, attributes.typeLevel, attributes.caller, attributes.theme)
	buf.WriteByte(' ')
	formatDataText(buf, attributes.typeData, fields, attributes.theme)
	buf.WriteByte('\n')
}
func formatDataJson(buf *bytes.Buffer, typeData TypeData, fields []Field) {
	getTypeData(buf, typeData)
	buf.WriteByte('"')
	if len(fields) != 0 {
		buf.WriteByte(',')
		for i, field := range fields {
			if i > 0 {
				buf.WriteByte(',')
			}
			buf.WriteByte('"')
			switch field.nameKey {
			case "type", "level", "timestamp", "caller":
				escapeJson(buf, "field_"+field.nameKey)
			default:
				escapeJson(buf, field.nameKey)
			}
			buf.WriteString(`":`)
			formatValue(buf, field)
		}
	}
}
func formatDataText(buf *bytes.Buffer, typeData TypeData, fields []Field, theme colorTheme) {
	buf.WriteString(theme.data)
	buf.WriteString(`type="`)
	getTypeData(buf, typeData)
	buf.WriteByte('"')
	for i := range fields {
		buf.WriteByte(' ')
		buf.WriteString(fields[i].nameKey)
		buf.WriteByte('=')
		formatValue(buf, fields[i])
	}
	buf.WriteString(theme.reset)
}
func formatPrefixJson(buf *bytes.Buffer, level TypeLevel, caller string) {
	switch level {
	case LevelDebug:
		buf.Write(jsonLevelDebug)
	case LevelInfo:
		buf.Write(jsonLevelInfo)
	case LevelWarn:
		buf.Write(jsonLevelWarn)
	case LevelError:
		buf.Write(jsonLevelError)
	case LevelFatal:
		buf.Write(jsonLevelFatal)
	default:
		buf.Write(jsonLevelUnknown)
	}
	buf.WriteByte('"')
	if caller != "" {
		buf.Write(jsonMidCaller[1:])
		escapeJson(buf, caller)
		buf.WriteByte('"')
	}
}
func formatPrefixText(buf *bytes.Buffer, level TypeLevel, caller string, theme colorTheme) {
	switch level {
	case LevelDebug:
		buf.WriteString(theme.prefixDebug)
	case LevelInfo:
		buf.WriteString(theme.prefixInfo)
	case LevelWarn:
		buf.WriteString(theme.prefixWarn)
	case LevelError:
		buf.WriteString(theme.prefixError)
	case LevelFatal:
		buf.WriteString(theme.prefixFatal)
	default:
		buf.WriteString(theme.prefixUnknown)
	}
	if caller != "" {
		buf.WriteByte(' ')
		buf.WriteString(theme.caller)
		buf.WriteString(caller)
	}
}
func formatRecord(formatter func(attributes WriteAttributes, fields []Field) ([]byte, error), attributes WriteAttributes, fields []Field) ([]byte, error) {
	if formatter != nil {
		body, err := formatter(attributes, fields)
		if err != nil {
			return nil, fmt.Errorf("ulog: formatter error: %w", err)
		}
		return body, nil
	}
	buf := dataPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer dataPool.Put(buf)
	if err := formatAttributes(buf, attributes, fields); err != nil {
		return nil, err
	}
	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out, nil
}
func formatValue(buf *bytes.Buffer, field Field) {
	switch field.typeValue {
	case FieldString:
		formatValueString(buf, field.valueString)
	case FieldStrings:
		formatValueStrings(buf, field.valueStrings)
	case FieldInt:
		formatValueInt(buf, field.valueInt)
	case FieldInts:
		formatValueInts(buf, field.valueInts)
	case FieldInt64:
		formatValueInt64(buf, field.valueInt64)
	case FieldInts64:
		formatValueInts64(buf, field.valueInts64)
	case FieldFloat64:
		formatValueFloat64(buf, field.valueFloat64)
	case FieldFloats64:
		formatValueFloats64(buf, field.valueFloats64)
	case FieldBool:
		formatValueBool(buf, field.valueBool)
	case FieldBools:
		formatValueBools(buf, field.valueBools)
	case FieldTime:
		formatValueTime(buf, field.valueTime)
	case FieldTimes:
		formatValueTimes(buf, field.valueTimes)
	case FieldDuration:
		formatValueDuration(buf, field.valueDuration)
	case FieldDurations:
		formatValueDurations(buf, field.valueDurations)
	}
}
func formatValueBool(buf *bytes.Buffer, v bool) {
	buf.WriteString(strconv.FormatBool(v))
}
func formatValueBools(buf *bytes.Buffer, v []bool) {
	buf.WriteByte('[')
	for i, b := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteString(strconv.FormatBool(b))
	}
	buf.WriteByte(']')
}
func formatValueDuration(buf *bytes.Buffer, v time.Duration) {
	buf.WriteByte('"')
	writeDuration(buf, v)
	buf.WriteByte('"')
}
func formatValueDurations(buf *bytes.Buffer, v []time.Duration) {
	buf.WriteByte('[')
	for i, d := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteByte('"')
		writeDuration(buf, d)
		buf.WriteByte('"')
	}
	buf.WriteByte(']')
}
func formatValueFloat64(buf *bytes.Buffer, v float64) {
	start := buf.Len()
	buf.Write(strconv.AppendFloat(buf.AvailableBuffer(), v, 'g', -1, 64))
	for _, c := range buf.Bytes()[start:] {
		if c == '.' || c == 'e' || c == 'E' {
			return
		}
	}
	buf.WriteString(".0")
}
func formatValueFloats64(buf *bytes.Buffer, v []float64) {
	buf.WriteByte('[')
	for i, f := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		formatValueFloat64(buf, f)
	}
	buf.WriteByte(']')
}
func formatValueInt(buf *bytes.Buffer, v int) {
	buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v), 10))
}
func formatValueInts(buf *bytes.Buffer, v []int) {
	buf.WriteByte('[')
	for i, n := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(n), 10))
	}
	buf.WriteByte(']')
}
func formatValueInt64(buf *bytes.Buffer, v int64) {
	buf.Write(strconv.AppendInt(buf.AvailableBuffer(), v, 10))
}
func formatValueInts64(buf *bytes.Buffer, v []int64) {
	buf.WriteByte('[')
	for i, n := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.Write(strconv.AppendInt(buf.AvailableBuffer(), n, 10))
	}
	buf.WriteByte(']')
}
func formatValueString(buf *bytes.Buffer, v string) {
	buf.WriteByte('"')
	escapeJson(buf, v)
	buf.WriteByte('"')
}
func formatValueStrings(buf *bytes.Buffer, v []string) {
	buf.WriteByte('[')
	for i, s := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteByte('"')
		escapeJson(buf, s)
		buf.WriteByte('"')
	}
	buf.WriteByte(']')
}
func formatValueTime(buf *bytes.Buffer, v time.Time) {
	buf.WriteByte('"')
	buf.Write(v.AppendFormat(buf.AvailableBuffer(), "2006-01-02T15:04:05.000000-07:00"))
	buf.WriteByte('"')
}
func formatValueTimes(buf *bytes.Buffer, v []time.Time) {
	buf.WriteByte('[')
	for i, t := range v {
		if i > 0 {
			buf.WriteByte(',')
		}
		buf.WriteByte('"')
		buf.Write(t.AppendFormat(buf.AvailableBuffer(), "2006-01-02T15:04:05.000000-07:00"))
		buf.WriteByte('"')
	}
	buf.WriteByte(']')
}
func generatePackagePath() string {
	pc, _, _, ok := runtime.Caller(0)
	if !ok {
		return ""
	}
	fn := runtime.FuncForPC(pc)
	if fn == nil {
		return ""
	}
	name := fn.Name()
	i := strings.LastIndex(name, "/")
	if i < 0 {
		i = -1
	}
	rest := name[i+1:]
	j := strings.Index(rest, ".")
	if j < 0 {
		return name
	}
	return name[:i+1+j]
}
func getDefaultLevel() TypeLevel {
	switch strings.ToLower(os.Getenv("LOG_LEVEL")) {
	case "debug":
		return LevelDebug
	case "info":
		return LevelInfo
	case "warn", "warning":
		return LevelWarn
	case "error":
		return LevelError
	case "fatal":
		return LevelFatal
	}
	if os.Getenv("DEBUG") == "true" {
		return LevelDebug
	}
	return defaultLevel
}
func getDefaultTheme() colorTheme {
	switch strings.ToLower(os.Getenv("TERM_THEME")) {
	case "dark":
		return themeDark
	case "light":
		return themeLight
	}
	if os.Getenv("COLORFGBG") != "" {
		parts := strings.Split(os.Getenv("COLORFGBG"), ";")
		if len(parts) >= 2 {
			bg, _ := strconv.Atoi(parts[1])
			if bg < 8 {
				return themeDark
			}
			return themeLight
		}
	}
	return themeDark
}
func getLevelNumber(level TypeLevel) int {
	switch level {
	case LevelDebug:
		return 5
	case LevelInfo:
		return 9
	case LevelWarn:
		return 13
	case LevelError:
		return 17
	case LevelFatal:
		return 21
	default:
		return 0
	}
}
func getLevelText(typeLevel TypeLevel) string {
	switch typeLevel {
	case LevelDebug:
		return "DEBUG"
	case LevelInfo:
		return "INFO"
	case LevelWarn:
		return "WARN"
	case LevelError:
		return "ERROR"
	case LevelFatal:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}
func getTime(buf *bytes.Buffer, timestamp time.Time) {
	unixSec := timestamp.Unix()
	unixNano := timestamp.UnixNano()
	var prefix, tz string
	c := timeStamp.Load()
	if c == nil || c.sec != unixSec {
		nc := &timeCache{
			prefix: timestamp.Format("2006-01-02T15:04:05"),
			sec:    unixSec,
			tz:     timestamp.Format("-07:00"),
		}
		timeStamp.CompareAndSwap(c, nc)
		c = timeStamp.Load()
	}
	prefix = c.prefix
	tz = c.tz
	millis := (unixNano / 1_000_000) % 1000
	micros := (unixNano / 1_000) % 1000
	buf.WriteString(prefix)
	buf.WriteByte('.')
	buf.WriteByte(byte('0' + (millis/100)%10))
	buf.WriteByte(byte('0' + (millis/10)%10))
	buf.WriteByte(byte('0' + millis%10))
	buf.WriteByte(byte('0' + (micros/100)%10))
	buf.WriteByte(byte('0' + (micros/10)%10))
	buf.WriteByte(byte('0' + micros%10))
	buf.WriteString(tz)
}
func getTypeData(buf *bytes.Buffer, typeData TypeData) {
	switch typeData {
	case DataLog:
		buf.Write(jsonTypeLog)
	case DataMetric:
		buf.Write(jsonTypeMetric)
	case DataTrace:
		buf.Write(jsonTypeTrace)
	default:
		buf.Write(jsonTypeUnknown)
	}
}
func getTypeTelemetry(typeData TypeData) string {
	switch typeData {
	case DataLog:
		return "LOG"
	case DataMetric:
		return "METRIC"
	case DataTrace:
		return "TRACE"
	default:
		return "UNKNOWN"
	}
}
func isInternalFrame(fn, file string) bool {
	if fn == "" {
		return true
	}
	if strings.HasSuffix(file, "_test.go") {
		return false
	}
	if packagePathDot != "." {
		if strings.HasPrefix(fn, packagePathDot) {
			return true
		}
	} else if strings.Contains(fn, "/ulog.") || strings.HasPrefix(fn, "ulog.") {
		return true
	}
	return strings.HasPrefix(fn, "runtime.") || strings.HasPrefix(fn, "log.") || strings.HasPrefix(fn, "log/slog.") || strings.HasPrefix(fn, "testing.")
}
func nameTypeData(dataType TypeData) string {
	switch dataType {
	case DataLog:
		return "logs"
	case DataMetric:
		return "metrics"
	case DataTrace:
		return "traces"
	case DataAll:
		return "all"
	default:
		return "unknown"
	}
}
func writeDuration(buf *bytes.Buffer, v time.Duration) {
	switch {
	case v >= 0 && v%time.Second == 0 && v/time.Second < 1000:
		buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v/time.Second), 10))
		buf.WriteString("s")
	case v >= 0 && v%time.Millisecond == 0 && v/time.Millisecond < 1000:
		buf.Write(strconv.AppendInt(buf.AvailableBuffer(), int64(v/time.Millisecond), 10))
		buf.WriteString("ms")
	default:
		buf.WriteString(v.String())
	}
}

// Public methods
func (asyncWriter *asyncWriter) Close() error {
	asyncWriter.once.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				asyncWriter.closeErr = fmt.Errorf("ulog: panic during asyncWriter.Close(): %v", r)
			}
		}()
		asyncWriter.shutdown()
		asyncWriter.mutex.Lock()
		asyncWriter.closeErr = closeWriter(asyncWriter.writer)
		asyncWriter.mutex.Unlock()
	})
	return asyncWriter.closeErr
}
func (asyncWriter *asyncWriter) Flush() error {
	asyncWriter.sync()
	asyncWriter.mutex.Lock()
	if asyncWriter.closed.Load() {
		asyncWriter.mutex.Unlock()
		return nil
	}
	writer := asyncWriter.writer
	asyncWriter.mutex.Unlock()
	if flusher, ok := writer.(interface{ Flush() error }); ok {
		return flusher.Flush()
	}
	return nil
}
func (asyncWriter *asyncWriter) Write(p []byte) (n int, err error) {
	buf := dataPool.Get().(*bytes.Buffer)
	buf.Reset()
	buf.Write(p)
	asyncWriter.mutex.RLock()
	if asyncWriter.closed.Load() || asyncWriter.draining.Load() {
		asyncWriter.mutex.RUnlock()
		dataPool.Put(buf)
		asyncWriter.stats.incAsyncDropped()
		return len(p), nil
	}
	asyncWriter.wg.Add(1)
	select {
	case asyncWriter.ch <- buf:
		asyncWriter.mutex.RUnlock()
		return len(p), nil
	default:
		asyncWriter.wg.Done()
		n, err = asyncWriter.fallbackWrite(buf.Bytes())
		asyncWriter.mutex.RUnlock()
		if err != nil {
			asyncWriter.stats.incAsyncDropped()
		} else {
			asyncWriter.stats.incAsyncFallback()
		}
		dataPool.Put(buf)
		return n, err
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
		standardTelemetry.telemetry.DebugWithoutContext(DataLog, String("message", message))
	case LevelInfo:
		standardTelemetry.telemetry.InfoWithoutContext(DataLog, String("message", message))
	case LevelWarn:
		standardTelemetry.telemetry.WarnWithoutContext(DataLog, String("message", message))
	case LevelError:
		standardTelemetry.telemetry.ErrorWithoutContext(DataLog, String("message", message))
	case LevelFatal:
		if universal, ok := standardTelemetry.telemetry.(*universalTelemetry); ok {
			attributes := WriteAttributes{
				typeData:   DataLog,
				typeFormat: TypeFormat(universal.format.Load()),
				typeLevel:  LevelFatal,
			}
			universal.route(context.Background(), attributes, []Field{String("message", message)})
		} else {
			standardTelemetry.telemetry.FatalWithoutContext(DataLog, String("message", message))
		}
	}
	return len(p), nil
}
func (universalTelemetry *universalTelemetry) Write(p []byte) (n int, err error) {
	writer := universalTelemetry.writer.Load()
	if writer == nil {
		return len(p), nil
	}
	return (*writer).Write(p)
}

// Private methods
func (asyncWriter *asyncWriter) fallbackWrite(buf []byte) (int, error) {
	if asyncWriter.writer == nil {
		fmt.Fprintf(DefaultWriterErr, "ulog: asyncWriter.writer is nil, dropping log message\n")
		return 0, fmt.Errorf("ulog: asyncWriter.writer is nil")
	}
	n, err := asyncWriter.writer.Write(buf)
	if err != nil {
		fmt.Fprintf(DefaultWriterErr, "ulog: asyncWriter.write error: %v\n", err)
	}
	return n, err
}
func (asyncWriter *asyncWriter) run() {
	for buf := range asyncWriter.ch {
		if buf == nil {
			asyncWriter.wg.Done()
			continue
		}
		func() {
			defer asyncWriter.wg.Done()
			defer func() {
				if r := recover(); r != nil {
					fmt.Fprintf(DefaultWriterErr, "ulog: panic in asyncWriter.run(): %v\n", r)
				}
			}()
			if asyncWriter.writer == nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: asyncWriter.writer is nil, dropping log message\n")
				asyncWriter.stats.incAsyncDropped()
			} else if _, err := asyncWriter.writer.Write(buf.Bytes()); err != nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: asyncWriter.write error: %v\n", err)
				asyncWriter.stats.incFailed()
			}
			dataPool.Put(buf)
		}()
	}
}
func (asyncWriter *asyncWriter) shutdown() {
	asyncWriter.mutex.Lock()
	if asyncWriter.closed.Load() {
		asyncWriter.mutex.Unlock()
		return
	}
	asyncWriter.closed.Store(true)
	asyncWriter.draining.Store(true)
	close(asyncWriter.ch)
	asyncWriter.mutex.Unlock()
	asyncWriter.wg.Wait()
}
func (asyncWriter *asyncWriter) sync() {
	asyncWriter.mutex.Lock()
	if asyncWriter.closed.Load() {
		asyncWriter.mutex.Unlock()
		return
	}
	asyncWriter.draining.Store(true)
	asyncWriter.mutex.Unlock()
	asyncWriter.wg.Wait()
	asyncWriter.mutex.Lock()
	if !asyncWriter.closed.Load() {
		asyncWriter.draining.Store(false)
	}
	asyncWriter.mutex.Unlock()
}
func (asyncWriter *asyncWriter) writeAttributes(attributes WriteAttributes, fields []Field) (n int, err error) {
	if router, ok := asyncWriter.writer.(sinkRouter); ok {
		return router.routeAttributes(attributes, fields)
	}
	buf := dataPool.Get().(*bytes.Buffer)
	buf.Reset()
	if preparer, ok := asyncWriter.writer.(sinkPreparer); ok {
		body, keep, _, perr := preparer.prepareEntry(attributes, fields)
		if perr != nil {
			dataPool.Put(buf)
			return 0, perr
		}
		if !keep {
			dataPool.Put(buf)
			return 0, nil
		}
		buf.Write(body)
	} else if ferr := formatAttributes(buf, attributes, fields); ferr != nil {
		dataPool.Put(buf)
		return 0, ferr
	}
	asyncWriter.mutex.RLock()
	if asyncWriter.closed.Load() || asyncWriter.draining.Load() {
		asyncWriter.mutex.RUnlock()
		n := buf.Len()
		dataPool.Put(buf)
		asyncWriter.stats.incAsyncDropped()
		return n, nil
	}
	asyncWriter.wg.Add(1)
	select {
	case asyncWriter.ch <- buf:
		n := buf.Len()
		asyncWriter.mutex.RUnlock()
		return n, nil
	default:
		asyncWriter.wg.Done()
		n, err = asyncWriter.fallbackWrite(buf.Bytes())
		asyncWriter.mutex.RUnlock()
		if err != nil {
			asyncWriter.stats.incAsyncDropped()
		} else {
			asyncWriter.stats.incAsyncFallback()
		}
		dataPool.Put(buf)
		return n, err
	}
}
func (callerCache *callerCache) get(pc uintptr) (string, bool) {
	if m := callerCache.m.Load(); m != nil {
		if s, ok := (*m)[pc]; ok {
			return s, true
		}
	}
	return "", false
}
func (callerCache *callerCache) set(pc uintptr, s string) {
	callerCache.mutex.Lock()
	defer callerCache.mutex.Unlock()
	old := callerCache.m.Load()
	nm := make(map[uintptr]string, 1)
	if old != nil {
		nm = make(map[uintptr]string, len(*old)+1)
		for k, v := range *old {
			nm[k] = v
		}
	}
	nm[pc] = s
	callerCache.m.Store(&nm)
}
func (universalTelemetry *universalTelemetry) fatal(ctx context.Context, typeData TypeData, fields []Field) {
	attributes := WriteAttributes{
		typeData:   typeData,
		typeFormat: TypeFormat(universalTelemetry.format.Load()),
		typeLevel:  LevelFatal,
	}
	universalTelemetry.route(ctx, attributes, fields)
	writerPtr := universalTelemetry.writer.Load()
	if writerPtr != nil {
		if flusher, ok := (*writerPtr).(interface{ Flush() error }); ok {
			_ = flusher.Flush()
		}
	}
	osExit(1)
}
func (universalTelemetry *universalTelemetry) getCaller() string {
	var pcs [callerDepth + 8]uintptr
	n := runtime.Callers(2, pcs[:])
	for i := 0; i < n; i++ {
		if caller, ok := universalTelemetry.caller.get(pcs[i]); ok {
			return caller
		}
		fn := runtime.FuncForPC(pcs[i] - 1)
		if fn == nil {
			continue
		}
		name := fn.Name()
		file, line := fn.FileLine(pcs[i] - 1)
		if isInternalFrame(name, file) {
			continue
		}
		if file == "" {
			return ""
		}
		if j := strings.LastIndexAny(file, `/\`); j >= 0 {
			file = file[j+1:]
		}
		caller := file + ":" + strconv.Itoa(line)
		universalTelemetry.caller.set(pcs[i], caller)
		return caller
	}
	return ""
}
func (universalTelemetry *universalTelemetry) getLevel() TypeLevel {
	return TypeLevel(universalTelemetry.level.Load())
}
func (standardTelemetry *standardTelemetry) isIgnored(data []byte) bool {
	ignored := standardTelemetry.ignored
	if ignored == nil {
		ignored = defaultIgnoredErrors
	}
	for _, pattern := range ignored {
		if bytes.Equal(data, pattern) {
			return true
		}
		if bytes.HasPrefix(data, pattern) {
			return true
		}
		if len(data) >= len(pattern)+2 && data[len(data)-len(pattern)-2] == ':' && data[len(data)-len(pattern)-1] == ' ' && bytes.Equal(data[len(data)-len(pattern):], pattern) {
			return true
		}
	}
	return false
}
func (universalTelemetry *universalTelemetry) route(ctx context.Context, attributes WriteAttributes, fields []Field) {
	if universalTelemetry.getLevel() > attributes.typeLevel {
		return
	}
	stats := universalTelemetry.stats.Load()
	writerPtr := universalTelemetry.writer.Load()
	if writerPtr == nil || stats == nil {
		return
	}
	if attributes.typeLevel == LevelDebug || attributes.typeLevel == LevelFatal {
		attributes.caller = universalTelemetry.getCaller()
	}
	if ctx != nil && ctx != context.Background() {
		if ptr := universalTelemetry.extractor.Load(); ptr != nil {
			merged := fieldsPool.Get().(*[]Field)
			m := append((*merged)[:0], fields...)
			m = (*ptr)(ctx, m)
			fields = m
			*merged = m
			defer fieldsPool.Put(merged)
		}
	}
	theme, _ := universalTelemetry.theme.Load().(colorTheme)
	attributes.theme = theme
	writer := *writerPtr
	if sinks, ok := writer.(SinkWriter); ok {
		if _, err := sinks.WriteWithAttributes(attributes, fields); err != nil {
			stats.incFailed()
			fmt.Fprintf(DefaultWriterErr, "ulog: failed to write: %v\n", err)
		}
		return
	}
	if async, ok := writer.(interface {
		writeAttributes(WriteAttributes, []Field) (int, error)
	}); ok {
		if _, err := async.writeAttributes(attributes, fields); err != nil {
			stats.incFailed()
			fmt.Fprintf(DefaultWriterErr, "ulog: failed to write: %v\n", err)
		}
		return
	}
	buf := dataPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer dataPool.Put(buf)
	if err := formatAttributes(buf, attributes, fields); err != nil {
		stats.incFailed()
		fmt.Fprintf(DefaultWriterErr, "ulog: failed to format: %v\n", err)
		return
	}
	if _, err := writer.Write(buf.Bytes()); err != nil {
		stats.incFailed()
		fmt.Fprintf(DefaultWriterErr, "ulog: failed to write: %v\n", err)
	} else {
		stats.incSent()
		stats.addSentBytes(int64(buf.Len()))
	}
}
func (universalTelemetry *universalTelemetry) setExtractor(keys ...string) {
	if ext := newExtractor(keys...); ext != nil {
		universalTelemetry.extractor.Store(&ext)
	} else {
		universalTelemetry.extractor.Store(nil)
	}
}
func (universalTelemetry *universalTelemetry) setStatsInstance(stats *Stats) {
	if stats == nil {
		return
	}
	universalTelemetry.stats.Store(stats)
	if writerPtr := universalTelemetry.writer.Load(); writerPtr != nil {
		if asyncWriter, ok := (*writerPtr).(*asyncWriter); ok {
			asyncWriter.mutex.Lock()
			asyncWriter.stats = stats
			asyncWriter.mutex.Unlock()
		}
	}
	universalTelemetry.mutex.Lock()
	registry := universalTelemetry.statsRegistry
	name := universalTelemetry.statsName
	universalTelemetry.mutex.Unlock()
	if registry != nil && name != "" {
		registry.Register(name, stats)
	}
}
