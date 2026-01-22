package dto

import (
	"bw_microservice_bank/main/src/entity"

	"github.com/google/uuid"
)

/**
 * Creator DTO to create account of customer
 */
type AccountCreator struct {
	CustomerId uuid.UUID `bson:"customer_id" json:"customer_id"`
}

/**
 * Create new account creator
 */
func NewAccountCreator(customerId uuid.UUID) AccountCreator {
	return AccountCreator{
		CustomerId: customerId,
	}
}

/**
 * Validation account data inputed
 * TODO: valid duplicated customer_id in database
 */
func (t *AccountCreator) Valid() (err error) {
	//valid here data received in account creator
	return
}

/**
 * Create account with data received in endpoint
 * TODO: Need create a unique account_id avoiding duplicate id in database
 */
func (t *AccountCreator) ToAccount() entity.Account {
	return entity.Account{
		AccountId:   uuid.New(),
		CustomerId:  t.CustomerId,
		Credit:      0,
		Debit:       0,
		Balance:     0,
		Installment: 0,
		Lock:        0,
	}
}
