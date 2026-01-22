package a_test

import (
	"bw_microservice_bank/main/src/config/di"
	"bw_microservice_bank/main/src/core/account"
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/tester"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBwAccountService_CreateAccountToCustomer(t1 *testing.T) {

	type args struct {
		accountCreator dto.AccountCreator
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "ShouldValidAccount",
			args: struct{ accountCreator dto.AccountCreator }{
				dto.NewAccountCreator(tester.GetCustomerId0()),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t1.Run(tt.name, func(t1 *testing.T) {
			err := di.CreateContainer().Invoke(
				func(accountService *account.AccountService) {
					account, err := accountService.CreateAccount(tt.args.accountCreator)
					if (err != nil) != tt.wantErr {
						t1.Errorf("InsertAccount() error = %v, wantErr %v", err, tt.wantErr)
					}
					assert.NotNil(t1, account.AccountId)
					assert.EqualValues(t1, 0, account.Balance)
					assert.EqualValues(t1, 0, account.Debit)
					assert.EqualValues(t1, 0, account.Credit)
					assert.EqualValues(t1, 0, account.Lock)
					err = accountService.DeleteAccountById(account.AccountId)
					assert.Nil(t1, err)
				},
			)
			assert.Nil(t1, err)
		})
	}
}
