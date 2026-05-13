package database

import "fmt"

type Plan struct {
	Id   int
	Name string
}

func listPlans() []Plan {
	var plansList []Plan
	query := fmt.Sprintf(`SELECT "id", "name" FROM public."Plans"`)
	stmt, err := db.Prepare(query)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	rows, err := stmt.Query()
	if err != nil {
		fmt.Println(err)
		return nil
	}
	for rows.Next() {
		var p Plan
		rows.Scan(&p.Id, &p.Name)
		plansList = append(plansList, p)
	}
	return plansList
}
