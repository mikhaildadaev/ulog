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

package main

import (
	"context"
	"flag"
	"fmt"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	ulog "github.com/mikhaildadaev/ulog/v3"
)

// Private constants
const mainPageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ulog demo</title>
<style>
  :root {
    --bg: #0d1117;
    --panel: #161b22;
    --border: #30363d;
    --text: #e6edf3;
    --muted: #8b949e;
    --accent: #58a6ff;
    --green: #3fb950;
    --purple: #bc8cff;
    --mono: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    background: var(--bg);
    color: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    line-height: 1.6;
    min-height: 100vh;
    padding: 2rem 1.5rem;
  }
  .wrap { max-width: 640px; margin: 0 auto; }
  header { display: flex; align-items: baseline; gap: .6rem; margin-bottom: 2rem; }
  h1 { font-size: 1.6rem; font-weight: 700; letter-spacing: -.02em; }
  h1 .dot { color: var(--green); }
  .tag {
    font-size: .75rem; color: var(--muted);
    border: 1px solid var(--border); border-radius: 999px;
    padding: .1rem .6rem; white-space: nowrap;
  }
  .grid { display: grid; gap: .75rem; }
  .card {
    background: var(--panel);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: .9rem 1.1rem;
    transition: border-color .15s;
  }
  .card:hover { border-color: var(--accent); }
  .card a { color: var(--accent); text-decoration: none; font-family: var(--mono); font-weight: 600; }
  .card a:hover { text-decoration: underline; }
  .card p { color: var(--muted); font-size: .85rem; margin-top: .15rem; }
  .card code.method { color: var(--green); font-family: var(--mono); font-size: .8rem; }
  h2 {
    font-size: .8rem; text-transform: uppercase; letter-spacing: .08em;
    color: var(--muted); margin: 1.6rem 0 .6rem;
  }
  pre {
    background: var(--panel);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: .7rem .9rem;
    font-family: var(--mono);
    font-size: .82rem;
    overflow-x: auto;
    color: var(--text);
  }
  pre .c { color: var(--accent); }
  pre .n { color: var(--purple); }
  footer { margin-top: 2rem; color: var(--muted); font-size: .8rem; }
  footer b { color: var(--text); }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <h1>ulog<span class="dot">.</span>demo</h1>
    <span class="tag">Grafana Cloud</span>
  </header>

  <h2>Observability</h2>
  <div class="grid">
    <div class="card">
      <a href="/stats">/stats</a>
      <p>ulog stats dashboard (auto-refresh)</p>
    </div>
	<div class="card">
      <a href="/statsRaw">/statsRaw</a>
      <p>Prometheus exposition format (for scrapers)</p>
    </div>
  </div>

  <h2>Control (POST)</h2>
  <pre>curl -X POST <span class="c">http://localhost%[1]s</span>/emit
curl -X POST <span class="c">"http://localhost%[1]s</span>/burst?n=500"</pre>

  <footer>
    In Grafana Cloud: Explore → <b>Loki</b> (logs) / <b>Prometheus</b> (metrics) / <b>Tempo</b> (traces).
  </footer>
