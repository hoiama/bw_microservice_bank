package di

import (
	"bw_microservice_bank/main/src/api"
	"bw_microservice_bank/main/src/core/account"
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	account2 "bw_microservice_bank/main/src/core/database"
	operations2 "bw_microservice_bank/main/src/core/operation"
	account_service "bw_microservice_bank/main/src/core/transaction"

	"github.com/bindways/bw_microservice_share2/bw_di"
	"github.com/gin-gonic/gin"
	"go.uber.org/dig"
)

func CreateContainer() *dig.Container {
	return new(bw_di.BwDi).Constructor().
		Add(func() *gin.Engine {
			return gin.Default()
		}).
		//Add(new(bw_gin.BwServerGinMetric).Constructor1). //prometheus
		//Add(new(bw_logger.LogServerClient).Constructor). //log service
		Add(new(api.BwAccountTransactionController).Constructor).
		Add(new(operations2.LockStep).Constructor).
		Add(new(operations2.OperationService).Constructor).
		Add(new(api.BwAccountController).Constructor).
		Add(new(api.BwTransactionController).Constructor).
		Add(new(account_service.TransactionService).Constructor).
		Add(new(account.BwAccountDao).Constructor).
		Add(new(account_service.BwTransactionDao).Constructor).
		Add(new(account.AccountService).Constructor).
		Add(new(account2.BwCreatorDatabase).Constructor).
		Add(new(account2.BwPopulateDatabase).Constructor).
		Add(new(operations2.PurchaseStep).Constructor).
		Add(new(operations2.EndStep).Constructor).
		Add(new(operations2.CreditStep).Constructor).
		Add(new(operations2.BwInstallmentStep).Constructor).
		Add(new(operations2.WithdrawStep).Constructor).
		Add(new(transaction.AccountTransactionService).Constructor).
		Add(new(transaction.AccountTransactionDao).Constructor).
		Container()
}
