package rest

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"

	"github.com/a-digi/coco-lift/resource/event"
	"github.com/a-digi/coco-lift/resource/rest/update"
	"github.com/a-digi/coco-orm/orm/orm"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type PutResourceHandler[T any] struct {
	RestRequest RestRequest[T]
	updater     update.Updater
}

func (h *PutResourceHandler[T]) ServeHTTP(reqCtx request.RequestContext, eventListener []event.PutEventListener) {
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

	// 1. Fetch existing entity
	_, err = h.updater.FetchExistingEntity(manager, entityType, key, value)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "entity not found" {
			status = http.StatusNotFound
		}
		response.ErrorResponse(w, status, err.Error())
		return
	}

	// 2. Read Map payload
	bodyBytes, payloadMap, err := h.updater.ReadJSONPayload(r)
	if err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// 3. Check for completeness constraint (PUT replaces all fields)
	for i := 0; i < entityType.NumField(); i++ {
		field := entityType.Field(i)
		dbTag := field.Tag.Get("db")
		if dbTag == "" || dbTag == "-" {
			continue
		}

		jsonTag := field.Tag.Get("json")
		expectedKey := field.Name
		if jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] == "-" {
				continue
			}
			expectedKey = parts[0]
		}

		// Case-insensitive match for the JSON key
		found := false
		for k := range payloadMap {
			if strings.EqualFold(k, expectedKey) {
				found = true
				break
			}
		}

		if !found {
			response.ErrorResponse(w, http.StatusBadRequest, "missing required field for PUT update: "+expectedKey)
			return
		}
	}

	// 4. Decode into a new instance
	newInstance := reflect.New(entityType).Interface()
	if err := json.Unmarshal(bodyBytes, newInstance); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "failed to unmarshal JSON into entity: "+err.Error())
		return
	}

	// 5. Build Update Query using the IdentityBag blueprint
	builder := &orm.UpdateObjectQueryBuilder{}
	identity := orm.IdentityBag{
		key: value,
	}

	query, args, err := builder.BuildFrom(newInstance, identity)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to build update query: "+err.Error())
		return
	}

	if manager.Connector == nil || manager.Connector.DB == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database connection is nil")
		return
	}

	_, err = manager.Connector.DB.Exec(query, args...)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to execute update: "+err.Error())
		return
	}

	response.SuccessResponse(w, http.StatusOK, newInstance)
}
