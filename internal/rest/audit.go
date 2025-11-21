package rest

import (
	"context"
	"net/http"

	"github.com/bxcodec/go-clean-arch/domain"
	"github.com/labstack/echo/v4"
)

type AuditService interface {
	Store(ctx context.Context, audit domain.Audit) error
}

type AuditHandler struct {
	Service AuditService
}

func NewAuditHandler(echo *echo.Echo, service AuditService) {
	handler := &AuditHandler{Service: service}
	echo.POST("/audith", handler.Store)
}

func (h *AuditHandler) Store(e echo.Context) error {
	var audit domain.Audit
	err := e.Bind(&audit)
	if err != nil {
		return e.JSON(http.StatusUnprocessableEntity, err.Error())
	}

	ctx := e.Request().Context()
	err = h.Service.Store(ctx, audit)
	if err != nil {
		return e.JSON(getStatusCode(err), ResponseError{Message: err.Error()})
	}

	return e.JSON(http.StatusCreated, audit)
}
