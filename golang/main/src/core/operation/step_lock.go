package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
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
func (t *LockStep) Do(transaction entity.Transaction, account entity.Account) (updatedAccount entity.Account, err error) {
	if transaction.OperationType.IsLock() {
		if err = transaction.ValidLock(); err != nil {
			return
		}
		if err = account.SimulateLock(transaction.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, transaction)
	}
	updatedAccount, err = t.next.Do(transaction, account)
	return
}
