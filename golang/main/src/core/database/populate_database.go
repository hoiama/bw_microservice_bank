package account

import (
	"bw_microservice_bank/main/src/config/database"
	"context"
	"fmt"

	"github.com/bindways/bw_microservice_share/bw_helper/bw_error_helper"
)

type BwPopulateDatabase struct {
}

func (t *BwPopulateDatabase) Constructor() *BwPopulateDatabase {
	return t
}

/**
 * populate initial data into tables
 */
func (t *BwPopulateDatabase) PopulateData() {
	t.PopulateOperationTypeTable()
}

/**
 * populate basic data in operation type table
 */
func (t *BwPopulateDatabase) PopulateOperationTypeTable() {
	db := database.ConnectDatabase()
	query := `
		INSERT INTO operations_types (operation_type_id, description)
		VALUES 
			(1, 'Normal Purchase'),
			(2, 'Purchase with installments'),
			(3, 'Withdrawal'),
			(4, 'Credit Voucher')
		ON CONFLICT (operation_type_id) DO NOTHING;
	`

	if _, err := db.Exec(context.Background(), query); err != nil {
		bw_error_helper.CheckPanic(err)
	}
	fmt.Println("✅ Table 'OperationTypes' populated successfully!")
}
