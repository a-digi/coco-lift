package update

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"

	"github.com/a-digi/coco-lift/resource/uri"
	db "github.com/a-digi/coco-orm/orm"
	"github.com/a-digi/coco-orm/orm/model"
)

// Updater provides shared helper methods for PUT and PATCH handlers
type Updater struct{}

func (u *Updater) ExtractURIIdentity(r *http.Request) (string, string, error) {
	key, value := uri.ExtractKeyAndValueFromURI(r.URL.Path)
	if key == "" || value == "" {
		return "", "", fmt.Errorf("path variable is missing")
	}
	return key, value, nil
}

func (u *Updater) ResolveEntityType(entityInterface any) (reflect.Type, error) {
	if entityInterface == nil {
		return nil, fmt.Errorf("entity not supported")
	}

	val := reflect.ValueOf(entityInterface)
	if val.Kind() == reflect.Func {
		resultVals := val.Call(nil)
		if len(resultVals) > 0 {
			entityInterface = resultVals[0].Interface()
		}
	}

	entityType := reflect.TypeOf(entityInterface)
	if entityType.Kind() == reflect.Ptr {
		entityType = entityType.Elem()
	}

	return entityType, nil
}

func (u *Updater) FetchExistingEntity(manager *db.DatabaseManager, entityType reflect.Type, key, value string) (reflect.Value, error) {
	sliceType := reflect.SliceOf(entityType)
	resultsPtr := reflect.New(sliceType)

	selectQuery := &model.SelectQuery{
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
	}

	err := db.FindByQuery(manager, *selectQuery)
	if err != nil {
		return reflect.Value{}, err
	}

	resultsVal := resultsPtr.Elem()
	if resultsVal.Len() == 0 {
		return reflect.Value{}, fmt.Errorf("entity not found")
	}

	// Return the single existing instance
	return resultsVal.Index(0), nil
}

func (u *Updater) ReadJSONPayload(r *http.Request) ([]byte, map[string]interface{}, error) {
	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read body: %v", err)
	}

	var payloadMap map[string]interface{}
	if len(bodyBytes) > 0 {
		if err := json.Unmarshal(bodyBytes, &payloadMap); err != nil {
			return nil, nil, fmt.Errorf("invalid json payload: %v", err)
		}
	} else {
		return nil, nil, fmt.Errorf("empty payload")
	}

	return bodyBytes, payloadMap, nil
}
