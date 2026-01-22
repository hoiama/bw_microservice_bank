package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/entity"
)

type PurchaseStep struct {
	BaseStep
	accountTransactionServiceDep *transaction.AccountTransactionService
}

func (t *PurchaseStep) Constructor(accountTransactionServiceDep *transaction.AccountTransactionService) *PurchaseStep {
	t.accountTransactionServiceDep = accountTransactionServiceDep
	return t
}

/**
 * operation transaction if type is purchase transaction, will create a transaction and update account values
 */
func (t *PurchaseStep) Do(transaction entity.Transaction, account entity.Account) (updatedAccount entity.Account, err error) {
	if transaction.OperationType.IsPurchase() {
		if err = transaction.ValidPurchase(); err != nil {
			return
		}
		if err = account.SimulateDebit(transaction.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, transaction)
	}
	updatedAccount, err = t.next.Do(transaction, account)
	return
}
