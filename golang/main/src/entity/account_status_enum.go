package entity

import error2 "bw_microservice_bank/main/src/error"

type AccountStatusEnum string

const (
	/*
	 * active account
	 */
	Active AccountStatusEnum = "ACTIVE"

	/**
	 * need resolve some request to turn active
	 */
	Pending AccountStatusEnum = "PENDING"

	/**
	 * account blocked with some problem
	 */
	Block AccountStatusEnum = "BLOCK"
)

/**
 * Check is it is active to use
 */
func (t *AccountStatusEnum) Valid() (err error) {
	if *t != Active {
		return error2.BwErrorAccountNeedBeActive.Pt()
	}
	return
}
