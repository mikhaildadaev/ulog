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
	"encoding/hex"
	"encoding/json"
	"fmt"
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
func NewSinkDiscord(webhookURL, userName, avatarURL string, tts bool, params ...httpParams) (*SinkDiscord, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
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
	}, params...)...)
}
func NewSinkKafka(endPoint, topic string, params ...httpParams) (*SinkKafka, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	return NewSinkHttp(baseURL+"/topics/"+topic, append([]httpParams{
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
	}, params...)...)
}
func NewSinkLoki(endPoint string, params ...httpParams) (*SinkLoki, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchMerger(mergeLokiBatch),
		WithHttpFilterLevel(LevelInfo),
		WithHttpFilterType(DataLog),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			otlp := formatOpenTelemetryAttributes(fields, skipKeysLoki...)
			data, err := getLokiData(fields)
			if err != nil {
				return nil, err
			}
			now := fmt.Sprintf("%d", time.Now().UnixNano())
			lokiData := LokiData{
				ResourceLogs: []LokiResourceLogs{
					{
						Resource: OTLPResource{
							Attributes: otlp.resource,
						},
						ScopeLogs: []LokiScopeLogs{
							{
								LogRecords: []LokiLogRecord{
									{
										Attributes:           otlp.record,
										Body:                 OTLPAnyValue{StringValue: &data.message},
										Flags:                data.flags,
										ObservedTimeUnixNano: now,
										SeverityNumber:       getLevelNumber(attributes.typeLevel),
										SeverityText:         getLevelText(attributes.typeLevel),
										SpanID:               data.spanID,
										TraceID:              data.traceID,
										TimeUnixNano:         now,
									},
								},
								Scope: OTLPScope{
									Name:    "ulog",
									Version: Version,
								},
							},
						},
					},
				},
			}
			return json.Marshal(lokiData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
	}, params...)...)
}
func NewSinkOTLP(endPoint string, params ...httpParams) (*SinkOTLP, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	sinkLoki, errLoki := NewSinkLoki(baseURL+"/logs", params...)
	if errLoki != nil {
		return nil, fmt.Errorf("ulog: otlp logs sink: %w", errLoki)
	}
	sinkPrometheus, errPrometheus := NewSinkPrometheus(baseURL+"/metrics", params...)
	if errPrometheus != nil {
		_ = sinkLoki.Close()
		return nil, fmt.Errorf("ulog: otlp metrics sink: %w", errPrometheus)
	}
	sinkTempo, errTempo := NewSinkTempo(baseURL+"/traces", params...)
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
func NewSinkPrometheus(endPoint string, params ...httpParams) (*SinkPrometheus, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchMerger(mergePrometheusBatch),
		WithHttpFilterType(DataMetric),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			otlp := formatOpenTelemetryAttributes(fields, skipKeysPrometheus...)
			data, err := getPrometheusData(fields)
			if err != nil {
				return nil, err
			}
			var metric PrometheusMetric
			switch data.format {
			case "counter":
				metric = PrometheusMetric{
					Name: data.name,
					Sum: &PrometheusSum{
						AggregationTemporality: 2,
						DataPoints: []PrometheusDataPoint{{
							AsDouble:     data.value,
							Attributes:   otlp.record,
							TimeUnixNano: fmt.Sprintf("%d", time.Now().UnixNano()),
						}},
						IsMonotonic: true,
					},
				}
			case "gauge":
				metric = PrometheusMetric{
					Gauge: &PrometheusGauge{
						DataPoints: []PrometheusDataPoint{{
							AsDouble:     data.value,
							Attributes:   otlp.record,
							TimeUnixNano: fmt.Sprintf("%d", time.Now().UnixNano()),
						}},
					},
					Name: data.name,
				}
			case "histogram":
				bucketStrings := make([]string, len(data.buckets))
				for i, v := range data.buckets {
					bucketStrings[i] = fmt.Sprintf("%d", v)
				}
				metric = PrometheusMetric{
					Histogram: &PrometheusHistogram{
						AggregationTemporality: 2,
						DataPoints: []PrometheusHistogramPoint{{
							Attributes:     otlp.record,
							BucketCounts:   bucketStrings,
							Count:          fmt.Sprintf("%d", data.count),
							ExplicitBounds: data.bounds,
							Sum:            &data.sum,
							TimeUnixNano:   fmt.Sprintf("%d", time.Now().UnixNano()),
						}},
					},
					Name: data.name,
				}
			}
			prometheusData := PrometheusData{
				ResourceStats: []PrometheusResourceStats{
					{
						Resource: OTLPResource{
							Attributes: otlp.resource,
						},
						ScopeStats: []PrometheusScopeStats{
							{
								Stats: []PrometheusMetric{metric},
								Scope: OTLPScope{
									Name:    "ulog",
									Version: Version,
								},
							},
						},
					},
				},
			}
			return json.Marshal(prometheusData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
	}, params...)...)
}
func NewSinkSlack(webhookURL, userName, iconEmoji, iconURL, channel string, params ...httpParams) (*SinkSlack, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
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
	}, params...)...)
}
func NewSinkTelegram(webhookURL, chatID string, params ...httpParams) (*SinkTelegram, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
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
	}, params...)...)
}
func NewSinkTempo(endPoint string, params ...httpParams) (*SinkTempo, error) {
	baseURL := strings.TrimRight(endPoint, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
		WithHttpBatch(100, 5*time.Second),
		WithHttpBatchMerger(mergeTempoBatch),
		WithHttpFilterType(DataTrace),
		WithHttpFormatter(func(attributes WriteAttributes, fields []Field) ([]byte, error) {
			otlp := formatOpenTelemetryAttributes(fields, skipKeysTempo...)
			data, err := getTempoData(fields)
			if err != nil {
				return nil, fmt.Errorf("invalid trace data: %w", err)
			}
			now := time.Now()
			var startNano, endNano int64
			if data.startTime > 0 {
				startNano = data.startTime
				endNano = startNano + data.duration
			} else {
				endNano = now.UnixNano()
				startNano = endNano - data.duration
			}
			tempoData := TempoData{
				ResourceSpans: []TempoResourceSpans{
					{
						Resource: OTLPResource{
							Attributes: otlp.resource,
						},
						ScopeSpans: []TempoScopeSpan{
							{
								Scope: OTLPScope{
									Name:    "ulog",
									Version: Version,
								},
								Spans: []TempoSpan{
									{
										Attributes:        otlp.record,
										EndTimeUnixNano:   fmt.Sprintf("%d", endNano),
										Flags:             data.flags,
										Kind:              data.kind,
										Links:             data.links,
										Name:              data.name,
										ParentSpanID:      data.parentSpanID,
										SpanID:            data.spanID,
										StartTimeUnixNano: fmt.Sprintf("%d", startNano),
										Status: TempoStatus{
											Code:    data.statusCode,
											Message: data.statusMessage,
										},
										TraceID:    data.traceID,
										TraceState: data.traceState,
									},
								},
							},
						},
					},
				},
			}
			return json.Marshal(tempoData)
		}),
		WithHttpHeader("Content-Type", "application/json"),
	}, params...)...)
}
func NewSinkWeCom(webhookURL string, params ...httpParams) (*SinkWeCom, error) {
	baseURL := strings.TrimRight(webhookURL, "/")
	return NewSinkHttp(baseURL, append([]httpParams{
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
	}, params...)...)
}

