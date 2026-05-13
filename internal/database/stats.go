package database

import "fmt"

type Stats struct {
	Actives           int
	Inactives         int
	Expiring          int
	ConnectionsOnline int
	TotalCompanies    int
}

func GetStats(companies []Company) (Stats, error) {
	stats := Stats{}
	query := fmt.Sprintf(`SELECT
		COUNT(*) FILTER (WHERE "status" = true) AS active,
		COUNT(*) FILTER (WHERE "status" = false) AS inactive,
		COUNT(*) FILTER (
			WHERE "status" = true
			  AND "dueDate" IS NOT NULL
			  AND "dueDate" >= NOW()
			  AND "dueDate" <= NOW() + INTERVAL '15 days'
		) AS expiring
		FROM public."Companies";`)
	stmt, err := db.Prepare(query)
	if err != nil {
		fmt.Println(err)
		return stats, err
	}
	defer stmt.Close()
	err = stmt.QueryRow().Scan(&stats.Actives, &stats.Inactives, &stats.Expiring)
	for _, connection := range *Connections {
		if connection.Status == "CONNECTED" {
			stats.ConnectionsOnline++
		}
	}
	for _, company := range *Companies {
		if company.Status == "expiring" {
			stats.Expiring++
		}
	}
	stats.TotalCompanies = len(companies)
	return stats, nil
}
