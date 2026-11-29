package main

import (
	"SSO/logevent"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"sync/atomic"
	"time"
)

const endPoint = "/healthz"

type server struct {
	url   *url.URL
	alive atomic.Bool
}

func newServer(url *url.URL) *server {
	return &server{
		url: url,
	}
}

func healthcheck(servers []*server, logger *slog.Logger) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		for _, s := range servers {
			lastAliveStatus := s.alive.Load()
			client := http.Client{
				Timeout: time.Second * 1,
			}
			reqUrl := s.url.String() + endPoint
			req, errReq := http.NewRequest("GET", reqUrl, nil)
			if errReq != nil {
				log.Println(errReq)
			}
			resp, errResp := client.Do(req)
			if errResp != nil {
				s.alive.Store(false)
				logger.Error("server is down",
					logevent.KeyEvent, logevent.BackendDown,
					logevent.KeyInstance, s.url.String(),
					logevent.KeyError, errResp)
				continue
			}
			s.alive.Store(resp.StatusCode == http.StatusOK)

			if err := resp.Body.Close(); err != nil {
				log.Println("could not close response body : ", err)
			}
			if lastAliveStatus != s.alive.Load() {
				log.Println("alive status changed to :", s.alive.Load())
			}
			if lastAliveStatus == false && s.alive.Load() == true {
				logger.Error("server is up",
					logevent.KeyEvent, logevent.BackendUp,
					logevent.KeyInstance, s.url.String())
			}
		}
	}

}
