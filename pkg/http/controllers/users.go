package controllers

import (
	"chatadmin/internal/database"
	"chatadmin/ui"

	"github.com/kataras/iris/v12"
)

func ListCompanyUsers(ctx iris.Context) {
	id, err := ctx.Params().GetInt("id")
	if err != nil {
		ctx.StopWithStatus(iris.StatusBadRequest)
	}
	users, err := database.ListUsersByCompany(id)
	if err != nil {
		ctx.StopWithStatus(iris.StatusInternalServerError)
	}
	ctx.RenderComponent(ui.CompanyUsers(users))
}
