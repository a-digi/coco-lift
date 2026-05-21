package rest

import (
	"fmt"
	"net/http"
	"reflect"
	"strconv"

	event "github.com/a-digi/coco-lift/resource/event"
	uri "github.com/a-digi/coco-lift/resource/uri"
	db "github.com/a-digi/coco-orm/orm"
	"github.com/a-digi/coco-orm/orm/model"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type GetCollectionResourceHandler[T any] struct {
	RestRequest RestRequest[T]
}

func (h *GetCollectionResourceHandler[T]) ServeHTTP(reqCtx request.RequestContext, eventListener []event.GetEventListener) {
	w := reqCtx.GetWriter()
	r := reqCtx.GetRequest()
	ctx := reqCtx.GetDI()

	manager := ctx.GetDatabaseManager()
	if manager == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database manager not available")
		return
	}

	selectQuery, err := h.buildSelectQuery(r)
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
		fmt.Printf("Warning: failed to auto-eager load relations: %v\n", err)
	}

	response.SuccessResponse(w, http.StatusOK, reflect.ValueOf(selectQuery.Entity).Elem().Interface())
}

func (h *GetCollectionResourceHandler[T]) buildSelectQuery(r *http.Request) (*model.SelectQuery, error) {
	page := db.DefaultPage
	limit := db.DefaultLimit

	q := r.URL.Query()

	if p := q.Get(uri.QueryParamPage); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			page = v
		}
	}

	if l := q.Get(uri.QueryParamLimit); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	var entityType reflect.Type
	entityInterface := any(h.RestRequest.Entity)
	if entityInterface != nil {
		val := reflect.ValueOf(entityInterface)
		if val.Kind() == reflect.Func {
			resultVals := val.Call(nil)
			if len(resultVals) > 0 {
				entityInterface = resultVals[0].Interface()
			}
		}

		entityType = reflect.TypeOf(entityInterface)
		if entityType.Kind() == reflect.Ptr {
			entityType = entityType.Elem()
		}
	} else {
		return nil, fmt.Errorf("entity type is nil")
	}

	sliceType := reflect.SliceOf(entityType)
	resultsPtr := reflect.New(sliceType)

	var sorting []model.Sorting
	sortKey := q.Get(uri.QueryParamSortKey)
	sortType := q.Get(uri.QueryParamSortType)

	if sortKey != "" {
		direction := model.SortDirectionAsc
		if sortType == "desc" {
			direction = model.SortDirectionDesc
		}

		sorting = append(sorting, model.Sorting{
			Column:    sortKey,
			Direction: direction,
		})
	}

	var parsedFilters []model.Filter
	uriFilters, _ := uri.FindFiltersInUri(r.URL.String())
	for _, uf := range uriFilters {
		var mappedType model.FilterType
		switch uf.Operator {
		case uri.FilterLike:
			mappedType = model.FilterTypePartialMatch
		case uri.FilterExact:
			mappedType = model.FilterTypeExactMatch
		case uri.FilterDateGte:
			mappedType = model.FilterTypeDateGte
		case uri.FilterDateLte:
			mappedType = model.FilterTypeDateLte
		case uri.FilterGte:
			mappedType = model.FilterTypeGte
		case uri.FilterLte:
			mappedType = model.FilterTypeLte
		default:
			continue
		}

		parsedFilters = append(parsedFilters, model.Filter{
			Column: uf.Field,
			Value:  uf.Value,
			Type:   mappedType,
		})
	}

	return &model.SelectQuery{
		Entity: resultsPtr.Interface(),
		Pagination: model.Pagination{
			Page:  page,
			Limit: limit,
		},
		Sorting: sorting,
		Filters: parsedFilters,
	}, nil
}
