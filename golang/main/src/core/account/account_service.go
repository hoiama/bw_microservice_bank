package account

import (
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"

	"github.com/google/uuid"
)

type AccountService struct {
	accountDaoDep *BwAccountDao
}

func (t *AccountService) Constructor(accountDaoDep *BwAccountDao) *AccountService {
	t.accountDaoDep = accountDaoDep
	return t
}

/**
 * create account to customer using document number
 */
func (t *AccountService) CreateAccount(accountCreator dto.AccountCreator) (accountCreated entity.Account, err error) {
	if err = accountCreator.Valid(); err != nil {
		return
	}
	account := accountCreator.ToAccount()
	accountCreated, err = t.accountDaoDep.InsertAccount(account)
	return
}

/**
 * get account by account_id for update (race condition)
 */
func (t *AccountService) GetAccountForUpdate(accountId uuid.UUID) (account entity.Account, err error) {
	return t.accountDaoDep.GetAccountByIdForUpdate(accountId)
}

/**
 * get account by account_id
 */
func (t *AccountService) GetAccountById(accountId uuid.UUID) (account entity.Account, err error) {
	return t.accountDaoDep.GetAccountById(accountId)
}

/**
 * delete account by id
 */
func (t *AccountService) DeleteAccountById(accountId uuid.UUID) (err error) {
	return t.accountDaoDep.DeleteAccountById(accountId)
}
