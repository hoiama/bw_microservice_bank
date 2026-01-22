package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/entity"
)

type CreditStep struct {
	BaseStep
	accountTransactionServiceDep *transaction.AccountTransactionService
}

func (t *CreditStep) Constructor(accountTransactionServiceDep *transaction.AccountTransactionService) *CreditStep {
	t.accountTransactionServiceDep = accountTransactionServiceDep
	return t
}

/**
 * operation transaction if type is credit transaction
 */
func (t *CreditStep) Do(transaction entity.Transaction, account entity.Account) (updatedAccount entity.Account, err error) {
	if transaction.OperationType.IsCredit() {
		if err = transaction.ValidCredit(); err != nil {
			return
		}
		if err = account.SimulateCredit(transaction.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, transaction)
	}
	updatedAccount, err = t.next.Do(transaction, account)
	return
}
