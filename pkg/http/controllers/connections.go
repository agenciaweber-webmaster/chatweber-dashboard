package controllers

import (
	"chatadmin/internal/database"
	"chatadmin/ui"

	"github.com/kataras/iris/v12"
)

func ListCompanyConnections(ctx iris.Context) {
	id, err := ctx.Params().GetInt("id")
	if err != nil {
		ctx.StopWithStatus(iris.StatusBadRequest)
	}
	connections, err := database.ListConnectionsByCompany(id)
	if err != nil {
		ctx.StopWithStatus(iris.StatusInternalServerError)
	}
	ctx.RenderComponent(ui.CompanyConnections(connections))
}
