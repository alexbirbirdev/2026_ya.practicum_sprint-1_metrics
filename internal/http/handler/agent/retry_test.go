package agent

import (
	"io"
	"net"
	"net/http"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSendMetricsRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		h := NewHandler("http://localhost")
		start := time.Now()
		var attempts []time.Duration
		var payload []byte
		h.client.SetTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
			defer req.Body.Close()
			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			if payload == nil {
				payload = body
			}
			require.NotEmpty(t, body)
			require.Equal(t, payload, body)
			attempts = append(attempts, time.Since(start))
			if len(attempts) < 3 {
				return nil, &net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}
			}
			return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Header: make(http.Header), Request: req}, nil
		}))
		delta := int64(4)
		status, err := h.SendMetrics([]dto.Metrics{{ID: "PollCount", MType: "counter", Delta: &delta}})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, []time.Duration{0, time.Second, 4 * time.Second}, attempts)
	})
}

func TestSendMetricDoesNotRetryReadError(t *testing.T) {
	h := NewHandler("http://localhost")
	attempts := 0
	h.client.SetTransport(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		req.Body.Close()
		attempts++
		return nil, &net.OpError{Op: "read", Err: syscall.ECONNRESET}
	}))
	_, err := h.SendMetric(dto.Metrics{ID: "PollCount", MType: "counter"})
	require.ErrorIs(t, err, syscall.ECONNRESET)
	require.Equal(t, 1, attempts)
}
