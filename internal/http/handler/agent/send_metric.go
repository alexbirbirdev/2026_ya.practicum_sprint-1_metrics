package agent

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"

	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/application/dto"
	vo "github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/domain/value_object"
	"github.com/alexbirbirdev/2026_ya.practicum_sprint-1_metrics/internal/retry"
	resty "github.com/go-resty/resty/v2"
)

type Handler struct {
	client  *resty.Client
	baseURL string
}

func NewHandler(baseURL string) *Handler {
	return &Handler{
		client:  resty.New(),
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

	var resp *resty.Response
	err = retry.Do(context.Background(), isDialError, func() error {
		var sendErr error
		resp, sendErr = h.client.R().
			SetHeader("Content-Type", vo.ContentTypeApplicationJSON).
			SetHeader("Content-Encoding", "gzip").
			SetBody(buf.Bytes()).
			Post(h.baseURL + path)
		return sendErr
	})
	if err != nil {
		return http.StatusBadRequest, err
	}
	return resp.StatusCode(), nil
}

func isDialError(err error) bool {
	var opErr *net.OpError
	if !errors.As(err, &opErr) || opErr.Op != "dial" || errors.Is(err, context.Canceled) {
		return false
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return dnsErr.IsTimeout || dnsErr.IsTemporary
	}
	var addrErr *net.AddrError
	return !errors.As(err, &addrErr)
}
