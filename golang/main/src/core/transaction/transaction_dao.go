package transaction

import (
	"bw_microservice_bank/main/src/config/database"
	"bw_microservice_bank/main/src/entity"
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

type BwTransactionDao struct {
}

func (t *BwTransactionDao) Constructor() *BwTransactionDao {
	return t
}

/**
 * Delete transaction by id transaction
 */
func (t *BwTransactionDao) DeleteTransactionById(transactionId uuid.UUID) (err error) {
	_, err = database.
		ConnectDatabase().
		Exec(context.Background(),
			"DELETE FROM transactions WHERE transaction_id = $1",
			transactionId,
		)
	if err != nil {
		log.Logger.Err(err).
			Str("TransactionId", transactionId.String()).
			Msg("Error deleting transaction")
	}
	return
}

/**
 * Get all transactions of account id
 */
func (t *BwTransactionDao) GetTransactionsByAccountId(accountId uuid.UUID) (txs []entity.Transaction, err error) {
	ctx := context.Background()

	rows, err := database.ConnectDatabase().Query(ctx, `
		SELECT transaction_id, account_id, operation_type, amount, installment, description, created_at
		FROM transactions
		WHERE account_id = $1
		ORDER BY created_at DESC
	`, accountId)
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var tx entity.Transaction
		err = rows.Scan(
			&tx.TransactionId,
			&tx.AccountId,
			&tx.OperationType,
			&tx.Amount,
			&tx.Installment,
			&tx.Description,
			&tx.CreatedAt,
		)
		if err != nil {
			return
		}
		txs = append(txs, tx)
	}
	return
}
