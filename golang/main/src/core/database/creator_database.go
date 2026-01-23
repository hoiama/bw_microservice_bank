package account

import (
	"bw_microservice_bank/main/src/config/database"
	"context"
	"fmt"

	"github.com/bindways/bw_microservice_share/bw_helper/bw_error_helper"
)

type BwCreatorDatabase struct {
}

func (t *BwCreatorDatabase) Constructor() *BwCreatorDatabase {
	return t
}

/**
 * initialize tables in database
 */
func (t *BwCreatorDatabase) CreateData() {
	t.createAccountTable()
	t.createTransactionsTable()
	fmt.Println("Table all ready!")
}

/**
 * initialize account table in database
 */
func (t *BwCreatorDatabase) createAccountTable() {
	db := database.ConnectDatabase()
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS accounts (
			account_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id UUID,
			balance BIGINT NOT NULL,
			credit BIGINT NOT NULL,
			debit BIGINT NOT NULL,
			installment BIGINT NOT NULL,
			closing SMALLINT NOT NULL,
			status VARCHAR(20) NOT NULL,
			lock BIGINT NOT NULL
		);`

	if _, err := db.Exec(context.Background(), createTableQuery); err != nil {
		bw_error_helper.CheckPanic(err)
	}
	fmt.Println("✅ Table Account ready!")
}

/**
 * initialize operation type of transaction
 * depreciated
 */
func (t *BwCreatorDatabase) createOperationTypeTable() {
	db := database.ConnectDatabase()
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS operations_types (
		    operation_type_id SMALLINT PRIMARY KEY,
			operation_type VARCHAR(50) PRIMARY KEY,
			description VARCHAR(50) NOT NULL
		);`

	if _, err := db.Exec(context.Background(), createTableQuery); err != nil {
		bw_error_helper.CheckPanic(err)
	}
	fmt.Println("✅ Table OperationType ready!")
}

/**
 * initialize transactions table in database
 */
func (t *BwCreatorDatabase) createTransactionsTable() {
	db := database.ConnectDatabase()
	createTableQuery := `
		CREATE TABLE IF NOT EXISTS transactions (
			transaction_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			account_id UUID NOT NULL,
			operation_type VARCHAR(50) NOT NULL,
		    amount BIGINT NOT NULL,
			installment SMALLINT[],
			description VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT NOW(),
			CONSTRAINT fk_account FOREIGN KEY (account_id)
				REFERENCES accounts(account_id)
				ON DELETE CASCADE
		);`

	if _, err := db.Exec(context.Background(), createTableQuery); err != nil {
		bw_error_helper.CheckPanic(err)
	}
	fmt.Println("✅ Table Transactions ready!")
}
