package entity

import (
	error2 "bw_microservice_bank/main/src/error"
	"time"

	"github.com/google/uuid"
)

/**
 * transaction data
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
	 * TODO: check limit amount bank accept in transactions
	 */
	Amount uint `bson:"amount" json:"amount"`

	/**
	 * quantity installment, fist element is current size of part and second is total size of installment [1,12].
	* TODO: can encapsulate in object
	*/
	Installment []uint `bson:"installment" json:"installment"`

	/**
	 * description about transaction max 50 char.
	 */
	Description string `bson:"description" json:"description"`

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
	if len(t.Installment) != 0 {
		return error2.BwErrorInstallmentProhibited.Pt()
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
	if len(t.Installment) != 0 {
		return error2.BwErrorInstallmentProhibited.Pt()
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
	if len(t.Installment) != 0 {
		return error2.BwErrorInstallmentProhibited.Pt()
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
	if len(t.Installment) != 0 {
		return error2.BwErrorInstallmentProhibited.Pt()
	}
	return t.ValidAmountAndAccountID()
}

/**
 * valid if is Installment, if is positive amount and if is valid id account
 */
func (t *Transaction) ValidInstallment() (err error) {
	if !t.OperationType.IsInstallment() {
		return error2.BwErrorOperationNeedBeInstallment.Pt()
	}
	if len(t.Installment) == 0 {
		return error2.BwErrorInstallmentMandatory.Pt()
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

/**
 * Define installments lile 1/12, it is first transaction of 12 total remains tranactions in future
 * Divide total amount to update transaction with new shared partial value of fist installments
 */
func (t *Transaction) DefineInstallment(currentInstallment, totalInstallment uint) (installmentRemainAmount uint) {
	t.Installment = []uint{currentInstallment, totalInstallment}
	installmentAmount := t.Amount / uint(totalInstallment)
	installmentRemain := totalInstallment - currentInstallment
	installmentRemainAmount = uint(installmentRemain) * installmentAmount
	t.Amount = installmentAmount
	return
}