</div>
</body>
</html>`
const statsPageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ulog — stats</title>
<style>
  :root {
    --bg: #0d1117; --panel: #161b22; --border: #30363d;
    --text: #e6edf3; --muted: #8b949e;
    --accent: #58a6ff; --green: #3fb950;
    --mono: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, monospace;
  }
  * { box-sizing: border-box; margin: 0; padding: 0; }
  body {
    background: var(--bg); color: var(--text);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    line-height: 1.6; min-height: 100vh; padding: 2rem 1.5rem;
  }
  .wrap { max-width: 860px; margin: 0 auto; }
  header { display: flex; align-items: baseline; gap: .6rem; margin-bottom: 1.5rem; flex-wrap: wrap; }
  h1 { font-size: 1.4rem; letter-spacing: -.02em; }
  h1 .dot { color: var(--green); }
  .tag {
    font-size: .75rem; color: var(--muted);
    border: 1px solid var(--border); border-radius: 999px;
    padding: .1rem .6rem; white-space: nowrap;
  }
  .tag.live::before {
    content: '';
    display: inline-block; width: 6px; height: 6px;
    background: var(--green); border-radius: 50%;
    margin-right: .4rem; vertical-align: middle;
    animation: pulse 2s infinite;
  }
  @keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: .3; }
  }
  .tag.paused::before { background: var(--muted); animation: none; }
  a.back { color: var(--accent); text-decoration: none; font-size: .85rem; cursor: pointer; }
  a.back:hover { text-decoration: underline; }
  .stamp { color: var(--muted); font-size: .8rem; font-family: var(--mono); }
  pre {
    background: var(--panel); border: 1px solid var(--border); border-radius: 10px;
    padding: 1rem 1.1rem; font-family: var(--mono); font-size: .82rem;
    overflow-x: auto; white-space: pre-wrap; word-break: break-all; color: var(--text);
  }
  pre .m { color: var(--accent); }
  pre .v { color: var(--green); }
  footer { margin-top: 1.2rem; color: var(--muted); font-size: .8rem; }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <h1>ulog<span class="dot">.</span>stats</h1>
    <span class="tag live" id="status">live · 2s</span>
    <a class="back" id="toggle" title="pause/resume">⏸ pause</a>
    <span class="stamp" id="stamp"></span>
  </header>
  <pre id="stats">{{STATS}}</pre>
  <footer>
    Raw exposition at /statsRaw — for Prometheus scrapers. Data updates automatically.
  </footer>
</div>
<script>
(function () {
  const pre = document.getElementById('stats');
  const status = document.getElementById('status');
  const stamp = document.getElementById('stamp');
  const toggle = document.getElementById('toggle');
  const INTERVAL = 2000;
  let timer = null;

  function paint(text) {
    pre.innerHTML = text.split('\n').map(line => {
      if (!line) return '';
      if (line.startsWith('#')) return '<span style="color:var(--muted)">' + line + '</span>';
      const m = line.match(/^(\S+)(\s+)(\S+)(.*)$/);
      return m
        ? '<span class="m">' + m[1] + '</span>' + m[2] +
          '<span class="v">' + m[3] + '</span>' +
          '<span style="color:var(--muted)">' + (m[4] || '') + '</span>'
        : '<span style="color:var(--muted)">' + line + '</span>';
    }).join('\n');
  }

  function refresh() {
    fetch('/stats', { headers: { 'Accept': 'text/plain' }, cache: 'no-store' })
      .then(r => r.ok ? r.text() : Promise.reject(r.status))
      .then(text => {
        paint(text);
        stamp.textContent = 'updated ' + new Date().toLocaleTimeString();
        status.className = 'tag live';
        status.textContent = 'live · 2s';
      })
      .catch(() => {
        status.className = 'tag paused';
        status.textContent = 'offline';
      });
  }

  function start() { if (!timer) { refresh(); timer = setInterval(refresh, INTERVAL); } }
  function stop()  { clearInterval(timer); timer = null; status.className = 'tag paused'; status.textContent = 'paused'; }

  toggle.addEventListener('click', () => {
    if (timer) { stop(); toggle.textContent = '▶ resume'; }
    else { start(); toggle.textContent = '⏸ pause'; }
  });

  start();
})();
</script>
</body>
</html>`
const spansPerTrace = 5

// Private variables
var (
	componentSpecs = []componentSpec{
		{
			name: "api-gateway", errorRate: 0.05,
			methods:     []string{"GET", "POST", "PUT", "DELETE"},
			paths:       []string{"/api/users", "/api/orders", "/api/search"},
			messages:    []string{"request handled", "request routed", "cache miss"},
			metricNames: []string{"http_requests_total", "http_request_duration_seconds"},
			spanNames:   []string{"GET /api/users", "POST /api/orders", "route"},
		},
		{
			name: "auth-service", errorRate: 0.02,
			methods:     []string{"POST", "GET"},
			paths:       []string{"/auth/login", "/auth/token", "/auth/refresh"},
			messages:    []string{"token issued", "session refreshed", "login ok"},
			metricNames: []string{"auth_attempts_total", "auth_active_sessions"},
			spanNames:   []string{"verify credentials", "issue token"},
		},
		{
			name: "payment-service", errorRate: 0.15,
			methods:     []string{"POST"},
			paths:       []string{"/payments/charge", "/payments/refund"},
			messages:    []string{"payment captured", "refund processed"},
			metricNames: []string{"payment_amount", "payment_failures_total"},
			spanNames:   []string{"charge card", "process refund"},
		},
		{
			name: "search-service", errorRate: 0.08,
			methods:     []string{"GET"},
			paths:       []string{"/search", "/search/suggest"},
			messages:    []string{"search completed", "index updated"},
			metricNames: []string{"search_queries_total", "search_index_size"},
			spanNames:   []string{"query index", "rank results"},
		},
		{
			name: "background-worker", errorRate: 0.10,
			methods:     []string{"PUT"},
			paths:       []string{"/jobs/process", "/jobs/cleanup"},
			messages:    []string{"job done", "job scheduled", "queue drained"},
			metricNames: []string{"queue_depth", "jobs_processed_total"},
			spanNames:   []string{"process job", "cleanup"},
		},
	}
	logFailures = []logFailure{
		{"connection refused", "network", 502},
		{"context deadline exceeded", "timeout", 504},
		{"too many requests", "rate-limit", 429},
		{"validation failed", "validation", 400},
		{"entity not found", "not-found", 404},
		{"internal error", "internal", 500},
	}
)

