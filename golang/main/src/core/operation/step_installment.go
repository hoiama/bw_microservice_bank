package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/entity"
)

type BwInstallmentStep struct {
	BaseStep
	accountTransactionServiceDep *transaction.AccountTransactionService
}

func (t *BwInstallmentStep) Constructor(accountTransactionServiceDep *transaction.AccountTransactionService) *BwInstallmentStep {
	t.accountTransactionServiceDep = accountTransactionServiceDep
	return t
}

/**
 * operation transaction if type is Installment transaction
 */
func (t *BwInstallmentStep) Do(transaction entity.Transaction, account entity.Account) (updatedAccount entity.Account, err error) {
	if transaction.OperationType.IsInstallment() {
		if err = account.SimulateDebit(transaction.Amount); err != nil {
			return
		}
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, transaction)
	}
	updatedAccount, err = t.next.Do(transaction, account)
	return
}
