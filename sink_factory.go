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
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"
)

// Public structures
type DiscordData struct {
	AvatarURL string `json:"avatar_url,omitempty"`
	Content   string `json:"content,omitempty"`
	TTS       bool   `json:"tts,omitempty"`
	UserName  string `json:"username,omitempty"`
}
type SinkDiscord = SinkHttp
type KafkaBatch struct {
	Records []KafkaData `json:"records"`
}
type KafkaData struct {
	Headers   map[string]string `json:"headers,omitempty"`
	Key       string            `json:"key,omitempty"`
	Partition *int32            `json:"partition,omitempty"`
	Value     json.RawMessage   `json:"value"`
}
type SinkKafka = SinkHttp
type LokiData struct {
	ResourceLogs []LokiResourceLogs `json:"resourceLogs"`
}
type LokiLogRecord struct {
	Attributes           []OTLPAttribute `json:"attributes,omitempty"`
	Body                 OTLPAnyValue    `json:"body"`
	Flags                uint32          `json:"flags,omitempty"`
	ObservedTimeUnixNano string          `json:"observedTimeUnixNano,omitempty"`
	SeverityNumber       int             `json:"severityNumber,omitempty"`
	SeverityText         string          `json:"severityText,omitempty"`
	SpanID               string          `json:"spanId,omitempty"`
	TimeUnixNano         string          `json:"timeUnixNano"`
	TraceID              string          `json:"traceId,omitempty"`
}
type LokiResourceLogs struct {
	Resource  OTLPResource    `json:"resource"`
	ScopeLogs []LokiScopeLogs `json:"scopeLogs"`
}
type LokiScopeLogs struct {
	LogRecords []LokiLogRecord `json:"logRecords"`
	Scope      OTLPScope       `json:"scope"`
}
type SinkLoki = SinkHttp
type PrometheusData struct {
	ResourceStats []PrometheusResourceStats `json:"resourceStats"`
}
type PrometheusDataPoint struct {
	AsDouble     float64         `json:"asDouble"`
	Attributes   []OTLPAttribute `json:"attributes,omitempty"`
	TimeUnixNano string          `json:"timeUnixNano"`
}
type PrometheusGauge struct {
	DataPoints []PrometheusDataPoint `json:"dataPoints"`
}
type PrometheusHistogram struct {
	AggregationTemporality int                        `json:"aggregationTemporality"`
	DataPoints             []PrometheusHistogramPoint `json:"dataPoints"`
}
type PrometheusHistogramPoint struct {
	Attributes     []OTLPAttribute `json:"attributes,omitempty"`
	BucketCounts   []string        `json:"bucketCounts"`
	Count          string          `json:"count"`
	ExplicitBounds []float64       `json:"explicitBounds"`
	Sum            *float64        `json:"sum,omitempty"`
	TimeUnixNano   string          `json:"timeUnixNano"`
}
type PrometheusMetric struct {
	Gauge     *PrometheusGauge     `json:"gauge,omitempty"`
	Histogram *PrometheusHistogram `json:"histogram,omitempty"`
	Name      string               `json:"name"`
	Sum       *PrometheusSum       `json:"sum,omitempty"`
}
type PrometheusResourceStats struct {
	Resource   OTLPResource           `json:"resource"`
	ScopeStats []PrometheusScopeStats `json:"scopeStats"`
}
type PrometheusScopeStats struct {
	Stats []PrometheusMetric `json:"metrics"`
	Scope OTLPScope          `json:"scope"`
}
type PrometheusSum struct {
	AggregationTemporality int                   `json:"aggregationTemporality"`
	DataPoints             []PrometheusDataPoint `json:"dataPoints"`
	IsMonotonic            bool                  `json:"isMonotonic"`
}
type SinkPrometheus = SinkHttp
type SlackData struct {
	Channel   string `json:"channel,omitempty"`
	IconEmoji string `json:"icon_emoji,omitempty"`
	IconURL   string `json:"icon_url,omitempty"`
	Text      string `json:"text"`
	UserName  string `json:"username,omitempty"`
}
type SinkSlack = SinkHttp
type TelegramData struct {
	ChatID    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode,omitempty"`
}
type SinkTelegram = SinkHttp
type TempoData struct {
	ResourceSpans []TempoResourceSpans `json:"resourceSpans"`
}
type TempoLink struct {
	Attributes []OTLPAttribute `json:"attributes,omitempty"`
	SpanID     string          `json:"spanId"`
	TraceID    string          `json:"traceId"`
	TraceState string          `json:"traceState,omitempty"`
}
type TempoResourceSpans struct {
	Resource   OTLPResource     `json:"resource"`
	ScopeSpans []TempoScopeSpan `json:"scopeSpans"`
}
type TempoScopeSpan struct {
	Scope OTLPScope   `json:"scope"`
	Spans []TempoSpan `json:"spans"`
}
type TempoSpan struct {
	Attributes        []OTLPAttribute `json:"attributes,omitempty"`
	EndTimeUnixNano   string          `json:"endTimeUnixNano"`
	Flags             uint32          `json:"flags,omitempty"`
	Kind              TypeKind        `json:"kind"`
	Links             []TempoLink     `json:"links,omitempty"`
	Name              string          `json:"name"`
	ParentSpanID      string          `json:"parentSpanId,omitempty"`
	SpanID            string          `json:"spanId"`
	StartTimeUnixNano string          `json:"startTimeUnixNano"`
	Status            TempoStatus     `json:"status,omitempty"`
	TraceID           string          `json:"traceId"`
	TraceState        string          `json:"traceState,omitempty"`
}
type TempoStatus struct {
	Code    TypeStatus `json:"code,omitempty"`
	Message string     `json:"message,omitempty"`
}
type SinkTempo = SinkHttp
type WeComData struct {
	Content string `json:"content"`
	MsgType string `json:"msgtype"`
}
type SinkWeCom = SinkHttp
type OTLPAnyValue struct {
	ArrayValue  []OTLPAnyValue `json:"arrayValue,omitempty"`
	BoolValue   *bool          `json:"boolValue,omitempty"`
	DoubleValue *float64       `json:"doubleValue,omitempty"`
	IntValue    *string        `json:"intValue,omitempty"`
	StringValue *string        `json:"stringValue,omitempty"`
}
type OTLPAttribute struct {
	Key   string       `json:"key"`
	Value OTLPAnyValue `json:"value"`
}
type OTLPResource struct {
	Attributes []OTLPAttribute `json:"attributes"`
}
type OTLPScope struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
}
type SinkOTLP struct {
	Logs    *SinkLoki
	Metrics *SinkPrometheus
	Traces  *SinkTempo
}

