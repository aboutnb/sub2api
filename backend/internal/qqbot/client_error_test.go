package qqbot

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestQQDeliveryErrorKeepsTraceWithoutResponseContent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Tps-trace-ID", "trace-123_abc")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":11292,"message":"private reply text and credentials"}`))
	}))
	defer server.Close()
	s := newMatureFixtureService(nil, nil, false, nil)
	s.qqURL = server.URL
	_, err := s.qqRequestMethodWithToken(context.Background(), DefaultConfig(), "private-token", http.MethodPost, "/messages", nil)
	var qqErr *qqRequestError
	require.ErrorAs(t, err, &qqErr)
	require.Equal(t, 11292, qqErr.Code)
	require.EqualError(t, err, "QQ HTTP 400 / code 11292 / trace trace-123_abc")
	require.NotContains(t, err.Error(), "private")
}

func TestQQTraceIDRejectsInvalidOrOversizedValues(t *testing.T) {
	for _, value := range []string{"", "trace\nforged", "trace secret", "<script>", strings.Repeat("a", 129)} {
		require.Empty(t, qqTraceID(value))
	}
	require.Equal(t, "abc-123_DEF", qqTraceID("abc-123_DEF"))
	require.Equal(t, strings.Repeat("a", 128), qqTraceID(strings.Repeat("a", 128)))
	require.Equal(t, "QQ HTTP 400 / code 11292", (&qqRequestError{StatusCode: 400, Code: 11292}).Error())
}
