package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/dto"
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
func (t *PurchaseStep) Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error) {
	if transactionCreator.OperationType.IsPurchase() {
		newTransaction := transactionCreator.ToTransaction()
		if err = newTransaction.ValidPurchase(); err != nil {
			return
		}
		if err = account.SimulateDebit(transactionCreator.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, newTransaction)
	}
	updatedAccount, err = t.next.Do(transactionCreator, account)
	return
}
