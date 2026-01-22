package api

import (
	avar "bw_microservice_bank/main/src/config/var"
	"bw_microservice_bank/main/src/core/account"
	"bw_microservice_bank/main/src/dto"
	"net/http"

	"github.com/bindways/bw_microservice_share/bw_microservice/bw_microservice_customer/entity/bw_authority"
	"github.com/bindways/bw_microservice_share2/bw_gin"
	"github.com/bindways/bw_microservice_share2/bw_oauth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BwAccountController struct {
	accountServiceDep *account.AccountService
}

func (t *BwAccountController) Constructor(accountService *account.AccountService) *BwAccountController {
	t.accountServiceDep = accountService
	return t
}

func (t *BwAccountController) Controller(engine *gin.Engine) {

	/**
	* create a new account to customer
	* @return account created
	* @tested 19/jan/2026
	 */
	engine.POST(avar.BwMicroserviceBank.GetPublicPath("/account"),
		bw_oauth.CheckHasRoles(bw_authority.BwRoleUser),
		func(context *gin.Context) {
			var accountCreator dto.AccountCreator
			err := context.BindJSON(&accountCreator)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			accountCreated, err := t.accountServiceDep.CreateAccount(accountCreator)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			context.JSON(http.StatusOK, accountCreated)
		},
	)

	/**
	* recovery account customer by id
	* @return account customer
	* @tested
	 */
	engine.GET(avar.BwMicroserviceBank.GetPublicPath("/account/:accountId"),
		bw_oauth.CheckHasRoles(bw_authority.BwRoleUser),
		func(context *gin.Context) {
			accountIdRequest := context.Param("accountId")
			accountId, err := uuid.Parse(accountIdRequest)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			accountCreated, err := t.accountServiceDep.GetAccountById(accountId)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			context.JSON(http.StatusOK, accountCreated)
		},
	)
}
