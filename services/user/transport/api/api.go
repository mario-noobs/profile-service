package api

import (
	"context"
	"demo-service/common"
	"demo-service/helpers"
	"demo-service/proto/pb"
	"demo-service/services/user/entity"
	"github.com/gin-gonic/gin"
	"github.com/viettranx/service-context/core"
	"log/slog"
	"net/http"
	"os"
	"strconv"
)

var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

type Business interface {
	GetUserDetails(ctx context.Context, id int) (*pb.User, error)
	GetUsersByIds(ctx context.Context, ids []int) ([]pb.User, error)
	CreateNewUser(ctx context.Context, data *entity.UserDataCreation) error
}

type Repository interface {
	GetUserById(ctx context.Context, id int) (*pb.User, error)
}

type api struct {
	business   Business
	repository Repository
	time       helpers.Timer
}

func NewAPI(business Business, repository Repository) *api {
	return &api{business: business, repository: repository}
}

func (a *api) GetUserProfileHdl() func(*gin.Context) {
	return func(c *gin.Context) {
		method := "GetUserProfile"
		a.time.Start()
		logger.Info("request", "method", method)

		requester := c.MustGet(core.KeyRequester).(core.Requester)
		ctx := core.ContextWithRequester(c.Request.Context(), requester)

		uid, _ := core.FromBase58(requester.GetSubject())
		requesterId := int(uid.GetLocalID())

		user, err := a.repository.GetUserById(ctx, requesterId)
		if err != nil {
			logger.Error("response", "method", method, "err", err, "ms", a.time.End())
			common.WriteErrorResponse(c, core.ErrUnauthorized.WithError(entity.ErrCannotGetUser.Error()))
			return
		}

		logger.Info("response", "method", method, "data", user, "ms", a.time.End())
		c.JSON(http.StatusOK, core.ResponseData(user))
	}
}

func (a *api) GetUserByIdHdl() func(*gin.Context) {
	return func(c *gin.Context) {
		method := "GetUserById"
		a.time.Start()
		logger.Info("request", "method", method)

		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			common.WriteErrorResponse(c, core.ErrBadRequest.WithError("invalid user id"))
			return
		}

		user, err := a.business.GetUserDetails(c.Request.Context(), id)
		if err != nil {
			logger.Error("response", "method", method, "err", err, "ms", a.time.End())
			common.WriteErrorResponse(c, err)
			return
		}

		logger.Info("response", "method", method, "data", user, "ms", a.time.End())
		c.JSON(http.StatusOK, core.ResponseData(user))
	}
}

func (a *api) GetUsersByIdsHdl() func(*gin.Context) {
	return func(c *gin.Context) {
		method := "GetUsersByIds"
		a.time.Start()
		logger.Info("request", "method", method)

		var body struct {
			Ids []int `json:"ids"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			common.WriteErrorResponse(c, core.ErrBadRequest.WithError(err.Error()))
			return
		}

		users, err := a.business.GetUsersByIds(c.Request.Context(), body.Ids)
		if err != nil {
			logger.Error("response", "method", method, "err", err, "ms", a.time.End())
			common.WriteErrorResponse(c, err)
			return
		}

		logger.Info("response", "method", method, "data", users, "ms", a.time.End())
		c.JSON(http.StatusOK, core.ResponseData(users))
	}
}

func (a *api) CreateUserHdl() func(*gin.Context) {
	return func(c *gin.Context) {
		method := "CreateUser"
		a.time.Start()
		logger.Info("request", "method", method)

		var data entity.UserDataCreation

		if err := c.ShouldBindJSON(&data); err != nil {
			common.WriteErrorResponse(c, core.ErrBadRequest.WithError(err.Error()))
			return
		}

		data.PrepareForInsert()

		if err := data.Validate(); err != nil {
			common.WriteErrorResponse(c, err)
			return
		}

		if err := a.business.CreateNewUser(c.Request.Context(), &data); err != nil {
			logger.Error("response", "method", method, "err", err, "ms", a.time.End())
			common.WriteErrorResponse(c, err)
			return
		}

		logger.Info("response", "method", method, "data", data.Id, "ms", a.time.End())
		c.JSON(http.StatusCreated, core.ResponseData(gin.H{"id": data.Id}))
	}
}
