package remote

import (
	"bw_microservice_bank/main/src/config/database"

	"github.com/bindways/bw_microservice_share/bw_environment"
)

func ConfigureFromRemoteServer() {
	if bw_environment.BwDeployEnvironment.IsProd() {
		database.BwMicroserviceBankDatabaseUrl = "postgres://admin:admin@postgres:5432/admin?sslmode=disable"
	}
}
