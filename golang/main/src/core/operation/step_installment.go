package operation

import (
	transaction "bw_microservice_bank/main/src/core/account_transaction"
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
)

type InstallmentStep struct {
	BaseStep
	accountTransactionServiceDep *transaction.AccountTransactionService
}

func (t *InstallmentStep) Constructor(accountTransactionServiceDep *transaction.AccountTransactionService) *InstallmentStep {
	t.accountTransactionServiceDep = accountTransactionServiceDep
	return t
}

/**
 * operation transaction if type is Installment transaction
 */
func (t *InstallmentStep) Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error) {
	if transactionCreator.OperationType.IsInstallment() {
		newTransaction := transactionCreator.ToTransaction()
		installmentRemainAmount := newTransaction.DefineInstallment(1, transactionCreator.Installment)
		if err = newTransaction.ValidInstallment(); err != nil {
			return
		}
		account.InstallmentIncrement(installmentRemainAmount)
		if err = account.SimulateDebit(newTransaction.Amount); err != nil {
			return
		}
		/*
				TODO:
					- store in another database the remains installments futures to pay
			        - each installments will need have specific date
					- to runner to execute operation and automatic purchase in closing day.
		*/
		return t.accountTransactionServiceDep.UpdateAccountAndInsertTransaction(account, newTransaction)
	}
	updatedAccount, err = t.next.Do(transactionCreator, account)
	return
}
