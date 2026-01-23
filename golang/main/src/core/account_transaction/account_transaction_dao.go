package account_transaction

import (
	"bw_microservice_bank/main/src/config/database"
	"bw_microservice_bank/main/src/entity"

	"golang.org/x/net/context"
)

type AccountTransactionDao struct {
}

func (t *AccountTransactionDao) Constructor() *AccountTransactionDao {
	return t
}

/**
 * operation update account customer and insert transaction that alter account
 */
func (t *AccountTransactionDao) UpdateAccountAndInsertTransaction(account entity.Account, transaction entity.Transaction) (updatedAccount entity.Account, err error) {
	ctx := context.Background()
	tx, err := database.ConnectDatabase().Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)

	//update account customer
	err = tx.QueryRow(ctx, `
		UPDATE accounts
		SET credit = $1,
			debit = $2,
			balance = $3,
			installment = $4,
			lock = $5,
			closing = $6,
			status = $7
		WHERE account_id = $8
		RETURNING account_id, customer_id, credit, debit, balance, installment, lock, closing, status
	`, account.Credit, account.Debit, account.Balance, account.Installment, account.Lock, account.Closing, account.Status, account.AccountId).
		Scan(
			&updatedAccount.AccountId,
			&updatedAccount.CustomerId,
			&updatedAccount.Credit,
			&updatedAccount.Debit,
			&updatedAccount.Balance,
			&updatedAccount.Installment,
			&updatedAccount.Lock,
			&updatedAccount.Closing,
			&updatedAccount.Status,
		)

	if err != nil {
		return
	}

	// Insert transaction
	_, err = tx.Exec(ctx, `
		INSERT INTO transactions (
			transaction_id,
			account_id,
			operation_type,
			amount,
			installment,
			description,
			created_at) VALUES (
			gen_random_uuid(), $1, $2, $3, $4, $5, $6)
	`, account.AccountId, transaction.OperationType, transaction.Amount, transaction.Installment, transaction.Description, transaction.CreatedAt)
	if err != nil {
		return
	}
	if err = tx.Commit(ctx); err != nil {
		return
	}
	return
}
