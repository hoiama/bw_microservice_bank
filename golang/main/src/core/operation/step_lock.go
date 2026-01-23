package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
)

type LockStep struct {
	BaseStep
	accountTransactionServiceDep *transaction.AccountTransactionService
}

func (t *LockStep) Constructor(accountTransactionServiceDep *transaction.AccountTransactionService) *LockStep {
	t.accountTransactionServiceDep = accountTransactionServiceDep
	return t
}

/**
 * operation transaction if type is purchase transaction, will create a transaction and update account values
 */
func (t *LockStep) Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error) {
	if transactionCreator.OperationType.IsLock() {
		newTransaction := transactionCreator.ToTransaction()
		if err = newTransaction.ValidLock(); err != nil {
			return
		}
		if err = account.SimulateLock(transactionCreator.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, newTransaction)
	}
	updatedAccount, err = t.next.Do(transactionCreator, account)
	return
}
