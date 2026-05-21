package event

import (
	"github.com/a-digi/coco-server/server/request"
)

type MethodEventListener interface {
	BeforeExecution(reqCtx request.RequestContext, entity interface{}) error
	AfterExecution(reqCtx request.RequestContext, entity interface{})
}

type PostEventListener interface {
	MethodEventListener
}

type GetEventListener interface {
	MethodEventListener
}

type PutEventListener interface {
	MethodEventListener
}

type PatchEventListener interface {
	MethodEventListener
}

type DeleteEventListener interface {
	MethodEventListener
}
