package entity

import (
	error2 "bw_microservice_bank/main/src/error"
	"encoding/json"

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
	 * cents value representing committed installment into account that limit balance available.
	 * increment when you buy sharing value many times in future.
	 */
	Installment uint `bson:"installment" json:"installment"`

	/**
	 * cents lock into account limiting balance available.
	 */
	Lock uint `bson:"lock" json:"lock"`

	/**
	 * day of month to process pending payments of card 1-28, default is first day of month
	 * TODO: to implement in new version beta
	 */
	Closing uint8 `bson:"closing" json:"closing"`

	/**
	 * status account can be: ACTIVE, BLOCK, PENDENT
	 */
	Status AccountStatusEnum `bson:"status" json:"status"`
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
 * Get available balance considering lock value and instalments
 *  if you have 100 cents, and 20 cents is locked and 30 cents was used to installments, so you have 50 cents availables
 */
func (t *Account) GetAvailableBalance() uint {
	return (t.Balance - t.Lock) - t.Installment
}

/**
 * Increment installment amount remain to customer pay in future
 */
func (t *Account) InstallmentIncrement(installmentRemainAmount uint) {
	t.Installment += installmentRemainAmount
}

func (t Account) MarshalJSON() ([]byte, error) {
	type AccountShadow Account
	response := struct {
		AccountShadow
		AvailableAmount uint `json:"availableAmount"`
	}{
		AccountShadow:   (AccountShadow)(t),
		AvailableAmount: t.GetAvailableBalance(),
	}
	return json.Marshal(response)
}
