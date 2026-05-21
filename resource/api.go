package rest

import (
	"net/http"

	event "github.com/a-digi/coco-lift/resource/event"
	"github.com/a-digi/coco-lift/resource/rest"
	uri "github.com/a-digi/coco-lift/resource/uri"
	"github.com/a-digi/coco-server/server/request"
	"github.com/a-digi/coco-server/server/response"
)

type EventListener interface {
	BeforeExecution(reqCtx request.RequestContext, resource string, entity interface{}) error
	AfterExecution(reqCtx request.RequestContext, resource string, entity interface{})
}

type ResourceConfig struct {
	Entity              interface{}
	EventListeners      []EventListener
	PostEventListener   []event.PostEventListener
	GetEventListener    []event.GetEventListener
	PutEventListener    []event.PutEventListener
	PatchEventListener  []event.PatchEventListener
	DeleteEventListener []event.DeleteEventListener
	CustomHandlers      map[string]func(reqCtx request.RequestContext)
}

type ApiResourceHandler struct {
	EntityMap      map[string]ResourceConfig
	EventListeners []EventListener
}

func (h *ApiResourceHandler) AddListener(listener EventListener) {
	h.EventListeners = append(h.EventListeners, listener)
}

func (h *ApiResourceHandler) ServeHTTP(reqCtx request.RequestContext) {
	w := reqCtx.GetWriter()
	r := reqCtx.GetRequest()

	resource := uri.ExtractResourceTypeFromURI(r.URL.Path)
	if resource == "" {
		response.ErrorResponse(w, http.StatusBadRequest, "malformed resource in url")
		return
	}

	resourceConfig, ok := h.EntityMap[resource]
	if !ok || resourceConfig.Entity == nil || resourceConfig.Entity == "" {
		response.ErrorResponse(w, http.StatusNotFound, "entity not supported or empty")
		return
	}

	entity := resourceConfig.Entity

	restReq := rest.RestRequest[interface{}]{
		Uri:    r.URL.Path,
		Entity: entity,
	}

	allListeners := append([]EventListener{}, h.EventListeners...)
	allListeners = append(allListeners, resourceConfig.EventListeners...)

	for _, listener := range allListeners {
		if err := listener.BeforeExecution(reqCtx, resource, entity); err != nil {
			response.ErrorResponse(w, http.StatusBadRequest, err.Error())
			return
		}
	}

	defer func() {
		for _, listener := range allListeners {
			listener.AfterExecution(reqCtx, resource, entity)
		}
	}()

	if customHandler, exists := resourceConfig.CustomHandlers[r.Method]; exists {
		customHandler(reqCtx)
		return
	}

	switch r.Method {
	case http.MethodGet:
		allListeners := append([]event.GetEventListener{}, resourceConfig.GetEventListener...)
		key, value := uri.ExtractKeyAndValueFromURI(r.URL.Path)
		if key != "" && value != "" {
			handler := &rest.GetResourceHandler[interface{}]{RestRequest: restReq}
			handler.ServeHTTP(reqCtx, allListeners)
		} else {
			handler := &rest.GetCollectionResourceHandler[interface{}]{RestRequest: restReq}
			handler.ServeHTTP(reqCtx, allListeners)
		}
		return
	case http.MethodPost:
		allListeners := append([]event.PostEventListener{}, resourceConfig.PostEventListener...)
		handler := &rest.PostResourceHandler[interface{}]{RestRequest: restReq}
		handler.ServeHTTP(reqCtx, allListeners)
		return
	case http.MethodDelete:
		allListeners := append([]event.DeleteEventListener{}, resourceConfig.DeleteEventListener...)
		handler := &rest.DeleteResourceHandler[interface{}]{RestRequest: restReq}
		handler.ServeHTTP(reqCtx, allListeners)
		return
	case http.MethodPut:
		allListeners := append([]event.PutEventListener{}, resourceConfig.PutEventListener...)
		handler := &rest.PutResourceHandler[interface{}]{RestRequest: restReq}
		handler.ServeHTTP(reqCtx, allListeners)
		return
	case http.MethodPatch:
		allListeners := append([]event.PatchEventListener{}, resourceConfig.PatchEventListener...)
		handler := &rest.PatchResourceHandler[interface{}]{RestRequest: restReq}
		handler.ServeHTTP(reqCtx, allListeners)
		return
	}

	response.ErrorResponse(w, http.StatusMethodNotAllowed, "method not supported")
}
