package http

import (
	"chatadmin/internal/database"
	"chatadmin/pkg/http/controllers"
	"chatadmin/ui"

	"github.com/kataras/iris/v12"
)

func StartServer(port string) {
	sv := iris.Default()
	router(sv)
	sv.Listen(":" + port)
}

func router(sv *iris.Application) {
	sv.Use(updater)

	sv.Get("/", func(ctx iris.Context) {

		stats, err := database.GetStats(*database.Companies)
		if err != nil {
			ctx.StopWithStatus(iris.StatusInternalServerError)
		}
		ctx.RenderComponent(ui.Index(*database.Companies, stats))
	})

	companies := sv.Party("/companies")
	{
		companies.Get("/", controllers.ListCompanies)
		companies.Get("/{companyId:int}", controllers.ListCompanyById)
	}

	components := sv.Party("/components")
	{
		components.Get("/companies", func(ctx iris.Context) {
			database.ListCompanies("")
			ctx.RenderComponent(ui.CompaniesTable(*database.Companies))
		})
		components.Get("/companies-active", func(ctx iris.Context) {
			database.ListCompanies("active")
			ctx.RenderComponent(ui.CompaniesTable(*database.Companies))
		})
		components.Get("/companies-inactive", func(ctx iris.Context) {
			database.ListCompanies("inactive")
			ctx.RenderComponent(ui.CompaniesTable(*database.Companies))
		})
		components.Get("/companies-expiring", func(ctx iris.Context) {
			database.ListCompanies("expiring")
			ctx.RenderComponent(ui.CompaniesTable(*database.Companies))
		})

		components.Get("/companies/{id:int}/connections", controllers.ListCompanyConnections)
		components.Get("/companies/{id:int}/flows", controllers.ListCompanyFlows)
		components.Get("/companies/{id:int}/users", controllers.ListCompanyUsers)
	}
}

func updater(ctx iris.Context) {
	database.UpdateData()
	ctx.Next()
}
