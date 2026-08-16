package httpapi

import (
	"net/http"

	"coresample/internal/service"
)

func NewRouter(svc *service.Service) http.Handler {
	h := NewHandler(svc)
	mux := http.NewServeMux()

	mux.HandleFunc("/coreboxes", h.CreateCoreBox)
	mux.HandleFunc("/coreboxes/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/coreboxes/" {
			h.CreateCoreBox(w, r)
			return
		}
		// 处理 /coreboxes/{id}/available-intervals
		h.GetAvailableIntervals(w, r)
	})
	mux.HandleFunc("/applications", h.SubmitApplication)
	mux.HandleFunc("/applications/", h.ApproveApplication)
	mux.HandleFunc("/returns", h.ReturnSample)

	return mux
}
