package user

import (
	"net/http"

	"koopfeedback.de/internal/dto"
	"koopfeedback.de/internal/util"

	"github.com/gin-gonic/gin"
)

func (c *Controller) Get(ctx *gin.Context) {
	authId, _ := ctx.Get("authId")

	user, status := c.UserService.Get(authId.(string))
	if status != http.StatusOK {
		util.APIErrorResponse[any](ctx, "USER_NOT_FOUND", status)
		return
	}

	ctx.JSON(200, util.DefaultAPIResponse[dto.UserDto]{
		Success: true,
		Code:    "USER_FETCHED",
		Data: dto.UserDto{
			ID:           user.ID,
			Name:         user.Name,
			HasSubmitted: user.HasSubmitted,
			IsHost:       user.IsHost,
			Feedback:     make([]dto.FeedbackDto, 0),
			Session:      dto.SessionDto{},
		},
	})
}

func (c *Controller) Delete(ctx *gin.Context) {
	uri, ok := util.APIBindUri[dto.GetUserRequest](ctx)

	if !ok {
		util.APIErrorResponse[dto.GetUserRequest](ctx, "INVALID_BODY", http.StatusConflict)
		return
	}

	authId, _ := ctx.Get("authId")

	status := c.UserService.Delete(authId.(string), uri.ID)
	if status == http.StatusForbidden {
		util.APIErrorResponse[dto.GetUserRequest](ctx, "FORBIDDEN", status)
		return
	} else if status == http.StatusNotFound {
		util.APIErrorResponse[dto.GetUserRequest](ctx, "USER_NOT_FOUND", status)
		return
	}

	ctx.JSON(200, util.DefaultAPIResponse[any]{
		Success: true,
		Code:    "USER_DELETED",
	})
}
