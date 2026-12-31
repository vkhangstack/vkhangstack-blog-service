package handler

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/http"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

type TextFeedHandler struct {
	svc *services.TextFeedService
}

func NewTextFeedHandler(svc *services.TextFeedService) *TextFeedHandler {
	return &TextFeedHandler{svc: svc}
}

// Create handles POST /v1/cms/text-feeds
func (h *TextFeedHandler) Create(ctx *gin.Context) {
	req, userID, ok := bindTextFeed(ctx)
	if !ok {
		return
	}
	feed, err := h.svc.Create(ctx, userID, req)
	if err != nil {
		textFeedError(ctx, err, "Failed to create text feed")
		return
	}
	HandleSuccess(ctx, feed, "Text feed created")
}

// List handles GET /v1/cms/text-feeds, hidden entries included.
func (h *TextFeedHandler) List(ctx *gin.Context) {
	var filter domain.TextFeedFilter
	if err := ctx.ShouldBindQuery(&filter); err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, err.Error())
		return
	}
	feeds, total, err := h.svc.List(ctx, filter)
	if err != nil {
		textFeedError(ctx, err, "Failed to list text feeds")
		return
	}
	HandleSuccess(ctx, gin.H{"feeds": feeds, "total": total}, "Success")
}

// ListPublished handles GET /v1/blog/text-feeds (public)
func (h *TextFeedHandler) ListPublished(ctx *gin.Context) {
	var filter domain.TextFeedFilter
	if err := ctx.ShouldBindQuery(&filter); err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, err.Error())
		return
	}
	feeds, total, err := h.svc.ListPublished(ctx, filter)
	if err != nil {
		textFeedError(ctx, err, "Failed to list text feeds")
		return
	}
	HandleSuccess(ctx, gin.H{"feeds": feeds, "total": total}, "Success")
}

// Update handles PUT /v1/cms/text-feeds/:id
func (h *TextFeedHandler) Update(ctx *gin.Context) {
	req, userID, ok := bindTextFeed(ctx)
	if !ok {
		return
	}
	feed, err := h.svc.Update(ctx, userID, ctx.Param("id"), req)
	if err != nil {
		textFeedError(ctx, err, "Failed to update text feed")
		return
	}
	HandleSuccess(ctx, feed, "Text feed updated")
}

// Delete handles DELETE /v1/cms/text-feeds/:id
func (h *TextFeedHandler) Delete(ctx *gin.Context) {
	if err := h.svc.Delete(ctx, ctx.Param("id")); err != nil {
		textFeedError(ctx, err, "Failed to delete text feed")
		return
	}
	HandleSuccess(ctx, nil, "Text feed deleted")
}

// bindTextFeed reads the request body and user, answering the request itself
// when either is invalid.
func bindTextFeed(ctx *gin.Context) (domain.SaveTextFeedRequest, string, bool) {
	var req domain.SaveTextFeedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, err.Error())
		return req, "", false
	}
	req.Content = strings.TrimSpace(req.Content)
	if req.Content == "" {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, "content must not be blank")
		return req, "", false
	}
	userID, err := http.GetUserID(ctx)
	if err != nil {
		HandleError(ctx, domain.ErrorCodeForbidden, nil, "Failed to get user ID")
		return req, "", false
	}
	return req, userID, true
}

func textFeedError(ctx *gin.Context, err error, message string) {
	if errors.Is(err, domain.ErrTextFeedNotFound) {
		HandleError(ctx, domain.ErrorCodeTextFeedNotFound, nil, err.Error())
		return
	}
	logger.Log.WithError(err).Error(message)
	HandleError(ctx, domain.ErrorCodeInternalServerError, nil, message)
}
