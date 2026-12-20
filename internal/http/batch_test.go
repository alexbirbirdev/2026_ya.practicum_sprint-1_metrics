package http_test

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	usecase "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/usecase/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/entity"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	httplib "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/handler/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/handler/server"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/http/middleware/compress"
	models "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/models/metric"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/infrastructure/db/inmemory/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type batchRepository struct {
	usecase.MetricsRepository
	calls int
}

func (r *batchRepository) SaveMetrics(_ context.Context, _ []entity.Metric) error {
	r.calls++
	return nil
}

func TestUpdateMetricsLimitsDecodedBody(t *testing.T) {
	repo := &batchRepository{}
	router := httplib.NewHTTPRouter(httplib.HTTPHandlers{
		Metrics: metric.NewMetricHandler(usecase.NewMetricUsecases(repo)),
		Server:  server.NewServerHandler(nil),
	})
	handler := compress.WithCompression(router.Chi)
	const batch = `[{"id":"n","type":"counter","delta":3}]`
	const limit = 1 << 20
	for _, encoding := range []string{"identity", "gzip"} {
		t.Run(encoding, func(t *testing.T) {
			repo.calls = 0
			for _, size := range []int{limit + 1, limit} {
				body := []byte(batch + strings.Repeat(" ", size-len(batch)))
				if encoding == "gzip" {
					var compressed bytes.Buffer
					writer := gzip.NewWriter(&compressed)
					_, err := writer.Write(body)
					require.NoError(t, err)
					require.NoError(t, writer.Close())
					body = compressed.Bytes()
					require.Less(t, len(body), limit)
				}
				req := httptest.NewRequest(http.MethodPost, "/updates/", bytes.NewReader(body))
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("Content-Encoding", encoding)
				res := httptest.NewRecorder()
				handler.ServeHTTP(res, req)
				if size > limit {
					require.Equal(t, http.StatusRequestEntityTooLarge, res.Code)
					require.Zero(t, repo.calls)
				} else {
					require.Equal(t, http.StatusOK, res.Code)
					require.Equal(t, 1, repo.calls)
				}
			}
		})
	}
}

func TestUpdateMetrics(t *testing.T) {
	db, err := models.NewInMemoryMetrics()
	require.NoError(t, err)
	repo := repository.NewMetricsRepository(db)
	router := httplib.NewHTTPRouter(httplib.HTTPHandlers{
		Metrics: metric.NewMetricHandler(usecase.NewMetricUsecases(repo)),
		Server:  server.NewServerHandler(nil),
	})
	post := func(body string) int {
		req := httptest.NewRequest(http.MethodPost, "/updates/", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		res := httptest.NewRecorder()
		router.Chi.ServeHTTP(res, req)
		return res.Code
	}
	for _, body := range []string{
		`null`, `{}`, `[] trailing`,
		`[{"id":"n","type":"counter","delta":3},{"type":"gauge","id":"x"}]`,
		`[{"id":"","type":"counter","delta":1}]`,
	} {
		require.Equal(t, http.StatusBadRequest, post(body), body)
	}
	require.Equal(t, http.StatusOK, post("[]"))
	list, err := repo.ListMetrics()
	require.NoError(t, err)
	require.Empty(t, list)

	const batch = `[
		{"id":"n","type":"counter","delta":2},
		{"id":"x","type":"gauge","value":2.5},
		{"id":"n","type":"counter","delta":3},
		{"id":"x","type":"gauge","value":0}
		]`
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { assert.Equal(t, http.StatusOK, post(batch)) })
	}
	wg.Wait()
	counter, err := repo.FindMetricByNameAndType("n", vo.CounterMetricType)
	require.NoError(t, err)
	require.Equal(t, int64(100), *counter.CounterValue)
	gauge, err := repo.FindMetricByNameAndType("x", vo.GaugeMetricType)
	require.NoError(t, err)
	require.Equal(t, 0.0, *gauge.GaugeValue)
}
