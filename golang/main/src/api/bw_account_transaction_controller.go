package api

import (
	avar "bw_microservice_bank/main/src/config/var"
	"bw_microservice_bank/main/src/core/account_transaction"
	"net/http"

	"github.com/bindways/bw_microservice_share/bw_microservice/bw_microservice_customer/entity/bw_authority"
	"github.com/bindways/bw_microservice_share2/bw_gin"
	"github.com/bindways/bw_microservice_share2/bw_oauth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type BwAccountTransactionController struct {
	accountTransactionServiceDep *account_transaction.AccountTransactionService
}

func (t *BwAccountTransactionController) Constructor(accountService *account_transaction.AccountTransactionService) *BwAccountTransactionController {
	t.accountTransactionServiceDep = accountService
	return t
}

func (t *BwAccountTransactionController) Controller(engine *gin.Engine) {

	/**
	* recovery account customer by id with all transactions
	* @return account customer
	* @tested
	 */
	engine.GET(avar.BwMicroserviceBank.GetPublicPath("/account/:accountId/transactions"),
		bw_oauth.CheckHasRoles(bw_authority.BwRoleUser),
		func(context *gin.Context) {
			accountIdRequest := context.Param("accountId")
			accountId, err := uuid.Parse(accountIdRequest)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			accountCreated, err := t.accountTransactionServiceDep.GetAccountWithTransaction(accountId)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			context.JSON(http.StatusOK, accountCreated)
		},
	)
}
