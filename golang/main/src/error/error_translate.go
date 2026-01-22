package error

import (
	"github.com/bindways/bw_microservice_share/bw_enum"
	"github.com/bindways/bw_microservice_share/bw_error"
)

var (
	BwErrorWithDocumentNumber = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "document number has is invalid",
			bw_enum.BwPtEnum: "número de documento inválido",
		},
	}
	BwErrorNoMoney = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "you don't have money",
			bw_enum.BwPtEnum: "você não tem saldo",
		},
	}
	BwErrorInsufficientMoney = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "you don't have enough money",
			bw_enum.BwPtEnum: "você não tem saldo suficiente",
		},
	}
	BwErrorAmountNeedBeNegative = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "debit amount need be negative",
			bw_enum.BwPtEnum: "quantia de débito precisa ser negativa",
		},
	}
	BwErrorAmountNeedBePositive = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "amount need be positive",
			bw_enum.BwPtEnum: "quantia precisa ser positiva",
		},
	}
	BwErrorOperationNeedBeCredit = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "operation need be credit",
			bw_enum.BwPtEnum: "operação deveria ser crédito",
		},
	}
	BwErrorOperationNeedBeLock = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "operation need be lock",
			bw_enum.BwPtEnum: "operação deveria ser lock",
		},
	}
	BwErrorOperationNeedBeWithdraw = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "operation need be Withdraw",
			bw_enum.BwPtEnum: "operação deveria ser saque",
		},
	}
	BwErrorOperationNeedBePurchase = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "operation need be purchase",
			bw_enum.BwPtEnum: "operação deveria ser purchase",
		},
	}
	BwErrorAccountInvalid = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "acount id invalid",
			bw_enum.BwPtEnum: "id da conta invalido",
		},
	}
	BwErrorAccountNotExist = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "this account does not exist",
			bw_enum.BwPtEnum: "esta conta não existe",
		},
	}
	BwErrorNotFoundOperation = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "not found a valid operation",
			bw_enum.BwPtEnum: "não encontrou uma operação valida",
		},
	}
)
