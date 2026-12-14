package agent

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"net/http"
	"time"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	resty "github.com/go-resty/resty/v2"
)

type Handler struct {
	client  resty.Client
	baseURL string
}

func NewHandler(baseURL string) *Handler {
	return &Handler{
		client: *resty.New().
			SetRetryCount(3).
			SetRetryWaitTime(3 * time.Second).
			SetRetryMaxWaitTime(3 * time.Second),
		baseURL: baseURL,
	}
}

func (h Handler) SendMetric(in dto.Metrics) (int, error) {
	return h.send("/update/", in)
}

func (h Handler) SendMetrics(metrics []dto.Metrics) (int, error) {
	if len(metrics) == 0 {
		return http.StatusNoContent, nil
	}
	return h.send("/updates/", metrics)
}

func (h Handler) send(path string, in any) (int, error) {
	body, err := json.Marshal(in)
	if err != nil {
		return http.StatusBadRequest, err
	}
	var buf bytes.Buffer
	gzipWriter := gzip.NewWriter(&buf)
	if _, err := gzipWriter.Write(body); err != nil {
		return http.StatusInternalServerError, err
	}
	if err := gzipWriter.Close(); err != nil {
		return http.StatusInternalServerError, err
	}

	resp, err := h.client.R().
		SetHeader("Content-Type", vo.ContentTypeApplicationJSON).
		SetHeader("Content-Encoding", "gzip").
		SetBody(buf.Bytes()).
		Post(h.baseURL + path)
	if err != nil {
		return http.StatusBadRequest, err
	}
	return resp.StatusCode(), nil
}
