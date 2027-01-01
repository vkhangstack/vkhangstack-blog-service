package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/http"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

type SocialPostHandler struct {
	svc *services.SocialPostService
}

func NewSocialPostHandler(svc *services.SocialPostService) *SocialPostHandler {
	return &SocialPostHandler{svc: svc}
}

// Create handles POST /v1/cms/social-posts
func (h *SocialPostHandler) Create(ctx *gin.Context) {
	req, userID, ok := bindSocialPost(ctx)
	if !ok {
		return
	}
	post, err := h.svc.Create(ctx, userID, req)
	if err != nil {
		socialPostError(ctx, err, "Failed to create social post")
		return
	}
	HandleSuccess(ctx, post, "Social post created")
}

// List handles GET /v1/cms/social-posts, hidden posts included.
func (h *SocialPostHandler) List(ctx *gin.Context) {
	var filter domain.SocialPostFilter
	if err := ctx.ShouldBindQuery(&filter); err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, err.Error())
		return
	}
	posts, total, err := h.svc.List(ctx, filter)
	if err != nil {
		socialPostError(ctx, err, "Failed to list social posts")
		return
	}
	HandleSuccess(ctx, gin.H{"posts": posts, "total": total}, "Success")
}

// Update handles PUT /v1/cms/social-posts/:id
func (h *SocialPostHandler) Update(ctx *gin.Context) {
	req, userID, ok := bindSocialPost(ctx)
	if !ok {
		return
	}
	post, err := h.svc.Update(ctx, userID, ctx.Param("id"), req)
	if err != nil {
		socialPostError(ctx, err, "Failed to update social post")
		return
	}
	HandleSuccess(ctx, post, "Social post updated")
}

// Delete handles DELETE /v1/cms/social-posts/:id
func (h *SocialPostHandler) Delete(ctx *gin.Context) {
	if err := h.svc.Delete(ctx, ctx.Param("id")); err != nil {
		socialPostError(ctx, err, "Failed to delete social post")
		return
	}
	HandleSuccess(ctx, nil, "Social post deleted")
}

// ListPublished handles GET /v1/blog/social-posts (public)
func (h *SocialPostHandler) ListPublished(ctx *gin.Context) {
	var filter domain.SocialPostFilter
	if err := ctx.ShouldBindQuery(&filter); err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, err.Error())
		return
	}
	posts, total, err := h.svc.ListPublished(ctx, filter)
	if err != nil {
		socialPostError(ctx, err, "Failed to list social posts")
		return
	}
	HandleSuccess(ctx, gin.H{"posts": posts, "total": total}, "Success")
}

// GetPublished handles GET /v1/blog/social-posts/:slug (public)
func (h *SocialPostHandler) GetPublished(ctx *gin.Context) {
	post, err := h.svc.GetPublished(ctx, ctx.Param("slug"))
	if err != nil {
		socialPostError(ctx, err, "Failed to load social post")
		return
	}
	HandleSuccess(ctx, post, "Success")
}

// bindSocialPost reads the request body and user, answering the request itself
// when either is invalid.
func bindSocialPost(ctx *gin.Context) (domain.SaveSocialPostRequest, string, bool) {
	var req domain.SaveSocialPostRequest
	err := ctx.ShouldBindJSON(&req)
	if err == nil {
		err = req.Normalize()
	}
	if err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, nil, err.Error())
		return req, "", false
	}
	userID, err := http.GetUserID(ctx)
	if err != nil {
		HandleError(ctx, domain.ErrorCodeForbidden, nil, "Failed to get user ID")
		return req, "", false
	}
	return req, userID, true
}

func socialPostError(ctx *gin.Context, err error, message string) {
	switch {
	case errors.Is(err, domain.ErrSocialPostNotFound):
		HandleError(ctx, domain.ErrorCodeSocialPostNotFound, nil, err.Error())
	case errors.Is(err, domain.ErrSocialPostSlugExists):
		HandleError(ctx, domain.ErrorCodeBlogSlugExists, nil, err.Error())
	default:
		logger.Log.WithError(err).Error(message)
		HandleError(ctx, domain.ErrorCodeInternalServerError, nil, message)
	}
}
