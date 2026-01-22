package transaction

import (
	"bw_microservice_bank/main/src/entity"

	"github.com/google/uuid"
)

type TransactionService struct {
	transactionDaoDep *BwTransactionDao
}

func (t *TransactionService) Constructor(transactionDaoDep *BwTransactionDao) *TransactionService {
	t.transactionDaoDep = transactionDaoDep
	return t
}

/**
 * delete transaction by id
 */
func (t *TransactionService) DeleteTransactionById(transactionID uuid.UUID) (err error) {
	return t.transactionDaoDep.DeleteTransactionById(transactionID)
}

/**
 * Get all transactions of account id
 */
func (t *TransactionService) GetTransactionsByAccountId(accountId uuid.UUID) (txs []entity.Transaction, err error) {
	return t.transactionDaoDep.GetTransactionsByAccountId(accountId)
}