// Public constructors
func NewSinkDiscord(webhookURL, userName, avatarURL string, tts bool, options ...httpOptions) (*SinkDiscord, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelError),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			data, err := getUniversalAlertData(fields)
			if err != nil {
				return nil, fmt.Errorf("invalid alert data: %w", err)
			}
			discordData := DiscordData{
				AvatarURL: avatarURL,
				Content:   data,
				TTS:       tts,
				UserName:  userName,
			}
			return json.Marshal(discordData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
		WithHttpMethod("POST"),
		WithHttpTimeout(10 * time.Second),
	}, options...)...)
}
func NewSinkKafka(endPoint, topic string, options ...httpOptions) (*SinkKafka, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	return NewSinkHttp(baseURL+"/topics/"+topic, append([]httpOptions{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchBytes(800 * 1024),
		WithHttpBatchMerger(mergeKafkaBatch),
		WithHttpFilterLevel(LevelInfo),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			data, err := getKafkaData(attributes, fields)
			if err != nil {
				return nil, fmt.Errorf("invalid kafka data: %w", err)
			}
			records := KafkaBatch{
				Records: []KafkaData{{
					Key:   data.key,
					Value: data.value,
				}},
			}
			return json.Marshal(records)
		}),
		WithHttpHeader("Content-Type", "application/vnd.kafka.json.v2+json"),
		WithHttpHeader("Accept", "application/vnd.kafka.v2+json"),
		WithHttpMethod("POST"),
		WithHttpTimeout(10 * time.Second),
	}, options...)...)
}
func NewSinkLoki(endPoint string, options ...httpOptions) (*SinkLoki, error) {
	baseURL := strings.TrimRight(endPoint, "/") + "/logs"
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchMerger(mergeProtobuf),
		WithHttpFilterLevel(LevelInfo),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			otlp := formatOpenTelemetryAttributes(fields, skipKeysLoki...)
			data, err := getLokiData(fields)
			if err != nil {
				return nil, err
			}
			return encodeProtobufLogs(otlp, attributes, data)
		}),
		WithHttpHeader("Content-Type", "application/x-protobuf"),
		WithHttpTimeout(30 * time.Second),
	}, options...)...)
}
func NewSinkOTLP(endPoint string, options ...httpOptions) (*SinkOTLP, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	personalChannel := func(suffix string) []httpOptions {
		local := append([]httpOptions{}, WithHttpStatsInstance(NewStats()))
		local = append(local, options...)
		return append(local, withHttpStatsSuffix(suffix))
	}
	sinkLoki, errLoki := NewSinkLoki(baseURL, personalChannel("-logs")...)
	if errLoki != nil {
		return nil, fmt.Errorf("ulog: otlp logs sink: %w", errLoki)
	}
	sinkPrometheus, errPrometheus := NewSinkPrometheus(baseURL, personalChannel("-metrics")...)
	if errPrometheus != nil {
		_ = sinkLoki.Close()
		return nil, fmt.Errorf("ulog: otlp metrics sink: %w", errPrometheus)
	}
	sinkTempo, errTempo := NewSinkTempo(baseURL, personalChannel("-traces")...)
	if errTempo != nil {
		_ = sinkLoki.Close()
		_ = sinkPrometheus.Close()
		return nil, fmt.Errorf("ulog: otlp traces sink: %w", errTempo)
	}
	return &SinkOTLP{
		Logs:    sinkLoki,
		Metrics: sinkPrometheus,
		Traces:  sinkTempo,
	}, nil
}
func NewSinkPrometheus(endPoint string, options ...httpOptions) (*SinkPrometheus, error) {
	baseURL := strings.TrimRight(endPoint, "/") + "/metrics"
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchMerger(mergeProtobuf),
		WithHttpFilterType(DataMetric),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			otlp := formatOpenTelemetryAttributes(fields, skipKeysPrometheus...)
			data, err := getPrometheusData(fields)
			if err != nil {
				return nil, err
			}
			return encodeProtobufMetrics(otlp, data)
		}),
		WithHttpHeader("Content-Type", "application/x-protobuf"),
		WithHttpTimeout(30 * time.Second),
	}, options...)...)
}
func NewSinkSlack(webhookURL, userName, iconEmoji, iconURL, channel string, options ...httpOptions) (*SinkSlack, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelError),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			data, err := getUniversalAlertData(fields)
			if err != nil {
				return nil, fmt.Errorf("invalid alert data: %w", err)
			}
			slackData := SlackData{
				Channel:   channel,
				IconEmoji: iconEmoji,
				IconURL:   iconURL,
				Text:      data,
				UserName:  userName,
			}
			return json.Marshal(slackData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
		WithHttpMethod("POST"),
		WithHttpTimeout(10 * time.Second),
	}, options...)...)
}
func NewSinkTelegram(webhookURL, chatID string, options ...httpOptions) (*SinkTelegram, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelError),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			data, err := getUniversalAlertData(fields)
			if err != nil {
				return nil, fmt.Errorf("invalid alert data: %w", err)
			}
			telegramData := TelegramData{
				ChatID:    chatID,
				Text:      data,
				ParseMode: "HTML",
			}
			return json.Marshal(telegramData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
		WithHttpMethod("POST"),
		WithHttpTimeout(10 * time.Second),
	}, options...)...)
}
func NewSinkTempo(endPoint string, options ...httpOptions) (*SinkTempo, error) {
	baseURL := strings.TrimRight(endPoint, "/") + "/traces"
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchMerger(mergeProtobuf),
		WithHttpFilterType(DataTrace),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			otlp := formatOpenTelemetryAttributes(fields, skipKeysTempo...)
			data, err := getTempoData(fields)
			if err != nil {
				return nil, fmt.Errorf("invalid trace data: %w", err)
			}
			return encodeProtobufTraces(otlp, data)
		}),
		WithHttpHeader("Content-Type", "application/x-protobuf"),
		WithHttpTimeout(30 * time.Second),
	}, options...)...)
}
func NewSinkWeCom(webhookURL string, options ...httpOptions) (*SinkWeCom, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpOptions{
		WithHttpDisabledBatch(),
		WithHttpFilterLevel(LevelError),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			data, err := getUniversalAlertData(fields)
			if err != nil {
				return nil, fmt.Errorf("invalid alert data: %w", err)
			}
			wechatData := WeComData{
				Content: data,
				MsgType: "markdown",
			}
			return json.Marshal(wechatData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
		WithHttpMethod("POST"),
		WithHttpTimeout(10 * time.Second),
	}, options...)...)
}

