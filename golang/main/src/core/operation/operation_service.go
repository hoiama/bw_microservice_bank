package operation

import (
	"bw_microservice_bank/main/src/core/account"
	"bw_microservice_bank/main/src/dto"
	"bw_microservice_bank/main/src/entity"
	error2 "bw_microservice_bank/main/src/error"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"
)

type OperationService struct {
	accountServiceDep  *account.AccountService
	purchaseStepDep    *PurchaseStep
	creditStepDep      *CreditStep
	installmentStepDep *InstallmentStep
	withdrawStepDep    *WithdrawStep
	lockDep            *LockStep
	endStepDep         *EndStep
}

func (t *OperationService) Constructor(
	accountServiceDep *account.AccountService,
	purchaseStepDep *PurchaseStep,
	creditStepDep *CreditStep,
	installmentStepDep *InstallmentStep,
	withdrawStepDep *WithdrawStep,
	lockDep *LockStep,
	endStepDep *EndStep) *OperationService {

	t.accountServiceDep = accountServiceDep
	t.purchaseStepDep = purchaseStepDep
	t.creditStepDep = creditStepDep
	t.installmentStepDep = installmentStepDep
	t.withdrawStepDep = withdrawStepDep
	t.lockDep = lockDep
	t.endStepDep = endStepDep

	t.purchaseStepDep.
		SetNext(t.withdrawStepDep).
		SetNext(t.creditStepDep).
		SetNext(t.installmentStepDep).
		SetNext(t.lockDep).
		SetNext(t.endStepDep)
	return t
}

/**
 * operation transaction based in types, chain of responsibility pattern to select correct operation.
 * valid transactionCreator and valid account active
 */
func (t *OperationService) ExecuteTransaction(transactionCreator dto.TransactionCreator) (accountUpdated entity.Account, err error) {
	if err = transactionCreator.Valid(); err != nil {
		return
	}
	accountRecovery, err := t.accountServiceDep.GetAccountForUpdate(transactionCreator.AccountId)
	if errors.Is(err, pgx.ErrNoRows) {
		return accountUpdated, error2.BwErrorAccountNotExist.Pt()
	}
	if err != nil {
		return
	}
	if err = accountRecovery.Status.Valid(); err != nil {
		return
	}
	accountUpdated, err = t.purchaseStepDep.Do(transactionCreator, accountRecovery)
	if err != nil {
		log.Err(err).Str("AccountId", transactionCreator.AccountId.String()).Msg("Error to operation transaction")
	}
	return
}
