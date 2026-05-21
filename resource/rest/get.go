package rest

import (
	"fmt"
	"net/http"
	"reflect"

	event "github.com/a-digi/coco-lift/resource/event"
	uri "github.com/a-digi/coco-lift/resource/uri"
	db "github.com/a-digi/coco-orm/orm"
	"github.com/a-digi/coco-orm/orm/model"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type GetResourceHandler[T any] struct {
	RestRequest RestRequest[T]
}

func (h *GetResourceHandler[T]) ServeHTTP(reqCtx request.RequestContext, eventListener []event.GetEventListener) {
	w := reqCtx.GetWriter()
	ctx := reqCtx.GetDI()

	manager := ctx.GetDatabaseManager()
	if manager == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database manager not available")
		return
	}

	key, value := uri.ExtractKeyAndValueFromURI(reqCtx.GetRequest().URL.Path)
	if key == "" || value == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "path variable is missing")
		return
	}

	selectQuery, err := h.buildSelectQueryByKV(key, value)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	err = db.FindByQuery(manager, *selectQuery)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Dynamically Eager Load m2o relations natively parsing the pointer slice
	err = manager.AutoEagerLoadRelations(selectQuery.Entity)
	if err != nil {
		fmt.Printf("Warning: failed to auto-eager load m2o relations: %v\n", err)
	}

	// Dynamically Eager Load m2m relations natively parsing the pointer slice
	err = manager.AutoEagerLoadM2MRelations(selectQuery.Entity)
	if err != nil {
		fmt.Printf("Warning: failed to auto-eager load m2m relations: %v\n", err)
	}

	resultsVal := reflect.ValueOf(selectQuery.Entity).Elem()
	if resultsVal.Len() == 0 {
		response.ErrorResponse(w, http.StatusNotFound, "entity not found")
		return
	}

	dbEntry := resultsVal.Index(0).Interface()

	response.SuccessResponse(w, http.StatusOK, dbEntry)
}

func (h *GetResourceHandler[T]) resolveEntityInterface() (any, error) {
	entityInterface := any(h.RestRequest.Entity)
	if entityInterface == nil {
		return nil, fmt.Errorf("entity type is nil")
	}

	val := reflect.ValueOf(entityInterface)
	if val.Kind() == reflect.Func {
		resultVals := val.Call(nil)
		if len(resultVals) > 0 {
			entityInterface = resultVals[0].Interface()
		}
	}

	return entityInterface, nil
}

func (h *GetResourceHandler[T]) buildSelectQueryByKV(key string, value string) (*model.SelectQuery, error) {
	entityInterface, err := h.resolveEntityInterface()
	if err != nil {
		return nil, err
	}

	entityType := reflect.TypeOf(entityInterface)
	if entityType.Kind() == reflect.Ptr {
		entityType = entityType.Elem()
	}

	sliceType := reflect.SliceOf(entityType)
	resultsPtr := reflect.New(sliceType)

	return &model.SelectQuery{
		Entity: resultsPtr.Interface(),
		Filters: []model.Filter{
			{
				Column: key,
				Value:  value,
				Type:   model.FilterTypeExactMatch,
			},
		},
		Pagination: model.Pagination{
			Page:  1,
			Limit: 1,
		},
	}, nil
}
