package tester

import (
	"bw_microservice_bank/main/src/entity"

	"github.com/bindways/bw_microservice_share/bw_helper/bw_error_helper"
	"github.com/google/uuid"
)

func GetCustomerId0() uuid.UUID {
	customerId, err := uuid.Parse("04321446-3a57-4861-be84-93692de75c69")
	bw_error_helper.CheckPanic(err)
	return customerId
}

func GetAccountId0() uuid.UUID {
	customerId, err := uuid.Parse("04321446-3a57-4861-be84-93692de75c69")
	bw_error_helper.CheckPanic(err)
	return customerId
}

func GetAccount0() entity.Account {
	return entity.Account{
		AccountId:  GetAccountId0(),
		CustomerId: GetCustomerId0(),
		Credit:     0,
		Debit:      0,
		Balance:    0,
		Lock:       0,
	}
}
