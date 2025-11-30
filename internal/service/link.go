package service

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"workmate/m/internal/logger"
	"workmate/m/internal/model"
	"workmate/m/pkg/pdf"
)

const (
	LinkAvailable   = "available"
	LinkUnavailable = "not available"
)

type LinkService struct {
	LinksNum uint
	MaxLinks int
	Links    []model.CheckLink
	mutex    sync.Mutex
}

func NewLinkService(maxLinks int) *LinkService {
	return &LinkService{LinksNum: 0, MaxLinks: maxLinks, Links: []model.CheckLink{}}
}

func (s *LinkService) CheckLinks(links []string) (model.CheckLink, error) {
	response := &model.CheckLink{
		Links: map[string]string{},
	}

	for _, link := range links {
		response.Links[link] = LinkUnavailable
	}

	logger.Debug("Start pings", "links", links)

	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, link := range links {
		wg.Add(1)
		go func(l string) {
			url := l
			if !strings.HasPrefix(l, "http://") &&
				!strings.HasPrefix(l, "https://") {
				url = "https://" + l
			}

			logger.Debug("Start ping", "link", url)

			defer wg.Done()

			client := http.Client{Timeout: 5 * time.Second}
			resp, err := client.Head(url)
			if err != nil {
				logger.Debug("Error", "link", url, "error", err)
				return
			}
			defer func() {
				if err := resp.Body.Close(); err != nil {
					logger.Error("Error while Body closing", "error", err)
				}
			}()
			logger.Debug(link, "status", resp.StatusCode)

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				mu.Lock()
				response.Links[l] = LinkAvailable
				mu.Unlock()
			}
		}(link)
	}

	wg.Wait()

	s.mutex.Lock()
	s.LinksNum += 1
	response.LinksNum = s.LinksNum
	arr := append(s.Links, *response)
	s.Links = arr
	s.mutex.Unlock()

	return *response, nil
}

func (s *LinkService) BuildPdf(linkNums []int) (pdf.Pdf, error) {
	config := pdf.Config{
		FontPath: "./assets/fonts/Roboto-Regular.ttf",
		FontSize: 14,
	}

	p, err := pdf.NewPdf(config)
	if err != nil {
		logger.Error("cannot init pdf", "error", err)
		return nil, errors.New("can't create pdf")
	}

	if err := p.AddPage(); err != nil {
		logger.Error("cannot add page to pdf", "error", err)
		return nil, errors.New("can't create pdf")
	}

	for _, num := range linkNums {
		link := s.Links[num-1]

		jsonData, err := json.Marshal(link)
		if err != nil {
			logger.Error("can't marshal CheckLink", "error", err)
			return nil, errors.New("can't marshal CheckLink")
		}

		if err := p.AddText(string(jsonData)); err != nil {
			logger.Error("cannot add text to pdf", "error", err)
			return nil, errors.New("can't create pdf")
		}
	}

	return p, nil
}
