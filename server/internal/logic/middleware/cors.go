package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"
)

const defaultCORSAllowHeaders = "Origin,Content-Type,Accept,User-Agent,Cookie,Authorization,X-Auth-Token,X-Requested-With,X-Tenant-Id,Accept-Language"

func resolveCORSOptions(isProduct bool, allowedOrigins []string, requestOrigin string) (opts ghttp.CORSOptions, allow bool) {
	requestOrigin = strings.TrimSpace(requestOrigin)
	if requestOrigin == "" {
		if isProduct {
			return ghttp.CORSOptions{}, false
		}
		return ghttp.CORSOptions{
			AllowOrigin:      "*",
			AllowMethods:     "GET,PUT,POST,DELETE,PATCH,HEAD,CONNECT,OPTIONS,TRACE",
			AllowCredentials: "true",
			AllowHeaders:     defaultCORSAllowHeaders,
			MaxAge:           3628800,
		}, true
	}

	normalizedRequestOrigin := normalizeCORSOrigin(requestOrigin)
	for _, allowed := range normalizeCORSOrigins(allowedOrigins) {
		if allowed == "*" || allowed != normalizedRequestOrigin {
			continue
		}
		return ghttp.CORSOptions{
			AllowOrigin:      requestOrigin,
			AllowMethods:     "GET,PUT,POST,DELETE,PATCH,HEAD,CONNECT,OPTIONS,TRACE",
			AllowCredentials: "true",
			AllowHeaders:     defaultCORSAllowHeaders,
			MaxAge:           3628800,
		}, true
	}
	if !isProduct && len(normalizeCORSOrigins(allowedOrigins)) == 0 {
		return ghttp.CORSOptions{
			AllowOrigin:      requestOrigin,
			AllowMethods:     "GET,PUT,POST,DELETE,PATCH,HEAD,CONNECT,OPTIONS,TRACE",
			AllowCredentials: "true",
			AllowHeaders:     defaultCORSAllowHeaders,
			MaxAge:           3628800,
		}, true
	}
	return ghttp.CORSOptions{}, false
}

// mergeCORSAllowHeaders 沿用 GoFrame DefaultCORSOptions 语义，合并预检请求的自定义头
// （如 X-Tenant-Id、Accept-Language 或业务扩展头），避免跨域预检误拦。
func mergeCORSAllowHeaders(base, requested string) string {
	requested = strings.TrimSpace(requested)
	if requested == "" {
		return base
	}
	seen := make(map[string]struct{})
	result := make([]string, 0, 12)
	for _, h := range strings.Split(base, ",") {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		key := strings.ToLower(h)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			result = append(result, h)
		}
	}
	for _, h := range strings.Split(requested, ",") {
		h = strings.TrimSpace(h)
		if h == "" {
			continue
		}
		key := strings.ToLower(h)
		if _, ok := seen[key]; !ok {
			seen[key] = struct{}{}
			result = append(result, h)
		}
	}
	return strings.Join(result, ",")
}

func normalizeCORSOrigins(origins []string) []string {
	result := make([]string, 0, len(origins))
	for _, origin := range origins {
		if normalized := normalizeCORSOrigin(origin); normalized != "" {
			result = append(result, normalized)
		}
	}
	return result
}

func normalizeCORSOrigin(origin string) string {
	return strings.TrimSuffix(strings.TrimSpace(origin), "/")
}
