package main

import (
	"bw_microservice_bank/main/src/api"
	"bw_microservice_bank/main/src/config/database"
	"bw_microservice_bank/main/src/config/di"
	"bw_microservice_bank/main/src/config/remote"
	"bw_microservice_bank/main/src/config/router"
	account2 "bw_microservice_bank/main/src/core/database"

	"github.com/bindways/bw_microservice_share/bw_environment"
	"github.com/bindways/bw_microservice_share/bw_helper/bw_error_helper"
	"github.com/bindways/bw_microservice_share/bw_server"
	"github.com/gin-gonic/gin"
)

func main() {
	bw_environment.NewBwEnvironmentFlag().DeployFlag().HostFlag().RefactorFlag().Execute()
	remote.ConfigureFromRemoteServer()
	database.ConnectDatabase()
	container := di.CreateContainer()

	err := container.Invoke(
		func(
			engine *gin.Engine,
			accountController *api.BwAccountController,
			transactionController *api.BwTransactionController,
			accountTransactionController *api.BwAccountTransactionController,
			databaseInit *account2.BwCreatorDatabase,
			populateDatabase *account2.BwPopulateDatabase,
		) {
			databaseInit.CreateData()
			accountController.Controller(engine)
			transactionController.Controller(engine)
			accountTransactionController.Controller(engine)
			bw_server.BwMicroservicePrintServer(&router.MicroserviceBank)
			bw_error_helper.CheckPanic(
				engine.Run(router.MicroserviceBank.GetPortHttp()),
			)
		})
	bw_error_helper.CheckPanic(err)
}
