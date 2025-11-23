package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/kirmala/23-11-2025/api/http/types"
	"github.com/kirmala/23-11-2025/model"
	"github.com/kirmala/23-11-2025/usecase"
)

type Links struct {
	service usecase.Links
}

func NewLinks(service usecase.Links) *Links {
	return &Links{service: service}
}

func (l *Links) PostHandler(w http.ResponseWriter, r *http.Request) {
	req, err := types.CreatePostHandlerRequest(r)
	if err != nil {
		types.ProcessError(w, err, nil, http.StatusBadRequest)
		return
	}
	num, statuses, err := l.service.Create(model.Links{Links: req.Links})

	resp := types.PostHandlerResponse{LinksNum: num, Links: make(map[string]usecase.ResourceStatus)}

	for _, item := range statuses {
		resp.Links[item.Link] = item.Status
	}

	types.ProcessError(w, err, resp, http.StatusOK)
}

func (l *Links) GetPDFHandler(w http.ResponseWriter, r *http.Request) {
	req, err := types.CreateGetPDFHandlerRequest(r)
	if err != nil {
		types.ProcessError(w, err, nil, http.StatusBadRequest)
		return
	}

	pdfBytes, err := l.service.GetGroupStatusPDF(req.LinksList)
	if err != nil {
		types.ProcessError(w, err, nil, http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=\"report.pdf\"")
	w.WriteHeader(http.StatusOK)
	w.Write(pdfBytes)
}

func (l *Links) WithLinksHandlers(r chi.Router) {
	r.Route("/links/", func(r chi.Router) {
		r.Post("/", l.PostHandler)
		r.Post("/pdf", l.GetPDFHandler)
	})
}
