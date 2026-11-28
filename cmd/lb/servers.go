package main

import (
	"log"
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

func healthcheck(servers []*server) {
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
				log.Println(errResp)
				s.alive.Store(false)
				continue
			}
			s.alive.Store(resp.StatusCode == http.StatusOK)
			if err := resp.Body.Close(); err != nil {
				log.Println("could not close response body : ", err)
			}
			if lastAliveStatus != s.alive.Load() {
				log.Println("alive status changed to :", s.alive.Load())
			}
		}
	}

}
