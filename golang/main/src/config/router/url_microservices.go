package router

import (
	"github.com/bindways/bw_microservice_share/bw_entity"
)

var (
	MicroserviceBank = bw_entity.BwMicroserviceData{
		NameMicroservice: "bw_microservice_bank",
		PortHttpNumber:   8070,
		PublicPath:       "/bank",
	}
)
