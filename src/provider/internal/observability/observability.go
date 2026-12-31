// Package observability 提供可观测性基线：结构化日志、链路追踪与指标。
//
// 探针约定：/livez 只判进程存活；/readyz 判依赖可用性（数据源与鉴权配置）；
// /metrics 暴露 Prometheus 文本指标。可用性不以 /healthz 为准。
package observability

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Metrics 保存请求计数指标。
type Metrics struct {
	mu       sync.Mutex
	requests map[string]int64
}

// NewMetrics 创建指标集。
func NewMetrics() *Metrics {
	return &Metrics{requests: map[string]int64{}}
}

// Inc 记录一次请求（按路径与状态码）。
func (m *Metrics) Inc(path string, status int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests[fmt.Sprintf("%s|%d", path, status)]++
}

// Render 输出 Prometheus 文本格式。
func (m *Metrics) Render() string {
	m.mu.Lock()
	keys := make([]string, 0, len(m.requests))
	snap := make(map[string]int64, len(m.requests))
	for k, v := range m.requests {
		keys = append(keys, k)
		snap[k] = v
	}
	m.mu.Unlock()
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString("# HELP qtcloud_agent_requests_total 请求计数（按路径与状态码）\n")
	b.WriteString("# TYPE qtcloud_agent_requests_total counter\n")
	for _, k := range keys {
		parts := strings.SplitN(k, "|", 2)
		fmt.Fprintf(&b, "qtcloud_agent_requests_total{path=%q,status=%q} %d\n", parts[0], parts[1], snap[k])
	}
	b.WriteString("# HELP qtcloud_agent_up 服务存活标记\n")
	b.WriteString("# TYPE qtcloud_agent_up gauge\n")
	b.WriteString("qtcloud_agent_up 1\n")
	return b.String()
}

// NewLogger 创建结构化 JSON 日志器（默认输出到 stdout）。
func NewLogger(w io.Writer) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
}

// TraceID 从传入的 traceparent 取 trace-id，缺失或非法时生成新的。
func TraceID(r *http.Request) string {
	if tp := strings.TrimSpace(r.Header.Get("traceparent")); tp != "" {
		parts := strings.Split(tp, "-")
		if len(parts) >= 2 && len(parts[1]) == 32 && isHex(parts[1]) {
			return parts[1]
		}
	}
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("%032x", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}

func isHex(s string) bool {
	for _, r := range s {
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')) {
			return false
		}
	}
	return true
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Middleware 注入链路追踪、记录指标并输出结构化访问日志。
func Middleware(next http.Handler, log *slog.Logger, m *Metrics) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		traceID := TraceID(r)
		w.Header().Set("X-Trace-Id", traceID)
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if m != nil {
			m.Inc(r.URL.Path, rec.status)
		}
		if log != nil {
			log.Info("request",
				slog.String("trace_id", traceID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
			)
		}
	})
}
