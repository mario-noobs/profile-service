package composer

import (
	"demo-service/common"
	userBusiness "demo-service/services/user/business"
	userSQLRepository "demo-service/services/user/repository/mysql"
	userAPI "demo-service/services/user/transport/api"
	"github.com/gin-gonic/gin"
	sctx "github.com/viettranx/service-context"
)

type UserService interface {
	GetUserProfileHdl() func(*gin.Context)
	GetUserByIdHdl() func(*gin.Context)
	GetUsersByIdsHdl() func(*gin.Context)
	CreateUserHdl() func(*gin.Context)
}

func ComposeUserAPIService(serviceCtx sctx.ServiceContext) UserService {
	db := serviceCtx.MustGet(common.KeyCompMySQL).(common.GormComponent)

	userRepo := userSQLRepository.NewMySQLRepository(db.GetDB())
	biz := userBusiness.NewBusiness(userRepo)

	return userAPI.NewAPI(biz, userRepo)
}
