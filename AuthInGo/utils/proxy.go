package utils

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
)

// ProxyToService transparently forwards HTTP requests to another microservice.
// It acts as the backbone of the API Gateway, utilizing Go's robust `httputil.ReverseProxy`.
func ProxyToService(targetBaseUrl string, pathPrefix string) http.HandlerFunc {

	target, err := url.Parse(targetBaseUrl)
	if err != nil {
		fmt.Println("Error parsing target URL:", err)
		return nil
	}

	proxy := httputil.NewSingleHostReverseProxy(target)

	// The Director function is a hook that gives us full control over the incoming HTTP Request
	// object BEFORE it is serialized and dispatched via TCP socket to the downstream Node/Go server.
	originalDirector := proxy.Director

	proxy.Director = func(r *http.Request) {
		originalDirector(r)

		// 1. Path Rewriting: Strip the frontend API Gateway route prefix before forwarding.
		// Ex: If a user calls `http://localhost:3000/api/v1/hotels/5`
		// The path sent to HotelService (port 3001) will correctly be `/5` or however it parses natively.
		originalPath := r.URL.Path
		strippedPath := strings.TrimPrefix(originalPath, pathPrefix)

		r.URL.Host = target.Host
		r.URL.Path = target.Path + strippedPath
		r.Host = target.Host

		// 2. Identity Injection & Security:
		// When clients authenticate with AuthInGo, a JWT is verified in the middleware
		// and the raw `int64` User UUID is glued into the Golang Context (`r.Context()`).
		// Here, we dynamically rip it out of the context and securely inject it as an
		// HTTP Header ('X-User-ID'). Downstream microservices MUST trust this header 
		// over arbitrary JSON POST bodies to fundamentally prevent hacker impersonation vulnerabilities.
		if userId, ok := r.Context().Value(UserIDKey).(string); ok {
			r.Header.Set("X-User-ID", userId)
		}
	}

	return proxy.ServeHTTP
}