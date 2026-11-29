package service

import "github.com/gin-gonic/gin"

const OpsClientCanceledCode = "client_canceled"

func MarkOpsClientCancellation(c *gin.Context, stream bool) {
	MarkOpsStreamErrorValue(c, OpsStreamError{
		ErrType:        OpsClientCanceledCode,
		Code:           OpsClientCanceledCode,
		Message:        "Client disconnected: context canceled",
		IntendedStatus: 499,
		RequestScoped:  true,
		NonStream:      !stream,
	})
}
