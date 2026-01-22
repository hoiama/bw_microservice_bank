package account_transaction

import (
	"bw_microservice_bank/main/src/core/account"
	"bw_microservice_bank/main/src/core/transaction"
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
	"sync"

	"github.com/google/uuid"
)

type AccountTransactionService struct {
	accountTransactionDaoDep *AccountTransactionDao
	accountService           *account.AccountService
	transactionService       *transaction.TransactionService
}

func (t *AccountTransactionService) Constructor(
	accountTransactionDaoDep *AccountTransactionDao,
	accountService *account.AccountService,
	transactionService *transaction.TransactionService) *AccountTransactionService {

	t.accountTransactionDaoDep = accountTransactionDaoDep
	t.accountService = accountService
	t.transactionService = transactionService
	return t
}

/**
 * operation update account customer and insert transaction that alter account
 */
func (t *AccountTransactionService) UpdateAccountAndInsertTransaction(account entity.Account, transaction entity.Transaction) (updatedAccount entity.Account, err error) {
	return t.accountTransactionDaoDep.UpdateAccountAndInsertTransaction(account, transaction)
}

/**
 * get account with transaction
 */
func (t *AccountTransactionService) GetAccountWithTransaction(accountId uuid.UUID) (accountTransaction dto.AccountTransactions, err error) {
	wg := sync.WaitGroup{}
	var accountErr, transactionErr error

	wg.Add(2)
	go func() {
		defer wg.Done()
		accountTransaction.Account, accountErr = t.accountService.GetAccountById(accountId)
	}()
	go func() {
		defer wg.Done()
		accountTransaction.Transactions, transactionErr = t.transactionService.GetTransactionsByAccountId(accountId)
	}()
	wg.Wait()
	if accountErr != nil {
		return accountTransaction, accountErr
	}
	if transactionErr != nil {
		return accountTransaction, transactionErr
	}
	return
}
