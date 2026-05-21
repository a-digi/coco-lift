package model

import (
	"errors"
	"reflect"
)

func NewInstance(entity any) (any, error) {
	if entity == nil {
		return nil, errors.New("entity not supported")
	}

	val := reflect.ValueOf(entity)
	if val.Kind() == reflect.Func {
		resultVals := val.Call(nil)
		if len(resultVals) > 0 {
			entity = resultVals[0].Interface()
		}
	}

	entityType := reflect.TypeOf(entity)
	if entityType.Kind() == reflect.Ptr {
		entityType = entityType.Elem()
	}

	return reflect.New(entityType).Interface(), nil
}
