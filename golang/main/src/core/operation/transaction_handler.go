package operation

import (
	"bw_microservice_bank/main/src/entity"
)

type TransactionHandler interface {
	Do(transaction entity.Transaction, account entity.Account) (updatedAccount entity.Account, err error)
	SetNext(TransactionHandler) TransactionHandler
}
