package controllers

import (
	"chatadmin/internal/database"
	"chatadmin/ui"

	"github.com/kataras/iris/v12"
)

//func ListCompanyFlows(ctx iris.Context) {
//	companyId, err := ctx.Params().GetInt("companyId")
//	if err != nil {
//		ctx.StopWithStatus(iris.StatusBadRequest)
//	}
//	flows, err := database.ListFlowsByCompany(companyId)
//	if err != nil {
//		fmt.Println(err)
//		ctx.StopWithStatus(iris.StatusInternalServerError)
//	}
//	fmt.Println(flows)
//}

func ListCompanyFlows(ctx iris.Context) {
	id, err := ctx.Params().GetInt("id")
	if err != nil {
		ctx.StopWithStatus(iris.StatusBadRequest)
	}
	flows, err := database.ListFlowsByCompany(id)
	if err != nil {
		ctx.StopWithStatus(iris.StatusInternalServerError)
	}
	ctx.RenderComponent(ui.CompanyFlows(flows))
}
