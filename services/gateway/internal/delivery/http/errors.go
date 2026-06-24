// Package http is the Gateway's REST edge: Gin handlers that translate HTTP to
// upstream gRPC calls and map gRPC/domain errors back to a stable HTTP contract.
package http

import (
	"github.com/gin-gonic/gin"

	"github.com/aziemp66/saldo-learning-hub/pkg/apperror"
)

// errorResponse is the stable error envelope returned to REST clients.
type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// writeError maps any error (a gRPC status from upstream, or a local one) into
// a domain sentinel and then to the stable (httpStatus, code, message) tuple.
func writeError(c *gin.Context, err error) {
	domainErr := apperror.FromGRPC(err)
	httpStatus, code, message := apperror.HTTPStatus(domainErr)
	c.JSON(httpStatus, errorResponse{Code: code, Message: message})
}
