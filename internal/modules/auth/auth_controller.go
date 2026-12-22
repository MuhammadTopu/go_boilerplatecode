package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/your-org/go-boilerplate/internal/apperr"
	"github.com/your-org/go-boilerplate/internal/utils"
)

type AuthController struct {
	authService *AuthService
}

func NewAuthController(authService *AuthService) *AuthController {
	return &AuthController{authService: authService}
}

// Register: POST /api/auth/register
func (h *AuthController) Register(ctx *gin.Context) {
	var req RegisterRequest
	if !utils.BindJSON(ctx, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		apperr.Respond(ctx, apperr.BadRequest(err.Error()))
		return
	}

	user, err := h.authService.Register(ctx.Request.Context(), req)
	if err != nil {
		apperr.Respond(ctx, err)
		return
	}
	utils.CreatedWithData(ctx, "Registration successful", user)
}

// Login: POST /api/auth/login
func (h *AuthController) Login(ctx *gin.Context) {
	var req LoginRequest
	if !utils.BindJSON(ctx, &req) {
		return
	}
	if err := req.Validate(); err != nil {
		apperr.Respond(ctx, apperr.BadRequest(err.Error()))
		return
	}

	token, err := h.authService.Login(ctx.Request.Context(), req.Email, req.Password)
	if err != nil {
		apperr.Respond(ctx, err)
		return
	}
	utils.OK(ctx, "Login successful", gin.H{"token": token})
}

// Me: GET /api/auth/me (needs a token)
func (h *AuthController) Me(ctx *gin.Context) {
	userID, err := utils.GetUserID(ctx)
	if err != nil {
		apperr.Respond(ctx, apperr.Unauthorized("Invalid token"))
		return
	}

	user, err := h.authService.Me(ctx.Request.Context(), userID.String())
	if err != nil {
		apperr.Respond(ctx, err)
		return
	}
	utils.OK(ctx, "OK", user)
}
