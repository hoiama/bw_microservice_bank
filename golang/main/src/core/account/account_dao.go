package account

import (
	"bw_microservice_bank/main/src/config/database"
	"bw_microservice_bank/main/src/entity"
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type BwAccountDao struct {
}

func (t *BwAccountDao) Constructor() *BwAccountDao {
	return t
}

/**
 * get account by accountId
 */
func (t *BwAccountDao) GetAccountByIdForUpdate(accountId uuid.UUID) (account entity.Account, err error) {
	err = database.
		ConnectDatabase().
		QueryRow(context.Background(),
			`SELECT account_id, customer_id, credit, debit, balance, installment, lock, closing, status
         		 FROM accounts
         		 WHERE account_id = $1 
         		 FOR UPDATE`,
			accountId,
		).Scan(
		&account.AccountId,
		&account.CustomerId,
		&account.Credit,
		&account.Debit,
		&account.Balance,
		&account.Installment,
		&account.Lock,
		&account.Closing,
		&account.Status,
	)

	if err != nil {
		log.Logger.Err(err).
			Str("AccountId", accountId.String()).
			Msg("Error inserting account")
	}
	return
}

/**
 * get account by accountId
 */
func (t *BwAccountDao) GetAccountById(accountId uuid.UUID) (account entity.Account, err error) {
	err = database.
		ConnectDatabase().
		QueryRow(context.Background(),
			`SELECT account_id, customer_id, credit, debit, balance, installment, lock, closing, status
         		 FROM accounts
         		 WHERE account_id = $1`,
			accountId,
		).Scan(
		&account.AccountId,
		&account.CustomerId,
		&account.Credit,
		&account.Debit,
		&account.Balance,
		&account.Installment,
		&account.Lock,
		&account.Closing,
		&account.Status,
	)

	if err != nil {
		log.Logger.Err(err).
			Str("AccountId", accountId.String()).
			Msg("Error inserting account")
	}
	return
}

/**
 * create account to customer using document number and accountId
 */
func (t *BwAccountDao) InsertAccount(account entity.Account) (accountInsert entity.Account, err error) {
	err = database.
		ConnectDatabase().
		QueryRow(
			context.Background(),
			"INSERT INTO accounts (account_id, customer_id, balance, credit, debit, installment, lock, closing, status) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) "+
				"RETURNING account_id, customer_id, balance, credit, debit, installment, lock, closing, status",
			account.AccountId,
			account.CustomerId,
			account.Balance,
			account.Credit,
			account.Debit,
			account.Installment,
			account.Lock,
			account.Closing,
			account.Status,
		).Scan(
		&accountInsert.AccountId,
		&accountInsert.CustomerId,
		&accountInsert.Balance,
		&accountInsert.Credit,
		&accountInsert.Debit,
		&accountInsert.Installment,
		&accountInsert.Lock,
		&accountInsert.Closing,
		&accountInsert.Status,
	)

	if err != nil {
		log.Logger.Err(err).
			Str("AccountId", account.AccountId.String()).
			Msg("Error inserting account")
	}
	return
}

/**
 * Delete transaction by id transaction
 */
func (t *BwAccountDao) DeleteAccountById(accountId uuid.UUID) (err error) {
	_, err = database.
		ConnectDatabase().
		Exec(context.Background(),
			"DELETE FROM accounts WHERE account_id = $1",
			accountId,
		)
	if err != nil {
		log.Logger.Err(err).
			Str("AccountId", accountId.String()).
			Msg("Error deleting account")
	}
	return
}
