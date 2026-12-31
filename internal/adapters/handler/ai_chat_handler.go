package handler

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/vkhangstack/hexagonal-architecture/internal/adapters/validate"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/domain"
	"github.com/vkhangstack/hexagonal-architecture/internal/core/services"
	"github.com/vkhangstack/hexagonal-architecture/internal/logger"
)

// AIChatHandler serves the English-practice chats. Every route is scoped to the signed-in user.
type AIChatHandler struct {
	svc *services.AIChatService
}

func NewAIChatHandler(svc *services.AIChatService) *AIChatHandler {
	return &AIChatHandler{svc: svc}
}

func (h *AIChatHandler) respond(ctx *gin.Context, data any, err error) {
	code := domain.ErrorCodeInternalServerError
	switch {
	case err == nil:
		HandleSuccess(ctx, data, "Success")
		return
	case errors.Is(err, domain.ErrAIChatNotFound):
		code = domain.ErrorCodeAIChatNotFound
	case errors.Is(err, domain.ErrAIChatRateLimited):
		code = domain.ErrorCodeTooManyRequests
	case errors.Is(err, domain.ErrAINotConfigured), errors.Is(err, domain.ErrAIChatUnavailable):
		code = domain.ErrorCodeAIUnavailable
	case errors.Is(err, domain.ErrAIChatEmpty), errors.Is(err, domain.ErrAIChatDeclined):
		code = domain.ErrorCodePayloadBadRequest
	default:
		logger.Log.WithError(err).Error("AIChatHandler: request failed")
		err = errors.New("something went wrong")
	}
	HandleError(ctx, code, nil, err.Error())
}

func (h *AIChatHandler) userID(ctx *gin.Context) (string, bool) {
	userID, err := getUserID(ctx)
	if err != nil {
		HandleError(ctx, domain.ErrorCodeUnAuthorization, nil, err.Error())
		return "", false
	}
	return userID, true
}

func bindAIChat(ctx *gin.Context, req any) bool {
	if err := ctx.ShouldBindJSON(req); err != nil {
		HandleError(ctx, domain.ErrorCodePayloadBadRequest, validate.FormatValidationError(err), "Invalid request payload")
		return false
	}
	return true
}

// List handles GET /v1/ai-chats, most recently used first.
func (h *AIChatHandler) List(ctx *gin.Context) {
	if userID, ok := h.userID(ctx); ok {
		chats, err := h.svc.ListChats(ctx, userID)
		h.respond(ctx, chats, err)
	}
}

// Get handles GET /v1/ai-chats/:id
func (h *AIChatHandler) Get(ctx *gin.Context) {
	if userID, ok := h.userID(ctx); ok {
		chat, err := h.svc.GetChat(ctx, userID, getParamID(ctx))
		h.respond(ctx, chat, err)
	}
}

// Start handles POST /v1/ai-chats: a new chat with its first message and reply.
func (h *AIChatHandler) Start(ctx *gin.Context) {
	userID, ok := h.userID(ctx)
	if !ok {
		return
	}
	var req domain.StartAIChatRequest
	if bindAIChat(ctx, &req) {
		chat, err := h.svc.StartChat(ctx, userID, req)
		h.respond(ctx, chat, err)
	}
}

// Send handles POST /v1/ai-chats/:id/messages and returns the message and its reply.
func (h *AIChatHandler) Send(ctx *gin.Context) {
	userID, ok := h.userID(ctx)
	if !ok {
		return
	}
	var req domain.SendAIChatMessageRequest
	if bindAIChat(ctx, &req) {
		chat, err := h.svc.SendMessage(ctx, userID, getParamID(ctx), req.Content)
		h.respond(ctx, chat, err)
	}
}

// Delete handles DELETE /v1/ai-chats/:id
func (h *AIChatHandler) Delete(ctx *gin.Context) {
	if userID, ok := h.userID(ctx); ok {
		h.respond(ctx, nil, h.svc.DeleteChat(ctx, userID, getParamID(ctx)))
	}
}
