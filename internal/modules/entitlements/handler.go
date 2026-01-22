package entitlements

import (
	"PaymentService/internal/common"
	"PaymentService/internal/middleware"
	"net/http"

	"gorm.io/gorm"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service}
}

func tenantFromJWT(r *http.Request) (uint, bool) {
	claims, ok := r.Context().Value(middleware.UserCtxKey).(*middleware.UserClaims)
	if !ok || claims == nil || claims.TenantID == 0 {
		return 0, false
	}
	return claims.TenantID, true
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantFromJWT(r)
	if !ok {
		common.ErrorResponse(w, http.StatusUnauthorized, common.HTTP_UNAUTHORIZED, common.ERR_UNAUTHORIZED, nil)
		return
	}

	out, err := h.service.GetEntitlements(tenantID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			msg := "no active suscription for tenant"
			common.ErrorResponse(w, http.StatusNotFound, common.HTTP_NOT_FOUND, common.ERR_NOT_FOUND, &msg)
			return
		}
		msg := err.Error()
		common.ErrorResponse(w, http.StatusInternalServerError, common.HTTP_SERVER_ERROR, common.ERR_DATABASE_ERROR, &msg)
		return
	}

	common.SuccessResponse(w, common.SUCCESS_RETRIEVED, out, common.HTTP_OK)
}
