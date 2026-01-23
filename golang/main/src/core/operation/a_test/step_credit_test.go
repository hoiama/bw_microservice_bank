package a_test

import (
	"bw_microservice_bank/main/src/config/di"
	"bw_microservice_bank/main/src/core/account"
	operations2 "bw_microservice_bank/main/src/core/operation"
	"bw_microservice_bank/main/src/core/transaction"
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
	"bw_microservice_bank/main/src/tester"
	"testing"

	"github.com/stretchr/testify/assert"
)

/**
 * Create account and execute credit transaction after check if account was updated correctly
 */
func TestTransactionService_Credit_Success(t1 *testing.T) {
	accountCreator := dto.NewAccountCreator(tester.GetCustomerId0())
	err := di.CreateContainer().Invoke(
		func(operationService *operations2.OperationService,
			accountService *account.AccountService, transactionService *transaction.TransactionService) {

			//create new account
			newAccount, err := accountService.CreateAccount(accountCreator)
			assert.Nil(t1, err)

			//delete account
			defer func() {
				err = accountService.DeleteAccountById(newAccount.AccountId)
				assert.Nil(t1, err)
			}()

			//credit 100 amount
			transactionCreator := dto.NewTransactionCreator(newAccount.AccountId, entity.Credit, 100)
			_, err = operationService.ExecuteTransaction(transactionCreator)
			assert.Nil(t1, err)

			//delete transaction
			defer func() {
				err = transactionService.DeleteTransactionById(newAccount.AccountId)
				assert.Nil(t1, err)
			}()

			//asserts
			accountUpdated, err := accountService.GetAccountForUpdate(newAccount.AccountId)
			assert.Nil(t1, err)
			assert.EqualValues(t1, 100, accountUpdated.Balance)
			assert.EqualValues(t1, 100, accountUpdated.Credit)
			assert.EqualValues(t1, 0, accountUpdated.Debit)
			assert.EqualValues(t1, 0, accountUpdated.Lock)
		},
	)
	assert.Nil(t1, err)
}

/**
 * Create account and execute credit transaction with empty value amount, check if error
 */
func TestBwTransactionService_Credit_Error(t1 *testing.T) {
	accountCreator := dto.NewAccountCreator(tester.GetCustomerId0())
	err := di.CreateContainer().Invoke(
		func(operationService *operations2.OperationService,
			accountService *account.AccountService, transactionService *transaction.TransactionService) {

			//create new account
			newAccount, err := accountService.CreateAccount(accountCreator)
			assert.Nil(t1, err)

			//delete account
			defer func() {
				err = accountService.DeleteAccountById(newAccount.AccountId)
				assert.Nil(t1, err)
			}()

			//credit 0 amount
			transactionCreator := dto.NewTransactionCreator(newAccount.AccountId, entity.Credit, 0)
			_, err = operationService.ExecuteTransaction(transactionCreator)
			assert.NotNil(t1, err)

			//delete transaction
			defer func() {
				err = transactionService.DeleteTransactionById(newAccount.AccountId)
				assert.Nil(t1, err)
			}()

			//asserts
			accountUpdated, err := accountService.GetAccountForUpdate(newAccount.AccountId)
			assert.Nil(t1, err)
			assert.EqualValues(t1, 0, accountUpdated.Balance)
			assert.EqualValues(t1, 0, accountUpdated.Credit)
			assert.EqualValues(t1, 0, accountUpdated.Debit)
			assert.EqualValues(t1, 0, accountUpdated.Lock)
		},
	)
	assert.Nil(t1, err)
}
