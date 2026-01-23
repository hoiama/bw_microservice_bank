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
	BwErrorInstallmentInvalid = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "installment invalid need be 0-12",
			bw_enum.BwPtEnum: "número de parcelas invalido, precisa ser de 0 a 12",
		},
	}
	BwErrorInstallmentProhibited = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "installment can't be defined at this operation",
			bw_enum.BwPtEnum: "parcelas não são permitidas nesta operação",
		},
	}
	BwErrorInstallmentMandatory = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "installment need be defined at this operation",
			bw_enum.BwPtEnum: "parcelas obrigatórias nesta operação",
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
	BwErrorOperationNeedBeInstallment = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "operation need be Installment",
			bw_enum.BwPtEnum: "operação deveria ser Installment",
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
	BwErrorAccountNeedBeActive = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "account need be active",
			bw_enum.BwPtEnum: "a conta precisa estar ativa",
		},
	}
	BwErrorClosingInvalid = bw_error.BwErrorLanguage{
		map[bw_enum.BwLanguageEnum]string{
			bw_enum.BwEnEnum: "invalid closing day, define 1-28 day",
			bw_enum.BwPtEnum: "dia de fechamento invalido, defina um dia entre 1 e 28",
		},
	}
)
