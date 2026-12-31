// Package metrics 在独立监听上提供 Prometheus 指标，不挂到公开 API。
// 标签只用路由模板，避免客户端用原始路径把序列打散。
package metrics

import (
	"crypto/subtle"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Metrics struct {
	Reg *prometheus.Registry

	httpReqs *prometheus.CounterVec
	httpDur  *prometheus.HistogramVec
	jobRuns  *prometheus.CounterVec
	jobDur   *prometheus.HistogramVec

	authzVersion     prometheus.Gauge
	authzRebuilds    prometheus.Counter
	authzRebuildFail prometheus.Counter
	authzRebuildDur  prometheus.Histogram

	auditEvents   *prometheus.CounterVec
	loginAttempts *prometheus.CounterVec

	degraded     prometheus.Counter
	refreshReuse prometheus.Counter
}

func New() *Metrics {
	m := &Metrics{Reg: prometheus.NewRegistry()}
	m.httpReqs = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_requests_total", Help: "HTTP requests by route template, method and status."}, []string{"route", "method", "status"})
	m.httpDur = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "HTTP request duration by route template and method.",
		Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10}}, []string{"route", "method"})
	m.jobRuns = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "job_runs_total", Help: "Background job runs by job and result (ok|error)."}, []string{"job", "result"})
	m.jobDur = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "job_duration_seconds", Help: "Background job duration.",
		Buckets: []float64{.01, .05, .1, .5, 1, 5, 15, 60, 300}}, []string{"job"})
	m.authzVersion = prometheus.NewGauge(prometheus.GaugeOpts{Name: "authz_snapshot_version", Help: "Version of the authorization snapshot in use. Instances that disagree for long are not receiving changes."})
	m.authzRebuilds = prometheus.NewCounter(prometheus.CounterOpts{Name: "authz_snapshot_rebuilds_total", Help: "Authorization snapshot rebuilds."})
	m.authzRebuildFail = prometheus.NewCounter(prometheus.CounterOpts{Name: "authz_snapshot_rebuild_failures_total", Help: "Failed authorization snapshot rebuilds."})
	m.authzRebuildDur = prometheus.NewHistogram(prometheus.HistogramOpts{Name: "authz_snapshot_rebuild_seconds", Help: "Authorization snapshot rebuild duration.",
		Buckets: []float64{.005, .01, .05, .1, .5, 1, 5, 30}})
	m.auditEvents = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "audit_events_total", Help: "Security events recorded in the audit log, by event type and result."}, []string{"type", "result"})
	m.loginAttempts = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "login_attempts_total", Help: "Password login attempts by result."}, []string{"result"})
	m.degraded = prometheus.NewCounter(prometheus.CounterOpts{Name: "session_degraded_total", Help: "Requests validated through the PostgreSQL fallback because Redis was unreachable."})
	m.refreshReuse = prometheus.NewCounter(prometheus.CounterOpts{Name: "refresh_reuse_total", Help: "Refresh-token reuse detections (a rotated token presented again: possible theft)."})
	m.Reg.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.httpReqs, m.httpDur, m.jobRuns, m.jobDur, m.authzVersion, m.authzRebuilds, m.authzRebuildFail, m.authzRebuildDur, m.auditEvents, m.loginAttempts, m.degraded, m.refreshReuse)
	return m
}

// RegisterDB 登记数据库连接池指标。
func (m *Metrics) RegisterDB(db *sql.DB) {
	if m == nil || db == nil {
		return
	}
	m.Reg.MustRegister(collectors.NewDBStatsCollector(db, "hxgoai"))
}

// Handler 提供 /metrics。token 非空时要求 Authorization: Bearer。
func (m *Metrics) Handler(token string) http.Handler {
	h := promhttp.HandlerFor(m.Reg, promhttp.HandlerOpts{})
	if token == "" {
		return h
	}
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})
}

// Gin 记录每个请求。未匹配的路径共用一个标签。
func (m *Metrics) Gin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if m == nil {
			c.Next()
			return
		}
		start := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		m.httpReqs.WithLabelValues(route, c.Request.Method, strconv.Itoa(c.Writer.Status())).Inc()
		m.httpDur.WithLabelValues(route, c.Request.Method).Observe(time.Since(start).Seconds())
	}
}

// Job 记录一次后台任务。
func (m *Metrics) Job(name string, d time.Duration, err error) {
	if m == nil {
		return
	}
	res := "ok"
	if err != nil {
		res = "error"
	}
	m.jobRuns.WithLabelValues(name, res).Inc()
	m.jobDur.WithLabelValues(name).Observe(d.Seconds())
}

// AuthzRebuild 记录一次授权快照重建。
func (m *Metrics) AuthzRebuild(version int64, d time.Duration, err error) {
	if m == nil {
		return
	}
	m.authzRebuilds.Inc()
	m.authzRebuildDur.Observe(d.Seconds())
	if err != nil {
		m.authzRebuildFail.Inc()
		return
	}
	m.authzVersion.Set(float64(version))
}

func (m *Metrics) Degraded() {
	if m != nil {
		m.degraded.Inc()
	}
}

func (m *Metrics) RefreshReuse() {
	if m != nil {
		m.refreshReuse.Inc()
	}
}

// AuditEvent 和 LoginAttempt 是 observe 钩子。事件类型和结果来自代码常量，标签基数有界。
func (m *Metrics) AuditEvent(eventType, result string) {
	if m != nil {
		m.auditEvents.WithLabelValues(eventType, result).Inc()
	}
}

func (m *Metrics) LoginAttempt(result string) {
	if m != nil {
		m.loginAttempts.WithLabelValues(result).Inc()
	}
}
