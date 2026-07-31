package security

import (
	"bytes"
	"errors"
	"net/http"
	"strings"

	"github.com/a-digi/coco-oauth/oauth"
	"github.com/a-digi/coco-server/server/di"
	"github.com/a-digi/coco-server/server/routing"
	"github.com/a-digi/coco-server/server/security"
	"gopkg.in/yaml.v3"
)

type ScopeSecurityLayer struct {
	Validator  oauth.TokenValidator
	Routes     []routing.RouteConfig
	HandlerMap map[string]routing.HandlerInterface
}

// NewScopeSecurityLayer builds the security layer from pre-loaded
// inputs — it doesn't reach back into the host's filesystem. The
// host is expected to have already read its auth config and merged
// its route YAMLs (e.g. via routes.LoadRoutesYAML(configFS)).
//
// Arguments:
//   - handlerMap:   the executor → handler registry.
//   - authCfgBytes: raw bytes of the OAuth config (typical: `config.json`).
//   - yamlBytes:    raw bytes of the merged routes YAML.
func NewScopeSecurityLayer(
	handlerMap map[string]routing.HandlerInterface,
	authCfgBytes []byte,
	yamlBytes []byte,
) *ScopeSecurityLayer {
	authCfg, err := oauth.LoadAuthConfigFromBytes(authCfgBytes)
	if err != nil {
		panic(err)
	}
	validator, err := oauth.NewValidatorFromConfig(authCfg)
	if err != nil {
		panic(err)
	}

	var yamlConfig routing.RoutesYAML
	decoder := yaml.NewDecoder(bytes.NewReader(yamlBytes))
	if err := decoder.Decode(&yamlConfig); err != nil {
		panic(err)
	}

	var flatRoutes []routing.RouteConfig
	for _, parent := range yamlConfig.Routes {
		flatRoutes = append(flatRoutes, flattenRoutesForSecurity(parent, "", parent)...)
	}

	return &ScopeSecurityLayer{
		Validator:  validator,
		Routes:     flatRoutes,
		HandlerMap: handlerMap,
	}
}

func flattenRoutesForSecurity(currentItem routing.RouteConfig, prefix string, parentConfig routing.RouteConfig) []routing.RouteConfig {
	var routeList []routing.RouteConfig

	currentPath := prefix
	if len(currentPath) > 0 && currentPath[len(currentPath)-1] == '/' {
		currentPath = currentPath[:len(currentPath)-1]
	}
	if len(currentItem.Path) > 0 && currentItem.Path[0] != '/' {
		currentPath += "/" + currentItem.Path
	} else {
		currentPath += currentItem.Path
	}

	var currentScopes []string
	if len(parentConfig.Scopes) > 0 {
		currentScopes = append(currentScopes, parentConfig.Scopes...)
	}
	if len(currentItem.Scopes) > 0 {
		currentScopes = append(currentScopes, currentItem.Scopes...)
	}

	scopeMap := make(map[string]bool)
	var finalScopes []string
	for _, s := range currentScopes {
		if !scopeMap[s] {
			scopeMap[s] = true
			finalScopes = append(finalScopes, s)
		}
	}

	currentSecurity := currentItem.Security
	if currentSecurity == "" {
		currentSecurity = parentConfig.Security
	}

	if currentItem.Method != "" && currentItem.Executor != "" {
		route := currentItem
		route.Path = currentPath
		route.Security = currentSecurity
		route.Scopes = finalScopes
		routeList = append(routeList, route)
	}

	if len(currentItem.Children) > 0 {
		for _, child := range currentItem.Children {
			childCopy := currentItem
			childCopy.Scopes = finalScopes
			childRoutes := flattenRoutesForSecurity(child, currentPath, childCopy)
			routeList = append(routeList, childRoutes...)
		}
	}

	return routeList
}

func (s *ScopeSecurityLayer) Authorize(w http.ResponseWriter, r *http.Request, ctx di.Context, route *security.Route) error {
	if route == nil {
		return nil
	}

	requiredScopes := route.Scopes
	reqSecurity := route.Security

	if strings.ToLower(reqSecurity) == "public" {
		return nil
	}

	if strings.ToLower(reqSecurity) != "authenticated" && len(requiredScopes) == 0 {
		return nil
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		handleError(w, http.StatusUnauthorized)
		return errors.New("unauthorized")
	}

	token, err := oauth.ExtractBearer(authHeader)
	if err != nil {
		handleError(w, http.StatusUnauthorized)
		return err
	}

	sub, scopes, _, err := s.Validator.Validate(token)
	if err != nil || sub == "" {
		handleError(w, http.StatusUnauthorized)
		return errors.New("unauthorized")
	}

	if len(requiredScopes) == 0 {
		return nil
	}

	if !isSentinelOnly(scopes) {
		for _, reqScope := range requiredScopes {
			if reqScope == string(ScopeAdminMe) {
				return nil
			}
		}
	}

	hasScope := false
	for _, userScope := range scopes {
		for _, reqScope := range requiredScopes {
			if userScope == reqScope {
				hasScope = true
				break
			}
		}
		if hasScope {
			break
		}
	}

	if !hasScope {
		handleError(w, http.StatusForbidden)
		return errors.New("forbidden")
	}

	return nil
}

func handleError(w http.ResponseWriter, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write([]byte(`{"message": "Access denied"}`))
}
