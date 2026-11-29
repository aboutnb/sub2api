package service

import "time"

type ChannelOperationsFilter struct {
	ChannelID, UpstreamID, AccountID, GroupID int64
	From, Until                               time.Time
	Model, ModelScope, Dimension              string
	Page, PageSize                            int
	QualityBefore                             int64
}

type ChannelOperationsScope struct {
	ChannelID  int64  `json:"channel_id"`
	UpstreamID int64  `json:"upstream_id"`
	AccountID  int64  `json:"account_id"`
	GroupID    int64  `json:"group_id"`
	Model      string `json:"model"`
	ModelScope string `json:"model_scope"`
	Dimension  string `json:"dimension"`
}
type ChannelOperationsSnapshot struct {
	Scope      ChannelOperationsScope   `json:"scope"`
	Usage      ChannelOperationsSection `json:"usage"`
	Quality    ChannelOperationsSection `json:"quality"`
	Errors     ChannelOperationsSection `json:"errors"`
	Capacity   ChannelOperationsSection `json:"capacity"`
	From       time.Time                `json:"from"`
	Until      time.Time                `json:"until"`
	ModelScope string                   `json:"model_scope"`
}