// Public functions
func Base64Auth(instanceID, token string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(instanceID+":"+token))
}

// Public methods
func (sinkOTLP *SinkOTLP) Close() error {
	var errs []error
	if sinkOTLP.Logs != nil {
		if err := sinkOTLP.Logs.Close(); err != nil {
			errs = append(errs, fmt.Errorf("otlp logs: %w", err))
		}
	}
	if sinkOTLP.Metrics != nil {
		if err := sinkOTLP.Metrics.Close(); err != nil {
			errs = append(errs, fmt.Errorf("otlp metrics: %w", err))
		}
	}
	if sinkOTLP.Traces != nil {
		if err := sinkOTLP.Traces.Close(); err != nil {
			errs = append(errs, fmt.Errorf("otlp traces: %w", err))
		}
	}
	return errors.Join(errs...)
}
func (sinkOTLP *SinkOTLP) Write(p []byte) (int, error) {
	return 0, fmt.Errorf("ulog: SinkOTLP requires WriteWithAttributes (typeData is required)")
}
func (sinkOTLP *SinkOTLP) WriteWithAttributes(attributes WriteAttributes, fields []Field) (int, error) {
	switch attributes.typeData {
	case DataLog:
		if sinkOTLP.Logs == nil {
			return 0, fmt.Errorf("ulog: SinkOTLP logs sink is nil")
		}
		return sinkOTLP.Logs.WriteWithAttributes(attributes, fields)
	case DataMetric:
		if sinkOTLP.Metrics == nil {
			return 0, fmt.Errorf("ulog: SinkOTLP metrics sink is nil")
		}
		return sinkOTLP.Metrics.WriteWithAttributes(attributes, fields)
	case DataTrace:
		if sinkOTLP.Traces == nil {
			return 0, fmt.Errorf("ulog: SinkOTLP traces sink is nil")
		}
		return sinkOTLP.Traces.WriteWithAttributes(attributes, fields)
	default:
		return 0, fmt.Errorf("ulog: SinkOTLP unknown typeData: %v", attributes.typeData)
	}
}

// Private types
type protobufDouble float64 // Double
type protobufFixed32 uint32 // Fixed32, Sfixed32
type protobufFixed64 uint64 // Fixed64, Sfixed64
type protobufVarint uint64  // Bool, Enum, Int32/64, Uint32/64

// Private constants
const (
	noKeyPriority            = 4
	traceFlagsSampled uint32 = 1 << 0 // W3C: sampled
)
const (
	wireVarint  = 0
	wireFixed64 = 1
	wireBytes   = 2
	wireFixed32 = 5
)

// Private variables
var (
	_ SinkWriter = (*SinkOTLP)(nil)
	_ io.Closer  = (*SinkOTLP)(nil)
)
var (
	idNormalizers = []idNormalizer{
		{key: "trace_id", normalize: normalizeTraceID, priority: 0},
		{key: "span_id", normalize: normalizeSpanID, priority: 3},
	}
	processStart = time.Now()
	skipKeysLoki = []string{
		// structural: consumed by the encoder
		"message", "trace_id", "span_id", "flags",
	}
	skipKeysPrometheus = []string{
		// structural: consumed by the encoder
		"name", "value", "type", "count", "sum", "bucket_counts", "explicit_bounds", "flags",
		// high-cardinality: must not become labels
		"trace_id", "span_id", "parent_span_id", "user_id",
	}
	skipKeysTempo = []string{
		// structural: consumed by the encoder
		"name", "kind", "links", "trace_id", "span_id", "parent_span_id", "duration", "start_time", "status", "status_message", "trace_state", "flags",
	}
)

// Private structures
type idNormalizer struct {
	key       string
	normalize func(string) (string, error)
	priority  int
}
type kafkaData struct {
	key   string
	value []byte
}
type lokiData struct {
	flags   uint32
	message string
	spanID  string
	traceID string
}
type otlpData struct {
	record   []OTLPAttribute
	resource []OTLPAttribute
}
type prometheusData struct {
	buckets []uint64
	bounds  []float64
	count   uint64
	format  string
	name    string
	spanID  string
	sum     float64
	traceID string
	value   float64
}
type tempoData struct {
	duration      int64
	flags         uint32
	kind          TypeKind
	links         []TempoLink
	name          string
	parentSpanID  string
	spanID        string
	startTime     int64
	statusCode    TypeStatus
	statusMessage string
	traceID       string
	traceState    string
}

