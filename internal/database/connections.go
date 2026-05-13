package database

import "fmt"

type Connection struct {
	Id        int
	Name      string
	Number    string
	Status    string
	CreatedAt string
	UpdatedAt string
	IsDefault bool
	FlowID    int
	CompanyID int
}

var Connections *[]Connection

func ListConnections() {
	connections := []Connection{}
	query := fmt.Sprintf(`SELECT "id", "name", "number", "status", "createdAt", "updatedAt", "isDefault", "flowId", "companyId" FROM public."Whatsapps" ORDER BY id ASC`)
	stmt, err := connect().Prepare(query)
	if err != nil {
		fmt.Println(err)
	}
	defer stmt.Close()
	rows, err := stmt.Query()
	if err != nil {
		fmt.Println(err)
	}
	for rows.Next() {
		var connection Connection
		rows.Scan(&connection.Id, &connection.Name, &connection.Number, &connection.Status, &connection.CreatedAt, &connection.UpdatedAt, &connection.IsDefault, &connection.FlowID, &connection.CompanyID)
		connections = append(connections, connection)
	}
	Connections = &connections
}

//func ListConnectionsByCompany(companyId int) ([]Connection, error) {
//	connections := []Connection{}
//	query := fmt.Sprintf(`SELECT "id", "name", "number", "status", "createdAt", "updatedAt", "isDefault", "flowId" FROM public."Whatsapps" WHERE "companyId" = $1 ORDER BY id ASC`)
//	stmt, err := connect().Prepare(query)
//	if err != nil {
//		return nil, err
//	}
//	defer stmt.Close()
//	rows, err := stmt.Query(companyId)
//	if err != nil {
//		return nil, err
//	}
//	for rows.Next() {
//		connection := Connection{}
//		rows.Scan(&connection.Id, &connection.Name, &connection.Number, &connection.Status, &connection.CreatedAt, &connection.UpdatedAt, &connection.IsDefault, &connection.FlowID)
//		connections = append(connections, connection)
//	}
//	return connections, nil
//}
