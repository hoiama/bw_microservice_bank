package dto

import (
	"bw_microservice_bank/main/src/entity"
	error2 "bw_microservice_bank/main/src/error"

	"github.com/google/uuid"
)

/**
 * Creator DTO to create account of customer
 */
type AccountCreator struct {
	/**
	 * customer id owner account
	 */
	CustomerId uuid.UUID `bson:"customer_id" json:"customer_id"`

	/**
	 * day of month to close period, default is first day of month
	 */
	Closing uint8 `bson:"closing" json:"closing"`
}

/**
 * Create new account creator
 */
func NewAccountCreator(customerId uuid.UUID) AccountCreator {
	return AccountCreator{
		CustomerId: customerId,
		Closing:    1,
	}
}

/**
 * Validation account data inputed
 * TODO: valid duplicated customer_id in database
 */
func (t *AccountCreator) Valid() (err error) {
	//valid here data received in account creator like valid customer id
	if t.Closing < 1 && t.Closing > 28 {
		return error2.BwErrorClosingInvalid.Pt()
	}
	return
}

/**
 * Create account with data received in endpoint
 * TODO: Need create a unique account_id avoiding duplicate id in database
 * TODO: Need be pending after change to active in future version beta
 */
func (t *AccountCreator) ToAccount() entity.Account {
	return entity.Account{
		AccountId:  uuid.New(),
		CustomerId: t.CustomerId,
		Closing:    1,
		Status:     entity.Active,
	}
}
