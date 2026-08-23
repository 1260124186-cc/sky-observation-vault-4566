package httpapi

import "net/http"

func PathParts(path string) []string {
	var parts []string
	current := ""
	for _, r := range path {
		if r == '/' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
			continue
		}
		current += string(r)
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
func IsCollection(parts []string) bool {
	return len(parts) == 2 && parts[0] == "v1" && parts[1] == "observations"
}
func IsResource(parts []string) bool {
	return len(parts) == 3 && parts[0] == "v1" && parts[1] == "observations" && parts[2] != ""
}
func IsSubresource(parts []string, name string) bool {
	return len(parts) == 4 && parts[1] == "observations" && parts[3] == name
}
func SameMethod(r *http.Request, method string) bool { return r.Method == method }