// Private functions
func appendOpenTelemetryAttributeRecord(attrs *[]OTLPAttribute, f Field) {
	switch f.typeValue {
	case FieldString:
		v := f.valueString
		switch f.nameKey {
		case "trace_id":
			normalized, err := normalize("trace_id", v)
			if err != nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: skipping invalid trace_id: %v\n", err)
				return
			}
			v = normalized
		case "span_id":
			normalized, err := normalize("span_id", v)
			if err != nil {
				fmt.Fprintf(DefaultWriterErr, "ulog: skipping invalid span_id: %v\n", err)
				return
			}
			v = normalized
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{StringValue: &v},
		})
	case FieldInt:
		v := fmt.Sprintf("%d", f.valueInt)
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{IntValue: &v},
		})
	case FieldInt64:
		v := fmt.Sprintf("%d", f.valueInt64)
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{IntValue: &v},
		})
	case FieldFloat64:
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{DoubleValue: &f.valueFloat64},
		})
	case FieldBool:
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{BoolValue: &f.valueBool},
		})
	case FieldDuration:
		v := f.valueDuration.String()
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{StringValue: &v},
		})
	case FieldTime:
		v := f.valueTime.Format(time.RFC3339Nano)
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{StringValue: &v},
		})
	case FieldStrings:
		arr := make([]OTLPAnyValue, len(f.valueStrings))
		for i, v := range f.valueStrings {
			arr[i] = OTLPAnyValue{StringValue: &v}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	case FieldInts:
		arr := make([]OTLPAnyValue, len(f.valueInts))
		for i, v := range f.valueInts {
			s := fmt.Sprintf("%d", v)
			arr[i] = OTLPAnyValue{IntValue: &s}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	case FieldInts64:
		arr := make([]OTLPAnyValue, len(f.valueInts64))
		for i, v := range f.valueInts64 {
			s := fmt.Sprintf("%d", v)
			arr[i] = OTLPAnyValue{IntValue: &s}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	case FieldFloats64:
		arr := make([]OTLPAnyValue, len(f.valueFloats64))
		for i, v := range f.valueFloats64 {
			arr[i] = OTLPAnyValue{DoubleValue: &v}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	case FieldBools:
		arr := make([]OTLPAnyValue, len(f.valueBools))
		for i, v := range f.valueBools {
			arr[i] = OTLPAnyValue{BoolValue: &v}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	case FieldDurations:
		arr := make([]OTLPAnyValue, len(f.valueDurations))
		for i, v := range f.valueDurations {
			s := v.String()
			arr[i] = OTLPAnyValue{StringValue: &s}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	case FieldTimes:
		arr := make([]OTLPAnyValue, len(f.valueTimes))
		for i, v := range f.valueTimes {
			s := v.Format(time.RFC3339Nano)
			arr[i] = OTLPAnyValue{StringValue: &s}
		}
		*attrs = append(*attrs, OTLPAttribute{
			Key:   f.nameKey,
			Value: OTLPAnyValue{ArrayValue: arr},
		})
	}
}
func encodeProtobufLink(l TempoLink) ([]byte, error) {
	traceID, err := hex.DecodeString(l.TraceID)
	if err != nil || len(traceID) != 16 {
		return nil, fmt.Errorf("invalid link trace_id %q", l.TraceID)
	}
	spanID, err := hex.DecodeString(l.SpanID)
	if err != nil || len(spanID) != 8 {
		return nil, fmt.Errorf("invalid link span_id %q", l.SpanID)
	}
	var link []byte
	link = protobufAppend(link, 1, traceID)
	link = protobufAppend(link, 2, spanID)
	if l.TraceState != "" {
		link = protobufAppend(link, 3, l.TraceState)
	}
	for _, la := range l.Attributes {
		link = protobufAppendKeyValue(link, 4, la)
	}
	return link, nil
}
func encodeProtobufLogs(otlp otlpData, attributes WriteAttributes, data lokiData) ([]byte, error) {
	nowNano := protobufFixed64(uint64(time.Now().UnixNano()))
	var record []byte
	record = protobufAppend(record, 1, nowNano)                                     // time_unix_nano (fixed64)
	record = protobufAppend(record, 2, int64(getLevelNumber(attributes.typeLevel))) // severity_number (enum → varint)
	record = protobufAppend(record, 3, getLevelText(attributes.typeLevel))          // severity_text (string)
	record = protobufAppend(record, 5, protobufAppend(nil, 1, data.message))        // body (AnyValue)
	if data.traceID != "" {
		traceID, err := hex.DecodeString(data.traceID)
		if err != nil || len(traceID) != 16 {
			return nil, fmt.Errorf("encodeProtobufLogs: invalid trace_id %q", data.traceID)
		}
		record = protobufAppend(record, 9, traceID) // trace_id (bytes)
	}
	if data.spanID != "" {
		spanID, err := hex.DecodeString(data.spanID)
		if err != nil || len(spanID) != 8 {
			return nil, fmt.Errorf("encodeProtobufLogs: invalid span_id %q", data.spanID)
		}
		record = protobufAppend(record, 10, spanID) // span_id (bytes)
	}
	if data.flags != 0 {
		record = protobufAppend(record, 8, protobufFixed32(data.flags)) // flags (fixed32)
	}
	for _, a := range otlp.record {
		record = protobufAppendKeyValue(record, 6, a) // attributes
	}
	record = protobufAppend(record, 11, nowNano) // observed_time_unix_nano (fixed64)
	scope := protobufAppend(nil, 1, UlogName)
	scope = protobufAppend(scope, 2, UlogVersion)
	scopeLogs := protobufAppend(nil, 1, scope)
	scopeLogs = protobufAppend(scopeLogs, 2, record)
	var resource []byte
	for _, a := range otlp.resource {
		resource = protobufAppendKeyValue(resource, 1, a)
	}
	resourceLogs := protobufAppend(nil, 1, resource)
	resourceLogs = protobufAppend(resourceLogs, 2, scopeLogs)
	return protobufAppend(nil, 1, resourceLogs), nil
}
func encodeProtobufMetrics(otlp otlpData, data prometheusData) ([]byte, error) {
	startNano := protobufFixed64(uint64(processStart.UnixNano()))
	nowNano := protobufFixed64(uint64(time.Now().UnixNano()))
	var exemplar []byte
	if data.format == "counter" && data.traceID != "" && data.spanID != "" {
		traceID, err := hex.DecodeString(data.traceID)
		if err == nil && len(traceID) == 16 {
			spanID, spanErr := hex.DecodeString(data.spanID)
			if spanErr == nil && len(spanID) == 8 {
				exemplar = protobufAppend(exemplar, 2, nowNano)                    // time_unix_nano (fixed64)
				exemplar = protobufAppend(exemplar, 3, protobufDouble(data.value)) // as_double
				exemplar = protobufAppend(exemplar, 4, spanID)                     // span_id (bytes)
				exemplar = protobufAppend(exemplar, 5, traceID)                    // trace_id (bytes)
			}
		}
	}
	var metric []byte
	metric = protobufAppend(metric, 1, data.name) // name
	switch data.format {
	case "counter":
		var dp []byte
		dp = protobufAppend(dp, 2, startNano)                  // start_time_unix_nano (fixed64)
		dp = protobufAppend(dp, 3, nowNano)                    // time_unix_nano (fixed64)
		dp = protobufAppend(dp, 4, protobufDouble(data.value)) // as_double
		if exemplar != nil {
			dp = protobufAppend(dp, 5, exemplar) // exemplars
		}
		for _, a := range otlp.record {
			dp = protobufAppendKeyValue(dp, 7, a) // attributes
		}
		var sum []byte
		sum = protobufAppend(sum, 1, dp)       // data_points
		sum = protobufAppend(sum, 2, int64(2)) // aggregation_temporality: CUMULATIVE
		sum = protobufAppend(sum, 3, true)     // is_monotonic
		metric = protobufAppend(metric, 7, sum)
	case "gauge":
		var dp []byte
		dp = protobufAppend(dp, 3, nowNano)                    // time_unix_nano
		dp = protobufAppend(dp, 4, protobufDouble(data.value)) // as_double
		for _, a := range otlp.record {
			dp = protobufAppendKeyValue(dp, 7, a) // attributes
		}
		var gauge []byte
		gauge = protobufAppend(gauge, 1, dp) // data_points
		metric = protobufAppend(metric, 5, gauge)
	case "histogram":
		var point []byte
		point = protobufAppend(point, 2, startNano)                   // start_time_unix_nano
		point = protobufAppend(point, 3, nowNano)                     // time_unix_nano
		point = protobufAppend(point, 4, protobufFixed64(data.count)) // count (fixed64)
		point = protobufAppend(point, 5, protobufDouble(data.sum))    // sum
		var packedBC []byte
		for _, c := range data.buckets {
			var buf [8]byte
			binary.LittleEndian.PutUint64(buf[:], c)
			packedBC = append(packedBC, buf[:]...)
		}
		point = protobufAppend(point, 6, packedBC)
		var packedEB []byte
		for _, b := range data.bounds {
			var buf [8]byte
			binary.LittleEndian.PutUint64(buf[:], math.Float64bits(b))
			packedEB = append(packedEB, buf[:]...)
		}
		point = protobufAppend(point, 7, packedEB)
		for _, a := range otlp.record {
			point = protobufAppendKeyValue(point, 9, a) // attributes
		}
		var histogram []byte
		histogram = protobufAppend(histogram, 1, point)    // data_points
		histogram = protobufAppend(histogram, 2, int64(2)) // aggregation_temporality
		metric = protobufAppend(metric, 9, histogram)
	}
	scope := protobufAppend(nil, 1, UlogName)
	scope = protobufAppend(scope, 2, UlogVersion)
	scopeMetrics := protobufAppend(nil, 1, scope)
	scopeMetrics = protobufAppend(scopeMetrics, 2, metric)
	var resource []byte
	for _, a := range otlp.resource {
		resource = protobufAppendKeyValue(resource, 1, a)
	}
	resourceMetrics := protobufAppend(nil, 1, resource)
	resourceMetrics = protobufAppend(resourceMetrics, 2, scopeMetrics)
	return protobufAppend(nil, 1, resourceMetrics), nil
}
func encodeProtobufTraces(otlp otlpData, data tempoData) ([]byte, error) {
	now := time.Now()
	var startNano, endNano int64
	if data.startTime > 0 {
		startNano = data.startTime
		endNano = startNano + data.duration
	} else {
		endNano = now.UnixNano()
		startNano = endNano - data.duration
	}
	traceID, err := hex.DecodeString(data.traceID)
	if err != nil || len(traceID) != 16 {
		return nil, fmt.Errorf("encodeProtobufTraces: invalid trace_id %q", data.traceID)
	}
	spanID, err := hex.DecodeString(data.spanID)
	if err != nil || len(spanID) != 8 {
		return nil, fmt.Errorf("encodeProtobufTraces: invalid span_id %q", data.spanID)
	}
	var span []byte
	span = protobufAppend(span, 1, traceID) // trace_id (bytes)
	span = protobufAppend(span, 2, spanID)  // span_id (bytes)
	if data.traceState != "" {
		span = protobufAppend(span, 3, data.traceState) // trace_state (string)
	}
	if data.parentSpanID != "" {
		parent, err := hex.DecodeString(data.parentSpanID)
		if err != nil || len(parent) != 8 {
			return nil, fmt.Errorf("encodeProtobufTraces: invalid parent_span_id %q", data.parentSpanID)
		}
		span = protobufAppend(span, 4, parent) // parent_span_id (bytes)
	}
	span = protobufAppend(span, 5, data.name)                          // name (string)
	span = protobufAppend(span, 6, int64(data.kind))                   // kind (enum → varint)
	span = protobufAppend(span, 7, protobufFixed64(uint64(startNano))) // start_time_unix_nano
	span = protobufAppend(span, 8, protobufFixed64(uint64(endNano)))   // end_time_unix_nano
	for _, a := range otlp.record {
		span = protobufAppendKeyValue(span, 9, a) // attributes
	}
	for _, l := range data.links {
		link, err := encodeProtobufLink(l)
		if err != nil {
			return nil, fmt.Errorf("encodeProtobufTraces: %w", err)
		}
		span = protobufAppend(span, 13, link) // links (bytes)
	}
	if data.statusCode != 0 || data.statusMessage != "" {
		var status []byte
		if data.statusMessage != "" {
			status = protobufAppend(status, 2, data.statusMessage) // message (string)
		}
		if data.statusCode != 0 {
			status = protobufAppend(status, 3, int64(data.statusCode)) // code (varint)
		}
		span = protobufAppend(span, 15, status) // status (bytes)
	}
	if data.flags != 0 {
		span = protobufAppend(span, 16, protobufFixed32(uint32(data.flags))) // flags (fixed32)
	}
	scope := protobufAppend(nil, 1, UlogName)
	scope = protobufAppend(scope, 2, UlogVersion)
	scopeSpans := protobufAppend(nil, 1, scope)
	scopeSpans = protobufAppend(scopeSpans, 2, span)
	var resource []byte
	for _, a := range otlp.resource {
		resource = protobufAppendKeyValue(resource, 1, a)
	}
	resourceSpans := protobufAppend(nil, 1, resource)
	resourceSpans = protobufAppend(resourceSpans, 2, scopeSpans)
	return protobufAppend(nil, 1, resourceSpans), nil
}
func formatOpenTelemetryAttributes(fields []Field, skipKeys ...string) otlpData {
	result := otlpData{
		resource: make([]OTLPAttribute, 0, 8),
		record:   make([]OTLPAttribute, 0, len(fields)),
	}
	for _, f := range fields {
		if f.typeValue == FieldString {
			switch f.nameKey {
			case "environment":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "deployment.environment.name",
					Value: OTLPAnyValue{StringValue: &f.valueString},
				})
				continue
			case "host_id":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "host.id",
					Value: OTLPAnyValue{StringValue: &f.valueString},
				})
				continue
			case "instance_id":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "service.instance.id",
					Value: OTLPAnyValue{StringValue: &f.valueString},
				})
				continue
			case "service":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "service.name",
					Value: OTLPAnyValue{StringValue: &f.valueString},
				})
				continue
			case "namespace":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "service.namespace",
					Value: OTLPAnyValue{StringValue: &f.valueString},
				})
				continue
			case "version":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "service.version",
					Value: OTLPAnyValue{StringValue: &f.valueString},
				})
				continue
			}
		}
		skip := false
		for _, k := range skipKeys {
			if f.nameKey == k {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		appendOpenTelemetryAttributeRecord(&result.record, f)
	}
	sdkLanguage := UlogLanguage
	sdkName := UlogName
	sdkVersion := UlogVersion
	result.resource = append(result.resource,
		OTLPAttribute{
			Key:   "telemetry.sdk.language",
			Value: OTLPAnyValue{StringValue: &sdkLanguage},
		},
		OTLPAttribute{
			Key:   "telemetry.sdk.name",
			Value: OTLPAnyValue{StringValue: &sdkName},
		},
		OTLPAttribute{
			Key:   "telemetry.sdk.version",
			Value: OTLPAnyValue{StringValue: &sdkVersion},
		},
	)
	return result
}
func getKafkaData(attributes WriteAttributes, fields []Field) (kafkaData, error) {
	key := ""
	keyPriority := noKeyPriority
	now := time.Now()
	value := make(map[string]any, len(fields)+3)
	for _, field := range fields {
		normalizedValue := getUniversalFieldValue(field)
		if field.typeValue == FieldString {
			if p, ok := getKafkaDataKeyPriority(field.nameKey); ok && p < keyPriority {
				normalized, normErr := normalize(field.nameKey, field.valueString)
				if normErr != nil {
					DefaultStats().incFormatterRejected()
					keyPriority = p
				} else {
					normalizedValue = normalized
					key = normalized
					keyPriority = p
				}
			}
		}
		value[field.nameKey] = normalizedValue
	}
	value["_level"] = getLevelText(attributes.typeLevel)
	value["_timestamp"] = now.Format(time.RFC3339Nano)
	value["_type"] = getTypeTelemetry(attributes.typeData)
	valueJSON, err := json.Marshal(value)
	if err != nil {
		return kafkaData{}, fmt.Errorf("failed to marshal value: %w", err)
	}
	return kafkaData{
		key:   key,
		value: valueJSON,
	}, nil
}
func getKafkaDataKeyPriority(name string) (int, bool) {
	for _, n := range idNormalizers {
		if n.key == name {
			return n.priority, true
		}
	}
	return noKeyPriority, false
}
func getLokiData(fields []Field) (lokiData, error) {
	var result lokiData
	for _, f := range fields {
		switch f.nameKey {
		case "flags":
			switch f.typeValue {
			case FieldInt:
				result.flags = uint32(f.valueInt)
			case FieldInt64:
				result.flags = uint32(f.valueInt64)
			default:
				return lokiData{}, fmt.Errorf("loki flags must be int or int64, got type: %d", f.typeValue)
			}
		case "message":
			if f.typeValue == FieldString {
				result.message = f.valueString
			} else {
				return lokiData{}, fmt.Errorf("loki message must be string, got type: %d", f.typeValue)
			}
		case "trace_id":
			if f.typeValue == FieldString {
				normalized, normErr := normalize("trace_id", f.valueString)
				if normErr != nil {
					return lokiData{}, fmt.Errorf("invalid trace_id: %w", normErr)
				}
				result.traceID = normalized
				if result.flags == 0 {
					result.flags = traceFlagsSampled
				}
			} else {
				return lokiData{}, fmt.Errorf("loki trace_id must be string, got type: %d", f.typeValue)
			}
		case "span_id":
			if f.typeValue == FieldString {
				normalized, normErr := normalize("span_id", f.valueString)
				if normErr != nil {
					return lokiData{}, fmt.Errorf("invalid span_id: %w", normErr)
				}
				result.spanID = normalized
				if result.flags == 0 {
					result.flags = traceFlagsSampled
				}
			} else {
				return lokiData{}, fmt.Errorf("loki span_id must be string, got type: %d", f.typeValue)
			}
		}
	}
	if result.message == "" {
		return lokiData{}, fmt.Errorf("loki message is required (use String(\"message\", ...))")
	}
	return result, nil
}
func getPrometheusData(fields []Field) (prometheusData, error) {
	var result prometheusData
	for _, field := range fields {
		switch field.nameKey {
		case "name":
			if field.typeValue == FieldString {
				result.name = field.valueString
			} else {
				return prometheusData{}, fmt.Errorf("metric name must be string, got type: %d", field.typeValue)
			}
		case "value":
			switch field.typeValue {
			case FieldFloat64:
				result.value = field.valueFloat64
			case FieldInt64:
				result.value = float64(field.valueInt64)
			case FieldInt:
				result.value = float64(field.valueInt)
			case FieldDuration:
				result.value = float64(field.valueDuration.Milliseconds())
			default:
				return prometheusData{}, fmt.Errorf("metric value must be float64, int, int64 or duration, got type: %d", field.typeValue)
			}
		case "type":
			if field.typeValue == FieldString {
				switch field.valueString {
				case "counter", "gauge", "histogram":
					result.format = field.valueString
				default:
					return prometheusData{}, fmt.Errorf("metric type must be \"counter\"|\"gauge\"|\"histogram\", got %q", field.valueString)
				}
			} else {
				return prometheusData{}, fmt.Errorf("metric type must be string, got type: %d", field.typeValue)
			}
		case "count":
			switch field.typeValue {
			case FieldInt64:
				result.count = uint64(field.valueInt64)
			case FieldInt:
				result.count = uint64(field.valueInt)
			default:
				return prometheusData{}, fmt.Errorf("metric count must be int or int64, got type: %d", field.typeValue)
			}
		case "sum":
			if field.typeValue == FieldFloat64 {
				result.sum = field.valueFloat64
			} else {
				return prometheusData{}, fmt.Errorf("metric sum must be float64, got type: %d", field.typeValue)
			}
		case "bucket_counts":
			switch field.typeValue {
			case FieldInts64:
				result.buckets = make([]uint64, len(field.valueInts64))
				for i, v := range field.valueInts64 {
					result.buckets[i] = uint64(v)
				}
			case FieldInts:
				result.buckets = make([]uint64, len(field.valueInts))
				for i, v := range field.valueInts {
					result.buckets[i] = uint64(v)
				}
			default:
				return prometheusData{}, fmt.Errorf("metric bucket_counts must be int or int64, got type: %d", field.typeValue)
			}
		case "explicit_bounds":
			if field.typeValue == FieldFloats64 {
				result.bounds = field.valueFloats64
			} else {
				return prometheusData{}, fmt.Errorf("metric explicit_bounds must be float64, got type: %d", field.typeValue)
			}
		case "trace_id":
			if field.typeValue == FieldString {
				if normalized, normErr := normalize("trace_id", field.valueString); normErr == nil {
					result.traceID = normalized
				}
			}
		case "span_id":
			if field.typeValue == FieldString {
				if normalized, normErr := normalize("span_id", field.valueString); normErr == nil {
					result.spanID = normalized
				}
			}
		}
	}
	if result.name == "" {
		return prometheusData{}, fmt.Errorf("metric name is required (use String(\"name\", ...))")
	}
	if result.format == "" {
		return prometheusData{}, fmt.Errorf("metric type is required (use String(\"type\", \"counter\"|\"gauge\"|\"histogram\"))")
	}
	if result.format == "histogram" && len(result.buckets) == 0 {
		return prometheusData{}, fmt.Errorf("histogram metric requires non-empty bucket_counts")
	}
	return result, nil
}
func getTempoData(fields []Field) (tempoData, error) {
	var (
		hasDuration bool
		hasName     bool
		hasSpan     bool
		hasTrace    bool
		rawStatus   string
		result      tempoData
	)
	for _, f := range fields {
		switch f.nameKey {
		case "flags":
			switch f.typeValue {
			case FieldInt:
				result.flags = uint32(f.valueInt)
			case FieldInt64:
				result.flags = uint32(f.valueInt64)
			default:
				return tempoData{}, fmt.Errorf("tempo flags must be int or int64, got type: %d", f.typeValue)
			}
		case "trace_id":
			if f.typeValue != FieldString {
				return tempoData{}, fmt.Errorf("tempo trace_id must be string, got type: %d", f.typeValue)
			}
			traceID, err := normalize("trace_id", f.valueString)
			if err != nil {
				return tempoData{}, fmt.Errorf("invalid trace_id: %w", err)
			}
			result.traceID = traceID
			hasTrace = true
		case "span_id":
			if f.typeValue != FieldString {
				return tempoData{}, fmt.Errorf("tempo span_id must be string, got type: %d", f.typeValue)
			}
			spanID, err := normalize("span_id", f.valueString)
			if err != nil {
				return tempoData{}, fmt.Errorf("invalid span_id: %w", err)
			}
			result.spanID = spanID
			hasSpan = true
		case "trace_state":
			if f.typeValue == FieldString {
				result.traceState = f.valueString
			}
		case "parent_span_id":
			if f.typeValue == FieldString && f.valueString != "" {
				parentSpanID, err := normalize("span_id", f.valueString)
				if err != nil {
					return tempoData{}, fmt.Errorf("invalid parent_span_id: %w", err)
				}
				result.parentSpanID = parentSpanID
			}
		case "name":
			if f.typeValue == FieldString {
				result.name = f.valueString
				hasName = true
			}
		case "kind":
			if f.typeValue == FieldInt {
				result.kind = TypeKind(f.valueInt)
			}
		case "status":
			if f.typeValue == FieldString {
				rawStatus = f.valueString
			}
		case "status_message":
			if f.typeValue == FieldString {
				result.statusMessage = f.valueString
			}
		case "links":
			if f.typeValue == FieldStrings {
				for _, raw := range f.valueStrings {
					link, parseErr := getTempoDataLink(raw)
					if parseErr != nil {
						return tempoData{}, fmt.Errorf("invalid tempo link: %w", parseErr)
					}
					result.links = append(result.links, link)
				}
			}
		case "duration":
			switch f.typeValue {
			case FieldDuration:
				result.duration = f.valueDuration.Nanoseconds()
				hasDuration = true
			case FieldInt64:
				result.duration = f.valueInt64
				hasDuration = true
			case FieldInt:
				return tempoData{}, fmt.Errorf("tempo duration must be duration or int64 (nanoseconds), got int — units ambiguous")
			case FieldString:
				d, parseErr := time.ParseDuration(f.valueString)
				if parseErr != nil {
					return tempoData{}, fmt.Errorf("invalid tempo duration: %w", parseErr)
				}
				result.duration = d.Nanoseconds()
				hasDuration = true
			default:
				return tempoData{}, fmt.Errorf("tempo duration must be duration, int64 or string, got type: %d", f.typeValue)
			}
		case "start_time":
			switch f.typeValue {
			case FieldInt64:
				result.startTime = f.valueInt64
			case FieldInt:
				result.startTime = int64(f.valueInt)
			case FieldTime:
				result.startTime = f.valueTime.UnixNano()
			case FieldString:
				if t, parseErr := time.Parse(time.RFC3339Nano, f.valueString); parseErr == nil {
					result.startTime = t.UnixNano()
				} else if ns, parseErr := strconv.ParseInt(f.valueString, 10, 64); parseErr == nil {
					result.startTime = ns
				}
			}
		}
	}
	if !hasTrace {
		return tempoData{}, fmt.Errorf("tempo trace_id is required")
	}
	if !hasSpan {
		return tempoData{}, fmt.Errorf("tempo span_id is required")
	}
	if !hasName {
		return tempoData{}, fmt.Errorf("tempo name is required (use String(\"name\", ...))")
	}
	if hasDuration && result.duration <= 0 {
		return tempoData{}, fmt.Errorf("tempo duration must be positive, got %d", result.duration)
	}
	if result.flags == 0 {
		result.flags = traceFlagsSampled
	}
	switch strings.ToLower(rawStatus) {
	case "ok", "success":
		result.statusCode = StatusOK
	case "error", "failed":
		result.statusCode = StatusError
	default:
		result.statusCode = StatusUnset
	}
	return result, nil
}
func getTempoDataLink(raw string) (TempoLink, error) {
	parts := strings.SplitN(raw, ":", 3)
	if len(parts) < 2 {
		return TempoLink{}, fmt.Errorf("expected 'trace_id:span_id[:trace_state]', got %q", raw)
	}
	traceID, err := normalize("trace_id", parts[0])
	if err != nil {
		return TempoLink{}, fmt.Errorf("invalid link trace_id: %w", err)
	}
	spanID, err := normalize("span_id", parts[1])
	if err != nil {
		return TempoLink{}, fmt.Errorf("invalid link span_id: %w", err)
	}
	link := TempoLink{
		TraceID: traceID,
		SpanID:  spanID,
	}
	if len(parts) == 3 {
		link.TraceState = parts[2]
	}
	return link, nil
}
func getUniversalAlertData(fields []Field) (string, error) {
	for _, f := range fields {
		if f.nameKey == "message" && f.typeValue == FieldString {
			if f.valueString == "" {
				return "", fmt.Errorf("alert message is empty (use String(\"message\", ...))")
			}
			return f.valueString, nil
		}
	}
	return "", fmt.Errorf("alert message is required (use String(\"message\", ...))")
}
func getUniversalFieldValue(field Field) any {
	if extractor, ok := fieldExtractor[field.typeValue]; ok {
		return extractor(field)
	}
	return nil
}
func mergeKafkaBatch(parts [][]byte) ([]byte, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	out := KafkaBatch{}
	for _, part := range parts {
		var rec KafkaBatch
		if err := json.Unmarshal(part, &rec); err != nil {
			return nil, fmt.Errorf("invalid kafka batch part: %w", err)
		}
		out.Records = append(out.Records, rec.Records...)
	}
	return json.Marshal(out)
}
func mergeProtobuf(parts [][]byte) ([]byte, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	total := 0
	for _, part := range parts {
		total += len(part)
	}
	out := make([]byte, 0, total)
	for _, part := range parts {
		out = append(out, part...)
	}
	return out, nil
}
func normalize(idType, v string) (string, error) {
	for _, n := range idNormalizers {
		if n.key == idType {
			return n.normalize(v)
		}
	}
	return "", fmt.Errorf("unsupported ID type %q", idType)
}
func normalizeTraceID(value string) (string, error) {
	v := strings.ToLower(strings.ReplaceAll(value, "-", ""))
	if len(v) != 32 {
		return "", fmt.Errorf("invalid trace_id length: got %d, want 32 (input: %q)", len(v), value)
	}
	if _, err := hex.DecodeString(v); err != nil {
		return "", fmt.Errorf("invalid trace_id hex: %w (input: %q)", err, value)
	}
	return v, nil
}
func normalizeSpanID(value string) (string, error) {
	v := strings.ToLower(strings.ReplaceAll(value, "-", ""))
	if len(v) != 16 {
		return "", fmt.Errorf("invalid span_id length: got %d, want 16 (input: %q)", len(v), value)
	}
	if _, err := hex.DecodeString(v); err != nil {
		return "", fmt.Errorf("invalid span_id hex: %w (input: %q)", err, value)
	}
	return v, nil
}
func protobufAppend(b []byte, field int, v any) []byte {
	switch x := v.(type) {
	case protobufVarint:
		b = protobufAppendTag(b, field, wireVarint)
		return protobufAppendUvarint(b, uint64(x))
	case protobufFixed64:
		b = protobufAppendTag(b, field, wireFixed64)
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], uint64(x))
		return append(b, buf[:]...)
	case protobufFixed32:
		b = protobufAppendTag(b, field, wireFixed32)
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], uint32(x))
		return append(b, buf[:]...)
	case protobufDouble:
		return protobufAppend(b, field, protobufFixed64(math.Float64bits(float64(x))))
	case bool:
		if x {
			return protobufAppend(b, field, protobufVarint(1))
		}
		return protobufAppend(b, field, protobufVarint(0))
	case int:
		return protobufAppend(b, field, protobufVarint(uint64(x)))
	case int64:
		return protobufAppend(b, field, protobufVarint(uint64(x)))
	case uint64:
		return protobufAppend(b, field, protobufVarint(x))
	case string:
		b = protobufAppendTag(b, field, wireBytes)
		b = protobufAppendUvarint(b, uint64(len(x)))
		return append(b, x...)
	case []byte:
		b = protobufAppendTag(b, field, wireBytes)
		b = protobufAppendUvarint(b, uint64(len(x)))
		return append(b, x...)
	default:
		return b
	}
}
func protobufAppendAnyValue(b []byte, field int, v OTLPAnyValue) []byte {
	var inner []byte
	switch {
	case v.StringValue != nil:
		inner = protobufAppend(inner, 1, *v.StringValue)
	case v.BoolValue != nil:
		inner = protobufAppend(inner, 2, *v.BoolValue)
	case v.IntValue != nil:
		if n, err := strconv.ParseInt(*v.IntValue, 10, 64); err == nil {
			inner = protobufAppend(inner, 3, n)
		}
	case v.DoubleValue != nil:
		inner = protobufAppend(inner, 4, protobufDouble(*v.DoubleValue))
	case len(v.ArrayValue) > 0:
		var arr []byte
		for _, a := range v.ArrayValue {
			arr = protobufAppendMessage(arr, 1, protobufAppendAnyValue(nil, 0, a))
		}
		inner = protobufAppendMessage(inner, 5, arr)
	default:
		return b
	}
	return protobufAppendMessage(b, field, inner)
}
func protobufAppendKeyValue(b []byte, field int, kv OTLPAttribute) []byte {
	inner := protobufAppend(nil, 1, kv.Key)
	inner = protobufAppendAnyValue(inner, 2, kv.Value)
	return protobufAppendMessage(b, field, inner)
}
func protobufAppendMessage(b []byte, field int, msg []byte) []byte {
	return protobufAppend(b, field, msg)
}
func protobufAppendTag(b []byte, field, wire int) []byte {
	return protobufAppendUvarint(b, uint64(field)<<3|uint64(wire))
}
func protobufAppendUvarint(b []byte, v uint64) []byte {
	var buf [binary.MaxVarintLen64]byte
	n := binary.PutUvarint(buf[:], v)
	return append(b, buf[:n]...)
}
