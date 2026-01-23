package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/dto"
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
func (t *CreditStep) Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error) {
	if transactionCreator.OperationType.IsCredit() {
		newTransaction := transactionCreator.ToTransaction()
		if err = newTransaction.ValidCredit(); err != nil {
			return
		}
		if err = account.SimulateCredit(transactionCreator.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, newTransaction)
	}
	updatedAccount, err = t.next.Do(transactionCreator, account)
	return
}
