package operation

import (
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
)

type TransactionHandler interface {
	Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error)
	SetNext(TransactionHandler) TransactionHandler
}
