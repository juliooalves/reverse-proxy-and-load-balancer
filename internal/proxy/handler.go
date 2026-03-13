package proxy

import (

	"net/http"
	"net/http/httputil"
	"github.com/juliooalves/reverse-proxy-and-load-balancer/internal/balancer"

)

type ProxyHandler struct{
	Balancer *balancer.RoundRobinBalancer
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request){
	target :=  h.Balancer.GetNext()
	proxy := httputil.NewSingleHostReverseProxy(target)

	r.URL.Host = target.Host
	r.URL.Scheme = target.Scheme
	r.Header.Set("X-Forwarded-Host", r.Header.Get("Host"))
	r.Host = target.Host

	proxy.ServeHTTP(w, r)
}
