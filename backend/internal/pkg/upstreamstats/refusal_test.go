package upstreamstats

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRefusalAfterRingWrap(t *testing.T) {
	at := time.Now()
	s := NewStore(1, at)
	refusal := &http.Response{Request: httptest.NewRequest("POST", "/", nil), StatusCode: 403}
	s.RecordResponse(1, refusal, at)
	s.Record(1, 403, at)
	ExcludeRefusal(refusal)
	if got := s.Snapshot([]int64{1}, at, at)[1]; got.Failures != 1 {
		t.Fatalf("lost a real failure: %+v", got)
	}
}
