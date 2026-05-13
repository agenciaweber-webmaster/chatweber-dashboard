package database

import (
	"fmt"
	"time"
)

type Company struct {
	Id          int
	Name        string
	Email       string
	Creation    time.Time
	Expiration  time.Time
	PlanID      int
	Active      bool
	Document    string
	Status      string // ajustar para criar status de expirando, expirado
	Connections []Connection
	Flows       []Flow
	Users       []User
}

var Companies *[]Company

func ListCompanies(status string) {
	companies := []Company{}
	var query string
	//switch status {
	//case "active":
	//	query = fmt.Sprintf(`SELECT "id", "name", "createdAt", "dueDate", "planId", "status", "document" FROM "Companies" WHERE "status" = true ORDER BY name ASC`)
	//case "inactive":
	//	query = fmt.Sprintf(`SELECT "id", "name", "createdAt", "dueDate", "planId", "status", "document" FROM "Companies" WHERE "status" = false ORDER BY name ASC`)
	//default:
	//	query = fmt.Sprintf(`SELECT "id", "name", "createdAt", "dueDate", "planId", "status", "document" FROM "Companies" ORDER BY name ASC`)
	//}
	query = fmt.Sprintf(`SELECT "id", "name", "createdAt", "dueDate", "planId", "status", "document" FROM "Companies" ORDER BY name ASC`)
	stmt, err := connect().Prepare(query)
	if err != nil {
		fmt.Println(err)
	}
	rows, err := stmt.Query()
	for rows.Next() {
		var c Company
		err = rows.Scan(&c.Id, &c.Name, &c.Creation, &c.Expiration, &c.PlanID, &c.Active, &c.Document)
		if err != nil {
			fmt.Println(err)
		}
		c.GetConnections(*Connections)
		c.GetUsers(*Users)
		c.GetFlows(*Flows)
		companies = append(companies, c)

		if c.Active {
			if time.Until(c.Expiration).Hours()*24 <= 15 {
				c.Status = "expiring"
			} else {
				c.Status = "active"
			}
		} else {
			c.Status = "inactive"
		}

		fmt.Println(c.Name, c.Status)
	}

	Companies = &companies
}

func ListCompanyById(companyId int) (Company, error) {
	query := fmt.Sprintf(`SELECT "id", "name", "createdAt", "dueDate", "planId", "status", "document" FROM "Companies" WHERE "id" = $1 ORDER BY id ASC`)
	stmt, err := connect().Prepare(query)
	company := Company{}
	if err != nil {
		return company, err
	}
	err = stmt.QueryRow(companyId).Scan(&company.Id, &company.Name, &company.Creation, &company.Expiration, &company.PlanID, &company.Active, &company.Document)
	if err != nil {
		return company, err
	}
	return company, nil
}

func (c *Company) GetConnections(connectionsList []Connection) {
	for _, connection := range connectionsList {
		if connection.CompanyID == c.Id {
			c.Connections = append(c.Connections, connection)
		}
	}
}

func (c *Company) GetUsers(userList []User) {
	for _, user := range userList {
		if user.CompanyID == c.Id {
			c.Users = append(c.Users, user)
		}
	}
}

func (c *Company) GetFlows(flowList []Flow) {
	for _, flow := range flowList {
		if flow.CompanyID == c.Id {
			c.Flows = append(c.Flows, flow)
		}
	}
}
