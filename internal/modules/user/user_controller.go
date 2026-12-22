package user

import (
	"github.com/gin-gonic/gin"
	"github.com/your-org/go-boilerplate/internal/apperr"
	"github.com/your-org/go-boilerplate/internal/model"
	"github.com/your-org/go-boilerplate/internal/utils"
)

type UserController struct {
	userService *UserService
}

func NewUserController(userService *UserService) *UserController {
	return &UserController{userService: userService}
}

// Create: POST /api/users (system admin only)
func (h *UserController) Create(ctx *gin.Context) {
	var user model.User
	if !utils.BindJSON(ctx, &user) {
		return
	}

	created, err := h.userService.CreateUser(ctx.Request.Context(), user)
	if err != nil {
		apperr.Respond(ctx, err)
		return
	}
	utils.CreatedWithData(ctx, "User created", created)
}

// GetAll: GET /api/users (system admin only)
func (h *UserController) GetAll(ctx *gin.Context) {
	users, err := h.userService.GetAllUsers(ctx.Request.Context())
	if err != nil {
		apperr.Respond(ctx, err)
		return
	}
	utils.OK(ctx, "OK", users)
}
