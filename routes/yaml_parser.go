package routes

import (
	"io/fs"
	"strings"

	"gopkg.in/yaml.v3"
)

// EmbeddedRoutesPath is the subdirectory under the host's config FS
// where route YAML files live. Host apps `//go:embed` a tree that
// contains a `routes/` folder with files named `route*.yaml`.
const EmbeddedRoutesPath = "routes"

var availableHTTPMethods = []string{"POST", "DELETE", "PUT", "PATCH", "GET"}

// LoadRoutesYAML reads every `route*.yaml` from `configFS/routes/`,
// merges their top-level `routes` arrays, and expands
// `ApiResourceHandler` shorthand entries. Returns the merged YAML
// bytes plus the parsed sequence node.
//
// The host passes its own `fs.FS` (usually an `embed.FS`) so the
// library has zero coupling to any specific application layout.
func LoadRoutesYAML(configFS fs.FS) ([]byte, *yaml.Node) {
	entries, err := fs.ReadDir(configFS, EmbeddedRoutesPath)
	if err != nil {
		panic(err)
	}

	mergedRoot := &yaml.Node{
		Kind: yaml.DocumentNode,
	}
	mergedMapping := &yaml.Node{
		Kind: yaml.MappingNode,
	}
	mergedRoot.Content = append(mergedRoot.Content, mergedMapping)

	mergedRoutesKey := &yaml.Node{
		Kind:  yaml.ScalarNode,
		Value: "routes",
	}
	mergedRoutesSequence := &yaml.Node{
		Kind: yaml.SequenceNode,
	}
	mergedMapping.Content = append(mergedMapping.Content, mergedRoutesKey, mergedRoutesSequence)

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, "route") && strings.HasSuffix(name, ".yaml") {
			yamlBytes, err := fs.ReadFile(configFS, EmbeddedRoutesPath+"/"+name)
			if err != nil {
				panic(err)
			}

			var fileRoot yaml.Node
			err = yaml.Unmarshal(yamlBytes, &fileRoot)
			if err != nil {
				panic(err)
			}

			var fileRoutesNode *yaml.Node
			if len(fileRoot.Content) > 0 && fileRoot.Content[0].Kind == yaml.MappingNode {
				mapping := fileRoot.Content[0]
				for i := 0; i < len(mapping.Content); i++ {
					if mapping.Content[i].Value == "routes" && i+1 < len(mapping.Content) {
						fileRoutesNode = mapping.Content[i+1]
						break
					}
				}
			}

			if fileRoutesNode != nil && fileRoutesNode.Kind == yaml.SequenceNode {
				mergedRoutesSequence.Content = append(mergedRoutesSequence.Content, fileRoutesNode.Content...)
			}
		}
	}

	if len(mergedRoutesSequence.Content) == 0 {
		panic("Could not find any 'routes' arrays in the YAML config files")
	}

	ProcessApiResourceHandlerRoutesRecursive(mergedRoutesSequence)

	// Marshal the updated root node back to YAML bytes
	updatedYamlBytes, err := yaml.Marshal(mergedRoot)
	if err != nil {
		panic(err)
	}

	return updatedYamlBytes, mergedRoutesSequence
}

// ProcessApiResourceHandlerRoutesRecursive walks the parsed YAML and
// expands shorthand ApiResourceHandler entries (one entry per resource,
// no `method:` field) into one flat entry per HTTP verb, inheriting the
// entry's scopes for every method.
//
// IMPORTANT: entries that already declare `method:` are left untouched.
// Previously we fanned out *every* ApiResourceHandler entry into all
// five verbs regardless of whether `method:` was set — which silently
// duplicated per-method blocks, and since coco-server's router returns
// the first path+method match, a `workspaces:read` block declared
// first would swallow POST/PATCH/DELETE, letting read-only users
// perform writes. With per-method scopes in the YAML, expansion must
// be opt-in (omit `method:`) so method-scoped entries survive
// verbatim.
func ProcessApiResourceHandlerRoutesRecursive(node *yaml.Node) {
	if node == nil {
		return
	}
	if node.Kind == yaml.SequenceNode {
		var newContent []*yaml.Node
		for _, route := range node.Content {
			// If this is a mapping node, check for ApiResourceHandler
			if route.Kind == yaml.MappingNode {
				var executor string
				var method string
				var excludeMethods []string
				var childrenIdx = -1
				// Find executor, method, exclude_method, and children index
				for i := 0; i < len(route.Content); i += 2 {
					key := route.Content[i]
					val := route.Content[i+1]
					if key.Value == "executor" {
						executor = val.Value
					}
					if key.Value == "method" {
						method = val.Value
					}
					if key.Value == "exclude_method" && val.Kind == yaml.SequenceNode {
						for _, m := range val.Content {
							excludeMethods = append(excludeMethods, m.Value)
						}
					}
					if key.Value == "children" && val.Kind == yaml.SequenceNode {
						childrenIdx = i + 1
					}
				}
				// Only fan-out when no explicit method is declared.
				// Otherwise the per-method scopes in route-*.yaml files
				// get overwritten with whatever happened to be first.
				if executor == "ApiResourceHandler" && method == "" {
					excludeSet := map[string]struct{}{}
					for _, m := range excludeMethods {
						excludeSet[m] = struct{}{}
					}
					for _, m := range availableHTTPMethods {
						if _, excluded := excludeSet[m]; excluded {
							continue
						}
						newRoute := &yaml.Node{
							Kind: yaml.MappingNode,
							Tag:  "!!map",
						}
						for i := 0; i < len(route.Content); i += 2 {
							key := route.Content[i]
							val := route.Content[i+1]
							if key.Value == "method" || key.Value == "exclude_method" {
								continue
							}
							newRoute.Content = append(newRoute.Content, key, val)
						}
						newRoute.Content = append(newRoute.Content,
							&yaml.Node{Kind: yaml.ScalarNode, Value: "method"},
							&yaml.Node{Kind: yaml.ScalarNode, Value: m},
						)
						newContent = append(newContent, newRoute)
					}
					continue // original shorthand entry is replaced by the fan-out
				}
				// If there are children, process them recursively
				if childrenIdx != -1 {
					ProcessApiResourceHandlerRoutesRecursive(route.Content[childrenIdx])
				}
			}
			newContent = append(newContent, route)
		}
		node.Content = newContent
	}
}

// PrintAllRoutes recursively prints all routes and their children for debugging
func PrintAllRoutes(node *yaml.Node, indent string) {
	if node == nil {
		return
	}
	if node.Kind == yaml.SequenceNode {
		for _, child := range node.Content {
			PrintAllRoutes(child, indent)
		}
	} else if node.Kind == yaml.MappingNode {
		for i := 0; i < len(node.Content); i += 2 {
			key := node.Content[i]
			val := node.Content[i+1]
			println(indent + key.Value + ": " + val.Value)
			// Recursively print children if value is a sequence or mapping
			if val.Kind == yaml.SequenceNode || val.Kind == yaml.MappingNode {
				PrintAllRoutes(val, indent+"  ")
			}
		}
		println(indent + "---")
	}
}
