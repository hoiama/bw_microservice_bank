package avar

import "github.com/bindways/bw_microservice_share/bw_entity"

var BwMicroserviceBank = bw_entity.BwMicroserviceData{
	NameMicroservice: "bw_microservice_oauth2",
	PortHttpNumber:   8080,
	PublicPath:       "/bank",
}
