package types

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/kirmala/23-11-2025/usecase"
)

type PostHandlerRequest struct {
	Links []string
}

type PostHandlerResponse struct {
	Links    map[string]usecase.ResourceStatus
	LinksNum int64
}

func CreatePostHandlerRequest(r *http.Request) (PostHandlerRequest, error) {
	defer func(r io.ReadCloser) {
		io.Copy(io.Discard, r)
		_ = r.Close()
	}(r.Body)

	var req PostHandlerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return PostHandlerRequest{}, fmt.Errorf("error while decoding json: %w", err)
	}
	return req, nil
}

type GetPDFHandlerRequest struct {
	LinksList []int64
}

type GetPDFHandlerResponse struct {
	Links    map[string]usecase.ResourceStatus
	LinksNum int64
}

func CreateGetPDFHandlerRequest(r *http.Request) (GetPDFHandlerRequest, error) {
	defer func(r io.ReadCloser) {
		io.Copy(io.Discard, r)
		_ = r.Close()
	}(r.Body)

	var req GetPDFHandlerRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return GetPDFHandlerRequest{}, fmt.Errorf("error while decoding json: %w", err)
	}
	return req, nil
}
