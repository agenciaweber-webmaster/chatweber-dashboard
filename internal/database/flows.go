package database

import "fmt"

type Flow struct {
	Id        int
	CompanyID int
	Name      string
	Active    bool
}

var Flows *[]Flow

func ListFlows() {
	flows := []Flow{}
	query := fmt.Sprintf(`SELECT "id", "company_id", "name", "active" FROM "FlowBuilders"`)
	stmt, err := connect().Prepare(query)
	defer stmt.Close()
	if err != nil {
		fmt.Println(err)
	}
	rows, err := stmt.Query()
	for rows.Next() {
		var f Flow
		err = rows.Scan(&f.Id, &f.CompanyID, &f.Name, &f.Active)
		if err != nil {
			fmt.Println(err)
		}
		flows = append(flows, f)
	}
	Flows = &flows
}

func ListFlowsByCompany(companyID int) ([]Flow, error) {
	flows := []Flow{}
	query := fmt.Sprintf(`SELECT "id", "company_id", "name", "active" FROM "FlowBuilders" WHERE "company_id" = $1`)
	stmt, err := connect().Prepare(query)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	rows, err := stmt.Query(companyID)
	for rows.Next() {
		var f Flow
		err = rows.Scan(&f.Id, &f.CompanyID, &f.Name, &f.Active)
		if err != nil {
			return nil, err
		}
		flows = append(flows, f)
	}
	return flows, nil
}
