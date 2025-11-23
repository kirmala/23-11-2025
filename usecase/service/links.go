package service

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/kirmala/23-11-2025/model"
	"github.com/kirmala/23-11-2025/repository"
	"github.com/kirmala/23-11-2025/repository/cache"
	"github.com/kirmala/23-11-2025/usecase"
)

type Links struct {
	Repo   repository.Links
	Client http.Client
	Cache  cache.Links
}

func NewLinks(repo repository.Links, cache cache.Links) *Links {
	return &Links{Repo: repo, Client: http.Client{Timeout: 3 * time.Second}, Cache: cache}
}

func (l Links) getStatusWorker(links chan string, statuses chan usecase.StatusResp) {
	for link := range links {
		cachedStatus, ok := l.Cache.Get(link)
		if ok {
			statuses <- usecase.StatusResp{Link: link, Status: cachedStatus}
		}
		resp, err := l.Client.Get(fmt.Sprintf("http://%s", link))
		if err != nil {
			statuses <- usecase.StatusResp{Link: link, Status: usecase.NotAvailable}
			l.Cache.Set(link, usecase.NotAvailable)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 && resp.StatusCode >= 400 {
			statuses <- usecase.StatusResp{Link: link, Status: usecase.NotAvailable}
			l.Cache.Set(link, usecase.NotAvailable)
			return
		}
		statuses <- usecase.StatusResp{Link: link, Status: usecase.Available}
		l.Cache.Set(link, usecase.Available)
	}
}

func (l *Links) getStatus(links model.Links) []usecase.StatusResp {
	poolSize := 50
	statusesChan := make(chan usecase.StatusResp)
	linksChan := make(chan string, poolSize)
	statuses := make([]usecase.StatusResp, len(links.Links))

	for i := 0; i < poolSize; i++ {
		go l.getStatusWorker(linksChan, statusesChan)
	}

	for _, link := range links.Links {
		linksChan <- link
	}

	close(linksChan)

	for i := range len(statuses) {
		resp := <-statusesChan
		statuses[i] = resp
	}

	return statuses
}

func (l *Links) Create(links model.Links) (int64, []usecase.StatusResp, error) {
	uniqueLinks := model.Links{Num: links.Num, Links: make([]string, 0)}

	linkExists := make(map[string]bool, 0)
	for _, link := range links.Links {
		if !linkExists[link] {
			uniqueLinks.Links = append(uniqueLinks.Links, link)
			linkExists[link] = true
		}
	}

	num, err := l.Repo.Create(uniqueLinks)
	if err != nil {
		return 0, nil, fmt.Errorf("adding links to repo: %w", err)
	}
	statuses := l.getStatus(uniqueLinks)

	return num, statuses, nil
}

func generatePDF(statuses map[int64][]usecase.StatusResp) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "", 14)

	pdf.Cell(0, 10, "Links Status Report")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 12)

	for batchNum, items := range statuses {
		pdf.SetFont("Arial", "B", 12)
		pdf.Cell(0, 10, fmt.Sprintf("Batch #%d", batchNum))
		pdf.Ln(8)

		pdf.SetFont("Arial", "", 12)
		if items == nil {
			line := "Not Found"
			pdf.Cell(0, 8, line)
			pdf.Ln(6)
		}
		for _, st := range items {
			line := fmt.Sprintf("%s : %s", st.Link, st.Status)
			pdf.Cell(0, 8, line)
			pdf.Ln(6)
		}

		pdf.Ln(6)
	}

	buf := bytes.Buffer{}
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("converting pdf to bytes: %w", err)
	}
	return buf.Bytes(), nil
}

func (l *Links) GetGroupStatusPDF(nums []int64) ([]byte, error) {
	data := make(map[int64][]usecase.StatusResp, 0)
	for _, num := range nums {
		links, err := l.Repo.Get(num)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				data[num] = nil
				continue
			}
			return nil, fmt.Errorf("getting links form repo: %s", err)
		}
		data[num] = l.getStatus(links)
	}
	pdfBytes, err := generatePDF(data)
	if err != nil {
		return nil, fmt.Errorf("generating pdf %w", err)
	}
	return pdfBytes, nil
}
