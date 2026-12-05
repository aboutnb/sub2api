package service

import (
	"context"

	"github.com/Wei-Shaw/sub2api/internal/requestcapture"
	coderws "github.com/coder/websocket"
)

// WriteCapturedWSClient observes successfully delivered downstream frames.
func WriteCapturedWSClient(ctx context.Context, conn *coderws.Conn, t coderws.MessageType, payload []byte) error {
	capture := requestcapture.FromContext(ctx)
	return capture.DeliverClientFrame(payload, func() error { return conn.Write(ctx, t, payload) })
}
