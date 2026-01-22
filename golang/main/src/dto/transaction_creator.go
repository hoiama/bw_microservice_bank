package dto

import (
	"bw_microservice_bank/main/src/entity"
	error2 "bw_microservice_bank/main/src/error"
	"time"

	"github.com/google/uuid"
)

/**
 * Transaction data
 */
type TransactionCreator struct {

	/**
	 * id customer owner account
	 */
	AccountId uuid.UUID `bson:"account_id" json:"account_id"`

	/**
	 * Operation type id of transaction
	 */
	OperationType entity.OperationTypeEnum `bson:"operation_type" json:"operation_type"`

	/**
	 * value transaction representing in cents unit
	 */
	Amount uint `bson:"amount" json:"amount"`
}

func NewTransactionCreator(accountID uuid.UUID, operationType entity.OperationTypeEnum, amount uint) TransactionCreator {
	return TransactionCreator{
		AccountId:     accountID,
		OperationType: operationType,
		Amount:        amount,
	}
}

/**
 * valid if amoint is positive and valid operation type
 */
func (t *TransactionCreator) Valid() (err error) {
	if err = t.OperationType.ValidSelf(); err != nil {
		return
	}
	if t.Amount <= 0 {
		return error2.BwErrorAmountNeedBePositive.Pt()
	}
	return
}

/**
 * convert transaction creator DTO to transaction
 */
func (t *TransactionCreator) ToTransaction() entity.Transaction {
	return entity.Transaction{
		TransactionId: uuid.New(),
		AccountId:     t.AccountId,
		OperationType: t.OperationType,
		Amount:        t.Amount,
		CreatedAt:     time.Now(),
	}
}
