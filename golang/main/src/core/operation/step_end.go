package operation

import (
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
	error2 "bw_microservice_bank/main/src/error"
)

type EndStep struct {
	BaseStep
}

func (t *EndStep) Constructor() *EndStep {
	return t
}

func (t *EndStep) Do(transactionCreator dto.TransactionCreator, account entity.Account) (updatedAccount entity.Account, err error) {
	return updatedAccount, error2.BwErrorNotFoundOperation.Pt()
}
