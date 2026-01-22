package api

import (
	"bw_microservice_bank/main/src/config/router"
	"bw_microservice_bank/main/src/core/operation"
	"bw_microservice_bank/main/src/dto"
	"net/http"

	"github.com/bindways/bw_microservice_share/bw_microservice/bw_microservice_customer/entity/bw_authority"
	"github.com/bindways/bw_microservice_share2/bw_gin"
	"github.com/bindways/bw_microservice_share2/bw_oauth"
	"github.com/gin-gonic/gin"
)

/**
 * controller to account_transaction transasctions
 */
type BwTransactionController struct {
	operationServiceDep *operation.OperationService
}

func (t *BwTransactionController) Constructor(transactionService *operation.OperationService) *BwTransactionController {
	t.operationServiceDep = transactionService
	return t
}

func (t *BwTransactionController) Controller(engine *gin.Engine) {

	/**
	* recovery account customer by id
	* @return account customer
	* @tested
	 */
	engine.POST(router.MicroserviceBank.GetPublicPath("/transaction"),
		bw_oauth.CheckHasRoles(bw_authority.BwRoleUser),
		func(context *gin.Context) {
			var transactionCreator dto.TransactionCreator
			err := context.BindJSON(&transactionCreator)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			accountUpdated, err := t.operationServiceDep.ExecuteTransaction(transactionCreator)
			if err != nil {
				bw_gin.NewErrorResponse400(context, err)
				return
			}
			context.JSON(http.StatusOK, accountUpdated)
		},
	)
}
