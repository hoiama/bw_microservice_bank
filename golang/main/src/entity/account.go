package entity

import (
	error2 "bw_microservice_bank/main/src/error"

	"github.com/google/uuid"
)

/**
 * Bank account of customer
 */
type Account struct {

	/**
	 * account bank id of customer
	 */
	AccountId uuid.UUID `bson:"account_id" json:"account_id"`

	/**
	 * id customer
	 */
	CustomerId uuid.UUID `bson:"customer_id" json:"customer_id"`

	/**
	 * cents credited into account.
	 */
	Credit uint `bson:"credit" json:"credit"`

	/**
	 * cents debited into account.
	 */
	Debit uint `bson:"debit" json:"debit"`

	/**
	 * cents available money, credit subtracted by debit.
	 */
	Balance uint `bson:"balance" json:"balance"`

	/**
	 * cents card installment into account that limit balance available.
	 */
	Installment uint `bson:"installment" json:"installment"`

	/**
	 * cents lock into account limiting balance available.
	 */
	Lock uint `bson:"lock" json:"lock"`
}

/**
 * Update account with debit transaction
 */
func (t *Account) SimulateDebit(amount uint) (err error) {
	if t.Balance == 0 {
		return error2.BwErrorNoMoney.Pt()
	}
	if amount > t.GetAvailableBalance() {
		return error2.BwErrorInsufficientMoney.Pt()
	}
	t.Debit += amount
	t.Balance -= amount
	return
}

/**
 * Update account with credit transaction
 */
func (t *Account) SimulateCredit(amount uint) (err error) {
	t.Credit += amount
	t.Balance += amount
	return
}

/**
 * Update lock account to cool money into account, avoiding customer withdraw this value.
 */
func (t *Account) SimulateLock(amount uint) (err error) {
	if t.Balance == 0 {
		return error2.BwErrorNoMoney.Pt()
	}
	if amount > t.GetAvailableBalance() {
		return error2.BwErrorInsufficientMoney.Pt()
	}
	t.Lock += amount
	return
}

/**
 * Get available balance considering lock value
 */
func (t *Account) GetAvailableBalance() uint {
	return t.Balance - t.Lock
}
