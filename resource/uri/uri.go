package uri

import "strings"

const (
	QueryParamPage     = "page"
	QueryParamLimit    = "limit"
	QueryParamSortKey  = "sortKey"
	QueryParamSortType = "sortType"
)

func SplitURIPath(path string) []string {
	segments := strings.Split(path, "/")
	var result []string
	for _, seg := range segments {
		if seg != "" {
			result = append(result, seg)
		}
	}
	return result
}

// ExtractResourceTypeFromURI extracts the resource from a segment like {res:users} in the path.
// Returns the resource if exactly one such segment is found, otherwise returns empty string.
func ExtractResourceTypeFromURI(path string) string {
	segments := SplitURIPath(path)
	var resource string
	count := 0
	for _, seg := range segments {
		if !strings.HasPrefix(seg, "{res:") || !strings.HasSuffix(seg, "}") {
			continue
		}
		val := strings.TrimSuffix(strings.TrimPrefix(seg, "{res:"), "}")
		if val == "" {
			continue
		}
		resource = val
		count++
	}
	if count != 1 {
		return ""
	}
	return resource
}

func ExtractKeyAndValueFromURI(path string) (key string, value string) {
	segments := SplitURIPath(path)
	for _, seg := range segments {
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			if !strings.HasPrefix(seg, "{res:") {
				inner := seg[1 : len(seg)-1]
				parts := strings.SplitN(inner, ":", 2)
				if len(parts) == 2 {
					return parts[0], parts[1]
				}
			}
		}
	}
	return "", ""
}

func ExtractURIParams(path string, template string) map[string]string {
	pathSegments := SplitURIPath(path)
	templateSegments := SplitURIPath(template)
	params := make(map[string]string)

	for i, tmplSeg := range templateSegments {
		if strings.HasPrefix(tmplSeg, "{") && strings.HasSuffix(tmplSeg, "}") && i < len(pathSegments) {
			key := tmplSeg[1 : len(tmplSeg)-1]
			params[key] = pathSegments[i]
		}
	}

	return params
}
