package database

import "fmt"

type User struct {
	Id        int
	Name      string
	Email     string
	Profile   string
	Super     bool
	IsActive  bool
	CompanyID int
}

var Users = &[]User{}

func ListUsers() {
	users := []User{}
	query := fmt.Sprintf(`SELECT "id", "name", "email", "profile", "super", "isActive", "companyId" FROM public."Users" ORDER BY name ASC`)
	stmt, err := db.Prepare(query)
	if err != nil {
		fmt.Println(err)
	}
	defer stmt.Close()
	rows, err := stmt.Query()
	if err != nil {
		fmt.Println(err)
	}
	for rows.Next() {
		var user User
		rows.Scan(&user.Id, &user.Name, &user.Email, &user.Profile, &user.Super, &user.IsActive, &user.CompanyID)
		users = append(users, user)
	}
	Users = &users
}

func ListUsersByCompany(companyId int) ([]User, error) {
	users := []User{}
	query := fmt.Sprintf(`SELECT "id", "name", "email", "profile", "super", "isActive", "companyId" FROM public."Users" WHERE "companyId" = $1 ORDER BY name DESC`)
	stmt, err := db.Prepare(query)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()
	rows, err := stmt.Query(companyId)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		user := User{}
		rows.Scan(&user.Id, &user.Name, &user.Email, &user.Profile, &user.Super, &user.IsActive, &user.CompanyID)
		users = append(users, user)
	}
	return users, nil
}
