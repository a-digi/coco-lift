package rest

import (
	"net/http"

	event "github.com/a-digi/coco-lift/resource/event"
	"github.com/a-digi/coco-lift/resource/model"
	"github.com/a-digi/coco-orm/orm/orm"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type PostResourceHandler[T any] struct {
	RestRequest RestRequest[T]
}

func (h *PostResourceHandler[T]) ServeHTTP(reqCtx request.RequestContext, eventListener []event.PostEventListener) {
	w := reqCtx.GetWriter()
	ctx := reqCtx.GetDI()

	manager := ctx.GetDatabaseManager()
	if manager == nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "database manager not available")
		return
	}

	newInstance, err := model.NewInstance(any(h.RestRequest.Entity))
	if err != nil {
		response.ErrorResponse(w, http.StatusNotFound, err.Error())
		return
	}

	if err := reqCtx.BindJSON(newInstance); err != nil {
		response.ErrorResponse(w, http.StatusBadRequest, "invalid json payload: "+err.Error())
		return
	}

	// 1. Execute BeforeExecution listeners
	for _, listener := range eventListener {
		if err := listener.BeforeExecution(reqCtx, newInstance); err != nil {
			response.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	// 2. Setup defer for AfterExecution listeners
	defer func() {
		for _, listener := range eventListener {
			listener.AfterExecution(reqCtx, newInstance)
		}
	}()

	builder := &orm.InsertObjectQueryBuilder{}
	query, args, err := builder.BuildFrom(newInstance)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to build insert query: "+err.Error())
		return
	}

	_, err = manager.Insert(query, args...)
	if err != nil {
		response.ErrorResponse(w, http.StatusInternalServerError, "failed to execute insert: "+err.Error())
		return
	}

	response.SuccessResponse(w, http.StatusCreated, newInstance)
}
