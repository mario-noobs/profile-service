package api

import (
	"context"
	"demo-service/common"
	"demo-service/proto/pb"
	"demo-service/services/user/entity"
	"github.com/gin-gonic/gin"
	"github.com/viettranx/service-context/core"
	"net/http"
	"strconv"
	"strings"
)

type Business interface {
	GetUserDetails(ctx context.Context, id int) (*pb.User, error)
	GetUsersByIds(ctx context.Context, ids []int) ([]pb.User, error)
	CreateNewUser(ctx context.Context, data *entity.UserDataCreation) error
}

type api struct {
	business Business
}

func NewAPI(business Business) *api {
	return &api{business: business}
}

func (a *api) GetUserProfileHdl() func(c *gin.Context) {
	return func(c *gin.Context) {
		requester := c.MustGet(core.KeyRequester).(core.Requester)
		ctx := core.ContextWithRequester(c.Request.Context(), requester)

		uid, _ := core.FromBase58(requester.GetSubject())
		requesterId := int(uid.GetLocalID())

		user, err := a.business.GetUserDetails(ctx, requesterId)
		if err != nil {
			common.WriteErrorResponse(c, err)
			return
		}

		c.JSON(http.StatusOK, core.ResponseData(user))
	}
}

func (a *api) GetUserByIdHdl() func(c *gin.Context) {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			common.WriteErrorResponse(c, core.ErrNotFound.WithError("invalid user id"))
			return
		}

		user, err := a.business.GetUserDetails(c.Request.Context(), id)
		if err != nil {
			common.WriteErrorResponse(c, err)
			return
		}

		c.JSON(http.StatusOK, core.ResponseData(&pb.PublicUserInfo{
			Id:        int32(user.Id),
			FirstName: user.FirstName,
			LastName:  user.LastName,
		}))
	}
}

func (a *api) GetUsersByIdsHdl() func(c *gin.Context) {
	return func(c *gin.Context) {
		idsParam := c.Query("ids")
		if idsParam == "" {
			common.WriteErrorResponse(c, core.ErrInternalServerError.WithError("ids query parameter is required"))
			return
		}

		parts := strings.Split(idsParam, ",")
		ids := make([]int, 0, len(parts))
		for _, p := range parts {
			id, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil {
				common.WriteErrorResponse(c, core.ErrInternalServerError.WithError("invalid id in ids parameter"))
				return
			}
			ids = append(ids, id)
		}

		users, err := a.business.GetUsersByIds(c.Request.Context(), ids)
		if err != nil {
			common.WriteErrorResponse(c, err)
			return
		}

		publicUsers := make([]*pb.PublicUserInfo, len(users))
		for i := range users {
			publicUsers[i] = &pb.PublicUserInfo{
				Id:        int32(users[i].Id),
				FirstName: users[i].FirstName,
				LastName:  users[i].LastName,
			}
		}

		c.JSON(http.StatusOK, core.ResponseData(publicUsers))
	}
}

func (a *api) CreateUserHdl() func(c *gin.Context) {
	return func(c *gin.Context) {
		var req struct {
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Email     string `json:"email"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			common.WriteErrorResponse(c, core.ErrInternalServerError.WithError(err.Error()))
			return
		}

		data := entity.NewUserForCreation(req.FirstName, req.LastName, req.Email)

		if err := a.business.CreateNewUser(c.Request.Context(), &data); err != nil {
			common.WriteErrorResponse(c, err)
			return
		}

		c.JSON(http.StatusCreated, core.ResponseData(gin.H{"id": data.Id}))
	}
}