// Private structures
type componentSpec struct {
	name        string
	errorRate   float64
	methods     []string
	paths       []string
	messages    []string
	metricNames []string
	spanNames   []string
}
type logFailure struct {
	message string
	kind    string
	status  int
}
type generator struct {
	telemetry    ulog.Telemetry
	components   []componentSpec
	errorRate    float64
	traceRate    float64
	metricRate   float64
	counter      atomic.Int64
	traceCounter atomic.Int64
}

// Private functions
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
func loadEnv(paths ...string) {
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			key = strings.TrimSpace(key)
			val = strings.TrimSpace(val)
			val = strings.Trim(val, `"'`)
			if key == "" {
				continue
			}
			if old, exists := os.LookupEnv(key); exists && old != val {
				log.Printf("ulog: env %s already set, .env value ignored", key)
				continue
			}
			os.Setenv(key, val)
		}
		return
	}
}
func main() {
	loadEnv(".env", filepath.Join("..", ".env"))
	rate := flag.Int("rate", 10, "records per second (0 = only on-demand)")
	burst := flag.Int("burst", 0, "initial burst of records")
	errorRate := flag.Float64("error-rate", 1.0, "scale factor for per-component error rates")
	traceRate := flag.Float64("trace-rate", 0.1, "fraction of traces (0..1)")
	metricRate := flag.Float64("metric-rate", 0.1, "fraction of metrics (0..1)")
	httpEndPoint := os.Getenv("OTLP_GRAFANA_ENDPOINT")
	httpInstance := os.Getenv("OTLP_GRAFANA_INSTANCE")
	httpApiToken := os.Getenv("OTLP_GRAFANA_TOKEN")
	s3Endpoint := os.Getenv("S3_SUPABASE_ENDPOINT")
	s3Region := os.Getenv("S3_SUPABASE_REGION")
	s3Bucket := os.Getenv("S3_SUPABASE_BUCKET")
	s3AccessKey := os.Getenv("S3_SUPABASE_ACCESSKEY")
	s3SecretKey := os.Getenv("S3_SUPABASE_SECRETKEY")
	statsAddr := flag.String("stats-addr", ":9090", "local /stats for ulog stats")
	controlAddr := flag.String("control-addr", ":9091", "control HTTP (/emit, /burst)")
	flag.Parse()
	if httpEndPoint == "" || httpInstance == "" || httpApiToken == "" {
		log.Fatal("ulog: set OTLP_GRAFANA_ENDPOINT, OTLP_GRAFANA_INSTANCE and OTLP_GRAFANA_TOKEN (.env or environment)")
	}
	if s3Endpoint == "" || s3Region == "" || s3Bucket == "" || s3AccessKey == "" || s3SecretKey == "" {
		log.Fatal("ulog: S3 partial config: set S3_SUPABASE_ENDPOINT, S3_SUPABASE_REGION, S3_SUPABASE_BUCKET, S3_SUPABASE_ACCESSKEY and S3_SUPABASE_SECRETKEY (all or none)")
	}
	for name, v := range map[string]float64{
		"error-rate": *errorRate, "trace-rate": *traceRate, "metric-rate": *metricRate,
	} {
		if v < 0 || v > 1 {
			log.Fatalf("ulog: -%s must be in [0, 1], got %g", name, v)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	authorization := ulog.Base64Auth(httpInstance, httpApiToken)
	appReg := ulog.NewStatsRegistry()
	sinkHttp, err := ulog.NewSinkOTLP(httpEndPoint,
		ulog.WithHttpContext(ctx),
		ulog.WithHttpHeader("Authorization", authorization),
		ulog.WithHttpStatsName(appReg, "http-otlp"),
	)
	if err != nil {
		log.Fatalf("ulog: SinkOTLP: %v", err)
	}
	sinkS3, err := ulog.NewSinkS3(s3Endpoint, s3Region, s3Bucket, s3AccessKey, s3SecretKey,
		ulog.WithS3Context(ctx),
		ulog.WithS3StatsName(appReg, "http-s3"),
	)
	if err != nil {
		log.Fatalf("ulog: SinkS3: %v", err)
	}
	teeSink := ulog.NewTeeSink(sinkHttp, sinkS3)
	telemetry := ulog.NewTelemetry(
		ulog.WithExtractor("fields"),
		ulog.WithMode(ulog.ModeSync, teeSink),
		ulog.WithFormat(ulog.FormatJson),
	)
	defer telemetry.Close()
	gen := &generator{
		telemetry:  telemetry,
		components: componentSpecs,
		errorRate:  *errorRate,
		traceRate:  *traceRate,
		metricRate: *metricRate,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, mainPageHTML, *controlAddr)
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("/stats", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prettyStats(w, r, ulog.StatsRegistryHandler(appReg))
	}))
	mux.Handle("/statsRaw", ulog.StatsRegistryHandler(appReg))
	statsRawSrv := &http.Server{Addr: *statsAddr, Handler: mux}
	go func() {
		if err := statsRawSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("ulog: statsRaw server: %v", err)
		}
	}()
	defer shutdownServer(statsRawSrv)
	controlMux := http.NewServeMux()
	controlMux.HandleFunc("/burst", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		n := 100
		if v := r.URL.Query().Get("n"); v != "" {
			if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
				n = parsed
			}
		}
		gen.burst(r.Context(), n)
		w.WriteHeader(http.StatusOK)
	})
	controlMux.HandleFunc("/emit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		gen.emit()
		w.WriteHeader(http.StatusOK)
	})
	controlSrv := &http.Server{Addr: *controlAddr, Handler: controlMux}
	go func() {
		if err := controlSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("ulog: control server: %v", err)
		}
	}()
	defer shutdownServer(controlSrv)
	printLinks(*statsAddr, *controlAddr)
	if *burst > 0 {
		gen.burst(ctx, *burst)
	}
	gen.run(ctx, *rate)
	<-ctx.Done()
	fmt.Println("ulog: shutting down...")
}
func prettyStats(w http.ResponseWriter, r *http.Request, next http.Handler) {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		next.ServeHTTP(w, r)
		return
	}
	rec := httptest.NewRecorder()
	next.ServeHTTP(rec, r)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, strings.ReplaceAll(statsPageHTML, "{{STATS}}", template.HTMLEscapeString(rec.Body.String())))
}
func printLinks(statsAddr, controlAddr string) {
	host := func(addr string) string {
		if strings.HasPrefix(addr, ":") {
			return "http://localhost" + addr
		}
		return "http://" + addr
	}
	c := host(controlAddr)
	m := host(statsAddr)
	fmt.Printf("ulog: control   → %s/emit | /burst?n=500 (POST)\n", c)
	fmt.Printf("ulog: stats     → %s/stats (dashboard)\n", m)
	fmt.Printf("ulog: statsRaw  → %s/statsRaw (raw)\n", m)
}
func shutdownServer(srv *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
func sumInts(values []int64) int64 {
	var total int64
	for _, v := range values {
		total += v
	}
	return total
}

// Private methods
func (g *generator) emit() {
	i := g.counter.Add(1)
	comp := &g.components[int(i)%len(g.components)]
	r := rand.Float64()
	switch {
	case r < g.traceRate:
		traceSeq := g.traceCounter.Add(1)
		traceID := fmt.Sprintf("%032x", (traceSeq-1)/spansPerTrace+1)
		spanID := fmt.Sprintf("%016x", traceSeq)
		parentSpanID := ""
		if (traceSeq-1)%spansPerTrace != 0 {
			parentSpanID = fmt.Sprintf("%016x", traceSeq-1)
		}
		g.emitTrace(comp, traceID, spanID, parentSpanID)
	case r < g.traceRate+g.metricRate:
		traceSeq := g.traceCounter.Load()
		traceID := fmt.Sprintf("%032x", (traceSeq-1)/spansPerTrace+1)
		if traceSeq == 0 {
			traceID = fmt.Sprintf("%032x", i)
		}
		spanID := fmt.Sprintf("%016x", traceSeq)
		if traceSeq == 0 {
			spanID = fmt.Sprintf("%016x", i)
		}
		g.emitMetric(i, comp, traceID, spanID)
	default:
		traceSeq := g.traceCounter.Load()
		traceID := fmt.Sprintf("%032x", (traceSeq-1)/spansPerTrace+1)
		if traceSeq == 0 {
			traceID = fmt.Sprintf("%032x", i)
		}
		spanID := fmt.Sprintf("%016x", traceSeq)
		if traceSeq == 0 {
			spanID = fmt.Sprintf("%016x", i)
		}
		g.emitLog(comp, traceID, spanID)
	}
}
func (g *generator) emitLog(comp *componentSpec, traceID, spanID string) {
	fields := []ulog.Field{
		ulog.String("namespace", "demo-telemetry"),
		ulog.String("service", comp.name),
		ulog.String("trace_id", traceID),
		ulog.String("span_id", spanID),
		ulog.String("user_id", fmt.Sprintf("user-%06d", rand.Intn(10000))),
		ulog.String("http.method", comp.methods[rand.Intn(len(comp.methods))]),
		ulog.String("http.url", comp.paths[rand.Intn(len(comp.paths))]),
		ulog.Duration("latency", time.Duration(rand.Intn(950)+50)*time.Millisecond),
	}
	if rand.Float64() < clamp01(comp.errorRate*g.errorRate) {
		failure := logFailures[rand.Intn(len(logFailures))]
		fields = append(fields,
			ulog.String("message", fmt.Sprintf("%s in %s", failure.message, comp.name)),
			ulog.String("error.kind", failure.kind),
			ulog.Int("http.status_code", failure.status),
		)
		g.telemetry.Error(ulog.DefaultDemoContext, ulog.DataLog, fields...)
		return
	}
	fields = append(fields,
		ulog.String("message", comp.messages[rand.Intn(len(comp.messages))]),
		ulog.Int("http.status_code", 200),
	)
	g.telemetry.InfoWithoutContext(ulog.DataLog, fields...)
}
func (g *generator) emitMetric(i int64, comp *componentSpec, traceID, spanID string) {
	name := comp.metricNames[rand.Intn(len(comp.metricNames))]
	fields := []ulog.Field{
		ulog.String("namespace", "demo-telemetry"),
		ulog.String("service", comp.name),
		ulog.String("name", name),
		ulog.String("trace_id", traceID),
		ulog.String("span_id", spanID),
		ulog.String("method", comp.methods[rand.Intn(len(comp.methods))]),
		ulog.String("path", comp.paths[rand.Intn(len(comp.paths))]),
	}
	switch {
	case strings.HasSuffix(name, "_total"):
		fields = append(fields, ulog.String("metric_type", "counter"), ulog.Float64("value", float64(i)))
	case strings.Contains(name, "size"), strings.Contains(name, "depth"), strings.Contains(name, "sessions"):
		fields = append(fields, ulog.String("metric_type", "gauge"), ulog.Float64("value", float64(rand.Intn(200))))
	default:
		bounds := []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5}
		counts := make([]int64, len(bounds)+1)
		sum := float64(0)
		for j := range counts {
			counts[j] = int64(rand.Intn(20))
			sum += float64(counts[j])
		}
		fields = append(fields,
			ulog.String("metric_type", "histogram"),
			ulog.Int64("count", sumInts(counts)),
			ulog.Float64("sum", sum),
			ulog.Ints64("bucket_counts", counts),
			ulog.Floats64("explicit_bounds", bounds),
		)
	}
	g.telemetry.Info(ulog.DefaultDemoContext, ulog.DataMetric, fields...)
}
func (g *generator) emitTrace(comp *componentSpec, traceID, spanID, parentSpanID string) {
	isError := rand.Float64() < clamp01(comp.errorRate*g.errorRate)
	duration := time.Duration(rand.Intn(300)+20) * time.Millisecond
	fields := []ulog.Field{
		ulog.String("namespace", "demo-telemetry"),
		ulog.String("service", comp.name),
		ulog.String("name", comp.spanNames[rand.Intn(len(comp.spanNames))]),
		ulog.String("trace_id", traceID),
		ulog.String("span_id", spanID),
		ulog.Kind(ulog.KindServer),
		ulog.Duration("duration", duration),
		ulog.Time("start_time", time.Now().Add(-duration)),
	}
	if parentSpanID != "" {
		fields = append(fields, ulog.String("parent_span_id", parentSpanID))
	}
	if isError {
		failure := logFailures[rand.Intn(len(logFailures))]
		fields = append(fields,
			ulog.String("status", "ERROR"),
			ulog.String("status_message", failure.message),
		)
	} else {
		fields = append(fields,
			ulog.String("status", "OK"),
			ulog.String("status_message", "everything is fine"),
		)
	}
	g.telemetry.Info(ulog.DefaultDemoContext, ulog.DataTrace, fields...)
}
func (g *generator) run(ctx context.Context, rate int) {
	if rate <= 0 {
		<-ctx.Done()
		return
	}
	interval := time.Second / time.Duration(rate)
	if interval <= 0 {
		interval = time.Nanosecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			g.emit()
		}
	}
}
func (g *generator) burst(ctx context.Context, n int) {
	for i := 0; i < n; i++ {
		select {
		case <-ctx.Done():
			return
		default:
			g.emit()
		}
	}
}
