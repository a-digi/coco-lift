package rest

import (
	"net/http"

	"github.com/a-digi/coco-lift/resource/event"
	"github.com/a-digi/coco-lift/resource/rest/update"
	"github.com/a-digi/coco-orm/orm/orm"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type DeleteResourceHandler[T any] struct {
	RestRequest RestRequest[T]
	updater     update.Updater
}

func (h *DeleteResourceHandler[T]) ServeHTTP(reqCtx request.RequestContext, eventListener []event.DeleteEventListener) {
	w := reqCtx.GetWriter()
	r := reqCtx.GetRequest()
	ctx := reqCtx.GetDI()

	manager := ctx.GetDatabaseManager()
	if manager == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database manager not available")
		return
	}

	key, value, err := h.updater.ExtractURIIdentity(r)
	if err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	entityType, err := h.updater.ResolveEntityType(any(h.RestRequest.Entity))
	if err != nil {
		response.ErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}

	// 1. Fetch existing entity to confirm it exists before we try deleting
	existingInstance, err := h.updater.FetchExistingEntity(manager, entityType, key, value)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "entity not found" {
			status = http.StatusNotFound
		}
		response.ErrorResponse(w, status, err.Error())
		return
	}

	// 1a. Run BeforeExecution listeners with the about-to-be-deleted entity.
	for _, listener := range eventListener {
		if err := listener.BeforeExecution(reqCtx, existingInstance.Interface()); err != nil {
			response.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	// 2. Build Delete Query using the target blueprint mapping
	builder := &orm.DeleteObjectQueryBuilder{}
	identity := orm.IdentityBag{
		key: value,
	}

	query, args, err := builder.BuildFrom(existingInstance.Interface(), identity)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to build delete query: "+err.Error())
		return
	}

	if manager.Connector == nil || manager.Connector.DB == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database connection is nil")
		return
	}

	_, err = manager.Connector.DB.Exec(query, args...)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to execute delete: "+err.Error())
		return
	}

	// Fire AfterExecution listeners on successful delete only.
	for _, listener := range eventListener {
		listener.AfterExecution(reqCtx, existingInstance.Interface())
	}

	// On success DELETEs often return 204 No Content, but optionally we can return the deleted entity. Follow convention.
	response.SuccessResponse(w, http.StatusOK, existingInstance.Interface())
}
