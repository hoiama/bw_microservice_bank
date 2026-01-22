package entity

import (
	error2 "bw_microservice_bank/main/src/error"
	"time"

	"github.com/google/uuid"
)

/**
 * Transaction data
 */
type Transaction struct {

	/**
	 * id transaction
	 */
	TransactionId uuid.UUID `bson:"transaction_id" json:"transaction_id"`

	/**
	 * id customer owner account
	 */
	AccountId uuid.UUID `bson:"account_id" json:"account_id"`

	/**
	 * Operation type id of transaction
	 */
	OperationType OperationTypeEnum `bson:"operation_type" json:"operation_type"`

	/**
	 * cents transaction representing in cents unit
	 */
	Amount uint `bson:"amount" json:"amount"`

	/**
	 * date that transaction was updated
	 */
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

/**
 * valid if is credit, if is positive amount and if is valid id account
 */
func (t *Transaction) ValidCredit() (err error) {
	if !t.OperationType.IsCredit() {
		return error2.BwErrorOperationNeedBeCredit.Pt()
	}
	return t.ValidAmountAndAccountID()
}

/**
 * valid if is withdraw, if is positive amount and if is valid id account
 */
func (t *Transaction) ValidWithdraw() (err error) {
	if !t.OperationType.IsWithdrawal() {
		return error2.BwErrorOperationNeedBeWithdraw.Pt()
	}
	return t.ValidAmountAndAccountID()
}

/**
 * valid if is purchase, if is positive amount and if is valid id account
 */
func (t *Transaction) ValidPurchase() (err error) {
	if !t.OperationType.IsPurchase() {
		return error2.BwErrorOperationNeedBeCredit.Pt()
	}
	return t.ValidAmountAndAccountID()
}

/**
 * valid if is lock, if is positive amount and if is valid id account
 */
func (t *Transaction) ValidLock() (err error) {
	if !t.OperationType.IsLock() {
		return error2.BwErrorOperationNeedBeLock.Pt()
	}
	return t.ValidAmountAndAccountID()
}

/**
 *  is positive amount and if is valid id account
 */
func (t *Transaction) ValidAmountAndAccountID() (err error) {
	if t.Amount <= 0 {
		return error2.BwErrorAmountNeedBePositive.Pt()
	}
	if t.AccountId == uuid.Nil {
		return error2.BwErrorAccountInvalid.Pt()
	}
	return
}
