package main

import (
	"SSO/config"
	"SSO/logevent"
	"crypto/rand"
	"log"
	"log/slog"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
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

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("instance", cfg.InstanceID)
	slog.SetDefault(logger)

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

	go healthcheck(parsedLbBackendsArr, logger)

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
			reqID := r.In.Header.Get("X-Request-ID")
			if reqID == "" {
				reqID = rand.Text()
			}
			r.Out.Header.Set("X-Request-ID", reqID)
		},
		ErrorHandler: func(writer http.ResponseWriter, request *http.Request, err error) {
			logger.Error("proxy error",
				logevent.KeyEvent, logevent.ProxyError,
				logevent.KeyBackend, request.URL.Host,
				logevent.KeyRequestID, request.Header.Get("X-Request-ID"),
				logevent.KeyError, err)
			writer.WriteHeader(http.StatusBadGateway)
		},
	}
	if err := http.ListenAndServe(":"+cfg.LbPort, proxy); err != nil {
		log.Fatal(err)
	}
}
