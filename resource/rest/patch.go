package rest

import (
	"encoding/json"
	"net/http"

	"github.com/a-digi/coco-lift/resource/event"
	"github.com/a-digi/coco-lift/resource/rest/update"
	"github.com/a-digi/coco-orm/orm/orm"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type PatchResourceHandler[T any] struct {
	RestRequest RestRequest[T]
	updater     update.Updater
}

func (h *PatchResourceHandler[T]) ServeHTTP(reqCtx request.RequestContext, eventListener []event.PatchEventListener) {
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

	existingInstance, err := h.updater.FetchExistingEntity(manager, entityType, key, value)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "entity not found" {
			status = http.StatusNotFound
		}
		response.ErrorResponse(w, status, err.Error())
		return
	}

	bodyBytes, _, err := h.updater.ReadJSONPayload(r)
	if err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	addrMap := existingInstance.Addr().Interface()
	if err := json.Unmarshal(bodyBytes, addrMap); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "failed to patch JSON into entity: "+err.Error())
		return
	}

	builder := &orm.UpdateObjectQueryBuilder{}
	identity := orm.IdentityBag{
		key: value,
	}

	query, args, err := builder.BuildFrom(existingInstance.Interface(), identity)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to build patch query: "+err.Error())
		return
	}

	if manager.Connector == nil || manager.Connector.DB == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database connection is nil")
		return
	}

	_, err = manager.Connector.DB.Exec(query, args...)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to execute patch: "+err.Error())
		return
	}

	response.SuccessResponse(w, http.StatusOK, existingInstance.Interface())
}
