package main

import (
	"SSO/config"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync/atomic"
)

func main() {
	var parsedLbBackendsArr []*server
	var counter atomic.Int64

	cfg, errLoadConf := config.Load()
	if errLoadConf != nil {
		log.Fatal("load config failed : ", errLoadConf)
	}
	lbBackends := cfg.LbBackends
	lbBackendsArr := strings.Split(lbBackends, ",")

	for _, backendServer := range lbBackendsArr {
		backendServerParsed, errParsed := url.Parse(backendServer)
		if errParsed != nil {
			log.Fatal("parse url failed : ", errParsed)
		}
		serverIns := newServer(backendServerParsed)
		serverIns.alive.Store(true)
		parsedLbBackendsArr = append(parsedLbBackendsArr, serverIns)

	}

	go healthcheck(parsedLbBackendsArr)

	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			n := counter.Add(1)
			size := int64(len(parsedLbBackendsArr))
			i := (n - 1) % size
			for k := int64(0); k < size; k++ {
				if parsedLbBackendsArr[i].alive.Load() {
					break
				}
				i = (i + 1) % size
			}
			target := parsedLbBackendsArr[i].url
			r.SetURL(target)
			r.SetXForwarded()
		},
		ErrorHandler: func(writer http.ResponseWriter, request *http.Request, err error) {
			writer.WriteHeader(http.StatusBadGateway)
		},
	}
	if err := http.ListenAndServe(":"+cfg.LbPort, proxy); err != nil {
		log.Fatal(err)
	}
}
