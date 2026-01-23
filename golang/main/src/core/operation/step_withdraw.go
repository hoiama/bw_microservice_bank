package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/dto"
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
func (t *WithdrawStep) Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error) {
	if transactionCreator.OperationType.IsWithdrawal() {
		newTransaction := transactionCreator.ToTransaction()
		if err = newTransaction.ValidWithdraw(); err != nil {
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
