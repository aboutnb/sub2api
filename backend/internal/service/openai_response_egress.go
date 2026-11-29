package service

import (
	"context"
	"net/http"
)

type openAIResponseEgressKey struct{}

func markOpenAIResponseEgress(resp *http.Response, req *http.Request, proxyID int64) *http.Response {
	if resp == nil || req == nil || proxyID < 0 {
		return resp
	}
	responseRequest := resp.Request
	if responseRequest == nil {
		responseRequest = req
	}
	resp.Request = responseRequest.WithContext(context.WithValue(responseRequest.Context(), openAIResponseEgressKey{}, proxyID))
	return resp
}
