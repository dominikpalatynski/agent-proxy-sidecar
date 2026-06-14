package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type Endpoint struct {
	Port    string
	URL     string
	Headers []Header
}

type Header struct {
	Key   string
	Value string
}

func NewProxyHandler(endpoint Endpoint) (*ProxyHandler, error) {
	remote, err := url.Parse(endpoint.URL)
	if err != nil {
		return nil, err
	}

	proxy := httputil.NewSingleHostReverseProxy(remote)
	return &ProxyHandler{
		Remote:  remote,
		Proxy:   proxy,
		Headers: endpoint.Headers,
	}, nil
}

type ProxyHandler struct {
	Remote  *url.URL
	Proxy   *httputil.ReverseProxy
	Headers []Header
}

func (p *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println(r.URL)
	r.Host = p.Remote.Host
	w.Header().Set("X-Ben", "Rad")
	for _, header := range p.Headers {
		r.Header.Set(header.Key, header.Value)
	}
	p.Proxy.ServeHTTP(w, r)
}
