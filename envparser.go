package main

import (
	"log"
	"strings"
)

const (
	envPrefix         = "HTTP_SIDECAR_"
	portSuffix        = "_PORT"
	urlSuffix         = "_URL"
	headerPrefix      = "_HEADER_"
	headerValueSuffix = "_VALUE"
)

func loadEndpointsFromEnv(environ []string) []Endpoint {
	endpointMap := make(map[string]Endpoint)

	for _, env := range environ {
		key, value, ok := strings.Cut(env, "=")
		if !ok {
			continue
		}

		if !strings.HasPrefix(key, envPrefix) {
			continue
		}

		rest := strings.TrimPrefix(key, envPrefix)

		var name string

		switch {
		case strings.HasSuffix(rest, portSuffix):
			name = strings.TrimSuffix(rest, portSuffix)

			endpoint := endpointMap[name]
			endpoint.Port = value
			endpointMap[name] = endpoint

		case strings.HasSuffix(rest, urlSuffix):
			name = strings.TrimSuffix(rest, urlSuffix)

			endpoint := endpointMap[name]
			endpoint.URL = value
			endpointMap[name] = endpoint

		case strings.Contains(rest, headerPrefix) && strings.HasSuffix(rest, headerValueSuffix):
			parts := strings.SplitN(rest, headerPrefix, 2)
			if len(parts) != 2 {
				continue
			}

			name = parts[0]

			headerKey := strings.TrimSuffix(parts[1], headerValueSuffix)
			headerKey = strings.ToLower(strings.ReplaceAll(headerKey, "_", "-"))
			if headerKey == "" {
				continue
			}

			endpoint := endpointMap[name]
			endpoint.Headers = append(endpoint.Headers, Header{
				Key:   headerKey,
				Value: value,
			})
			endpointMap[name] = endpoint
		}
	}

	var endpoints []Endpoint
	for name, endpoint := range endpointMap {
		if endpoint.Port == "" || endpoint.URL == "" {
			log.Printf("Skipping endpoint %s: missing port or URL", name)
			continue
		}

		endpoints = append(endpoints, endpoint)
	}

	return endpoints
}
