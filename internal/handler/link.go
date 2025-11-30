package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"workmate/m/internal/helper"
	"workmate/m/internal/logger"
	"workmate/m/internal/service"
	"workmate/m/pkg/response"
)

const EmailRegexp = `^(?:https?:\/\/)?(?:www\.)?[a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]?\.[^\s]{2,}$`

var (
	ErrInvalidLink     = errors.New("invalid URL format")
	ErrTooManyLinks    = errors.New("too many links to check")
	ErrEmptyLinks      = errors.New("no links provided")
	ErrLinksNumInvalid = errors.New("links num is invalid")
	ErrLinksNotFound   = errors.New("links not found")
)

type LinkHandler struct {
	LinkService *service.LinkService
}

func NewLinkHandler(linkService *service.LinkService) *LinkHandler {
	return &LinkHandler{
		LinkService: linkService,
	}
}

type CheckLinkRequest struct {
	Links []string `json:"links" bindings:"required,links"`
}

func (h *LinkHandler) validateLinks(links *[]string) (string, error) {
	if len(*links) == 0 {
		return "", ErrEmptyLinks
	}

	if len(*links) > h.LinkService.MaxLinks {
		return "", ErrTooManyLinks
	}

	for _, link := range *links {
		isValid, err := helper.IsValidByRegexp(link, EmailRegexp)
		if err != nil {
			logger.Error("IsValidByRegexp return error", "error", err)
			return "", err
		}

		if !isValid {
			return link, ErrInvalidLink
		}
	}

	return "", nil
}

func (h *LinkHandler) Get(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query().Get("links_list")
	linksList, err := helper.SliceOfStringsToInts(strings.Split(queryParams, ","))
	if err != nil {
		logger.Error("can't convert links", "error", err)
		response.BadRequest(w, ErrLinksNumInvalid.Error())
		return
	}

	for _, n := range linksList {
		if n <= 0 {
			logger.Debug("BadRequest", "error", ErrLinksNumInvalid.Error())
			response.BadRequest(w, ErrLinksNumInvalid.Error())
			return
		}
		if len(h.LinkService.Links) < n {
			logger.Debug("BadRequest", "error", ErrLinksNotFound.Error())
			response.NotFound(w, ErrLinksNotFound.Error())
			return
		}
	}

	pdf, err := h.LinkService.BuildPdf(linksList)
	if err != nil {
		response.InternalServerError(w, ErrInternalError.Error())
		return
	}

	if err := response.PDF(w, pdf); err != nil {
		response.InternalServerError(w, ErrInternalError.Error())
		return
	}
}

func (h *LinkHandler) Check(w http.ResponseWriter, r *http.Request) {
	var req CheckLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		logger.Debug("Error while decode body", err)
		return
	}

	invalidLink, err := h.validateLinks(&req.Links)
	if err != nil {
		if len(invalidLink) > 0 {
			response.BadRequest(w,
				fmt.Errorf("validation error: %w with %s", err, invalidLink).Error(),
			)
			return
		}
		response.BadRequest(w,
			fmt.Errorf("validation error: %w", err).Error(),
		)
		return
	}

	linkStatus, err := h.LinkService.CheckLinks(req.Links)
	if err != nil {
		response.InternalServerError(w, ErrInternalError.Error())
		return
	}

	response.Created(w, "", linkStatus)
}
