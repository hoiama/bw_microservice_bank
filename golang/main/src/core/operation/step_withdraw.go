package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/entity"
)

/**
 * Withdraw money from customer account
 */
type WithdrawStep struct {
	BaseStep
	accountTransactionServiceDep *transaction.AccountTransactionService
}

func (t *WithdrawStep) Constructor(accountTransactionServiceDep *transaction.AccountTransactionService) *WithdrawStep {
	t.accountTransactionServiceDep = accountTransactionServiceDep
	return t
}

/**
 * operation transaction if type is withdraw transaction
 */
func (t *WithdrawStep) Do(transaction entity.Transaction, account entity.Account) (updatedAccount entity.Account, err error) {
	if transaction.OperationType.IsWithdrawal() {
		if err = transaction.ValidWithdraw(); err != nil {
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
