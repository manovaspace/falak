package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/fryto-ops/apps/api/internal/httpapi"
)

type contract struct {
	Servers []struct {
		URL string `json:"url"`
	} `json:"servers"`
	Paths map[string]map[string]json.RawMessage `json:"paths"`
}

func main() {
	if err := check("openapi/openapi.json"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("OpenAPI paths and operation IDs match the Fiber route table")
}

func check(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open OpenAPI JSON: %w", err)
	}
	defer func() { _ = file.Close() }()
	var api contract
	if err := json.NewDecoder(file).Decode(&api); err != nil {
		return fmt.Errorf("decode OpenAPI JSON: %w", err)
	}
	if len(api.Servers) == 0 {
		api.Servers = append(api.Servers, struct {
			URL string `json:"url"`
		}{URL: "/"})
	}

	app := fiber.New()
	httpapi.Register(app, httpapi.RouteDependencies{})
	actual := make(map[string]bool)
	for _, route := range app.GetRoutes(true) {
		// GetRoutes(true) filters Fiber Use middleware. The path check stays
		// for the group middleware older Fiber versions exposed here.
		if route.Path == "/api/v1/admin" || route.Method == fiber.MethodHead || route.Method == fiber.MethodOptions {
			continue
		}
		actual[routeKey(route.Method, route.Path)] = true
	}

	expected := make(map[string]string)
	operationIDs := make(map[string]string)
	for path, pathItem := range api.Paths {
		servers := api.Servers
		if raw, ok := pathItem["servers"]; ok {
			var pathServers []struct {
				URL string `json:"url"`
			}
			if err := json.Unmarshal(raw, &pathServers); err != nil {
				return fmt.Errorf("decode servers for %s: %w", path, err)
			}
			servers = pathServers
		}
		for method, operationRaw := range pathItem {
			method = strings.ToUpper(method)
			if !isHTTPMethod(method) {
				continue
			}
			var operation struct {
				OperationID string `json:"operationId"`
			}
			if err := json.Unmarshal(operationRaw, &operation); err != nil {
				return fmt.Errorf("decode operation %s %s: %w", method, path, err)
			}
			if operation.OperationID == "" {
				return fmt.Errorf("OpenAPI operation %s %s has no operationId", method, path)
			}
			if previous, exists := operationIDs[operation.OperationID]; exists {
				return fmt.Errorf("duplicate operationId %q on %s and %s %s", operation.OperationID, previous, method, path)
			}
			operationIDs[operation.OperationID] = method + " " + path
			for _, server := range servers {
				key := routeKey(method, joinPath(server.URL, path))
				if previous, exists := expected[key]; exists {
					return fmt.Errorf("OpenAPI route %s is declared by both %s and %s", key, previous, operation.OperationID)
				}
				expected[key] = operation.OperationID
			}
		}
	}

	var missing, undocumented []string
	for route, operationID := range expected {
		if !actual[route] {
			missing = append(missing, fmt.Sprintf("%s (%s)", route, operationID))
		}
	}
	for route := range actual {
		if strings.HasPrefix(route, "GET ") || strings.HasPrefix(route, "POST ") || strings.HasPrefix(route, "PUT ") || strings.HasPrefix(route, "PATCH ") || strings.HasPrefix(route, "DELETE ") {
			if _, ok := expected[route]; !ok {
				undocumented = append(undocumented, route)
			}
		}
	}
	sort.Strings(missing)
	sort.Strings(undocumented)
	if len(missing) > 0 || len(undocumented) > 0 {
		return fmt.Errorf("route parity failed; OpenAPI routes missing from Fiber: [%s]; Fiber routes missing from OpenAPI: [%s]", strings.Join(missing, ", "), strings.Join(undocumented, ", "))
	}
	return nil
}

func joinPath(server, path string) string {
	base := strings.TrimSuffix(server, "/")
	if base == "" {
		base = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if base == "/" {
		return path
	}
	return base + path
}

func routeKey(method, path string) string {
	segments := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for index, segment := range segments {
		if strings.HasPrefix(segment, ":") {
			segments[index] = "{" + strings.TrimPrefix(segment, ":") + "}"
		}
	}
	return method + " /" + strings.Join(segments, "/")
}

func isHTTPMethod(method string) bool {
	switch method {
	case "GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS":
		return true
	default:
		return false
	}
}
