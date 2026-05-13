package controllers

import (
	"chatadmin/internal/database"
	"chatadmin/ui"
	"fmt"

	"github.com/kataras/iris/v12"
)

func ListCompanies(ctx iris.Context) {
	database.ListCompanies("")
}

func ListCompanyById(ctx iris.Context) {
	companyId, err := ctx.Params().GetInt("companyId")
	if err != nil {
		ctx.StopWithStatus(iris.StatusBadRequest)
	}
	company, err := database.ListCompanyById(companyId)
	if err != nil {
		fmt.Println(err)
		ctx.StopWithStatus(iris.StatusInternalServerError)
	}
	//connections, err := database.ListConnectionsByCompany(companyId)
	//if err != nil {
	//	fmt.Println(err)
	//	ctx.StopWithStatus(iris.StatusInternalServerError)
	//}
	//company.Connections = connections
	ctx.RenderComponent(ui.Company(company))
}

func ListCompaniesByStatus(ctx iris.Context) {

}
