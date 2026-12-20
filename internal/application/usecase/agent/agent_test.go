package agent

import (
	"compress/gzip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	handler "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/handler/agent"
	db "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/models/agent"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSendBatch(t *testing.T) {
	keys := db.NewMetricKeys()
	values := db.NewMetricsValues()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/updates/", r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "gzip", r.Header.Get("Content-Encoding"))
		reader, err := gzip.NewReader(r.Body)
		if !assert.NoError(t, err) {
			return
		}
		defer reader.Close()
		var batch []dto.Metrics
		if !assert.NoError(t, json.NewDecoder(reader).Decode(&batch)) {
			return
		}
		delta, value := int64(1), 2.5
		assert.Equal(t, []dto.Metrics{
			{ID: "PollCount", MType: "counter", Delta: &delta},
			{ID: "Alloc", MType: "gauge", Value: &value},
		}, batch)
		if n == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		values.IncCounter("PollCount")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	u := NewAgentUsecase(*handler.NewHandler(server.URL))
	u.sendBatch(keys, values)
	require.Zero(t, requests.Load())
	values.IncCounter("PollCount")
	values.SetGauge("Alloc", 2.5)
	u.sendBatch(keys, values)
	counters, _ := values.Snapshot()
	require.Equal(t, int64(1), counters["PollCount"])
	u.sendBatch(keys, values)
	counters, _ = values.Snapshot()
	require.Equal(t, int64(1), counters["PollCount"])
	require.Equal(t, int32(2), requests.Load())
}

func TestSendBatchFallsBackToLegacyRoute(t *testing.T) {
	var requests atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("POST /update/{$}", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		assert.Equal(t, "gzip", r.Header.Get("Content-Encoding"))
		reader, err := gzip.NewReader(r.Body)
		if !assert.NoError(t, err) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		defer reader.Close()
		var metric dto.Metrics
		if !assert.NoError(t, json.NewDecoder(reader).Decode(&metric)) {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		switch metric.ID {
		case "confirmed":
			delta := int64(1)
			assert.Equal(t, dto.Metrics{ID: "confirmed", MType: "counter", Delta: &delta}, metric)
			w.WriteHeader(http.StatusOK)
		case "failed":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			t.Errorf("unexpected metric: %v", metric)
			w.WriteHeader(http.StatusBadRequest)
		}
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	u := NewAgentUsecase(*handler.NewHandler(server.URL))
	keys := &db.MetricsKeys{CounterMetricsKeys: []string{"confirmed", "failed"}}
	values := db.NewMetricsValues()
	values.IncCounter("confirmed")
	values.IncCounter("failed")

	u.sendBatch(keys, values)

	require.Equal(t, int32(2), requests.Load())
	require.Zero(t, values.Counter("confirmed"))
	require.Equal(t, int64(1), values.Counter("failed"))
}
