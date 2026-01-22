package dto

import "bw_microservice_bank/main/src/entity"

/**
 * Bank account with transactions
 */
type AccountTransactions struct {

	/**
	 * account bank of customer
	 */
	Account entity.Account `bson:"account" json:"account"`

	/**
	 * all account transactions
	 */
	Transactions []entity.Transaction `bson:"transactions" json:"transactions"`
}