// Public functions
func Base64Auth(instanceID, token string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(instanceID+":"+token))
}

// Public methods
func (sinkOTLP SinkOTLP) Close() {
	if sinkOTLP.Logs != nil {
		sinkOTLP.Logs.Close()
	}
	if sinkOTLP.Metrics != nil {
		sinkOTLP.Metrics.Close()
	}
	if sinkOTLP.Traces != nil {
		sinkOTLP.Traces.Close()
	}
}

// Private constants
const (
	noKeyPriority            = 4
	traceFlagsSampled uint32 = 1 << 0 // W3C: sampled
)

// Private variables
var (
	idNormalizers = []idNormalizer{
		{key: "trace_id", normalize: normalizeTraceID, priority: 0},
		{key: "span_id", normalize: normalizeSpanID, priority: 3},
	}
	skipKeysLoki = []string{
		"message", "trace_id", "span_id", "flags",
	}
	skipKeysPrometheus = []string{
		"name", "value", "type", "count", "sum", "bucket_counts", "explicit_bounds",
	}
	skipKeysTempo = []string{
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
	sum     float64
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
func formatOpenTelemetryAttributes(fields []Field, skipKeys ...string) otlpData {
	result := otlpData{
		resource: make([]OTLPAttribute, 0, 5),
		record:   make([]OTLPAttribute, 0, len(fields)),
	}
	hasService := false
	for _, f := range fields {
		if f.typeValue == FieldString {
			switch f.nameKey {
			case "environment":
				result.resource = append(result.resource, OTLPAttribute{
					Key:   "deployment.environment.name",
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
				hasService = true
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
	if !hasService {
		v := "ulog"
		result.resource = append(result.resource, OTLPAttribute{
			Key:   "service.name",
			Value: OTLPAnyValue{StringValue: &v},
		})
	}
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
func mergeLokiBatch(parts [][]byte) ([]byte, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	out := LokiData{}
	for _, part := range parts {
		var data LokiData
		if err := json.Unmarshal(part, &data); err != nil {
			return nil, fmt.Errorf("invalid loki batch part: %w", err)
		}
		out.ResourceLogs = append(out.ResourceLogs, data.ResourceLogs...)
	}
	return json.Marshal(out)
}
func mergePrometheusBatch(parts [][]byte) ([]byte, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	out := PrometheusData{}
	for _, part := range parts {
		var data PrometheusData
		if err := json.Unmarshal(part, &data); err != nil {
			return nil, fmt.Errorf("invalid prometheus batch part: %w", err)
		}
		out.ResourceStats = append(out.ResourceStats, data.ResourceStats...)
	}
	return json.Marshal(out)
}
func mergeTempoBatch(parts [][]byte) ([]byte, error) {
	if len(parts) == 0 {
		return nil, nil
	}
	out := TempoData{}
	for _, part := range parts {
		var data TempoData
		if err := json.Unmarshal(part, &data); err != nil {
			return nil, fmt.Errorf("invalid tempo batch part: %w", err)
		}
		out.ResourceSpans = append(out.ResourceSpans, data.ResourceSpans...)
	}
	return json.Marshal(out)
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
