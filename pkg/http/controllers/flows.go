package controllers

import (
	"chatadmin/internal/database"
	"fmt"

	"github.com/kataras/iris/v12"
)

func ListCompanyFlows(ctx iris.Context) {
	companyId, err := ctx.Params().GetInt("companyId")
	if err != nil {
		ctx.StopWithStatus(iris.StatusBadRequest)
	}
	flows, err := database.ListFlowsByCompany(companyId)
	if err != nil {
		fmt.Println(err)
		ctx.StopWithStatus(iris.StatusInternalServerError)
	}
	fmt.Println(flows)
}
