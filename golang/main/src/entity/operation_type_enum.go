package entity

import "github.com/bindways/bw_microservice_share/bw_helper/bw_enum_helper"

type OperationTypeEnum string

const (
	/*
	 * normal purchase type
	 */
	Purchase OperationTypeEnum = "PURCHASE"

	/**
	 * purchase with installments type
	 */
	Installment OperationTypeEnum = "INSTALLMENT"

	/**
	 * withdrawal type
	 */
	Withdraw OperationTypeEnum = "WITHDRAW"

	/**
	 * credit with Voucher
	 */
	Credit OperationTypeEnum = "CREDIT"

	/**
	 * lock value into account
	 */
	Lock OperationTypeEnum = "LOCK"
)

/**
 * Check if transaction is lock
 */
func (t *OperationTypeEnum) IsLock() bool {
	return *t == Lock
}

/**
 * Check if transaction is purchase
 */
func (t *OperationTypeEnum) IsPurchase() bool {
	return *t == Purchase
}

/**
 * Check if transaction is installment
 */
func (t *OperationTypeEnum) IsInstallment() bool {
	return *t == Installment
}

/**
 * Check if transaction is withdrawal
 */
func (t *OperationTypeEnum) IsWithdrawal() bool {
	return *t == Withdraw
}

/**
 * Check if transaction is credit
 */
func (t *OperationTypeEnum) IsCredit() bool {
	return *t == Credit
}

func (t *OperationTypeEnum) ToEnum(keyQueueName string) (value OperationTypeEnum, err error) {
	value, err = bw_enum_helper.ToEnum[OperationTypeEnum](keyQueueName,
		Purchase, Installment, Withdraw, Credit, Lock)
	return
}

// Valid if there are error
func (t *OperationTypeEnum) Valid(keyQueueName string) (err error) {
	_, err = t.ToEnum(keyQueueName)
	return
}

func (t *OperationTypeEnum) ValidSelf() error {
	return t.Valid(t.ToString())
}

func (t OperationTypeEnum) ToString() string {
	return string(t)
}
