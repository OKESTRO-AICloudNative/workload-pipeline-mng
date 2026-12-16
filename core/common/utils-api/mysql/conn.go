package db

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

var (
	DB_Conn      *sql.DB = nil
	DB_ConnError error   = nil
)

func check(e error) {
	if e != nil {
		panic(e.Error())
	}
}

func Get_DBConnector() *sql.DB {

	if DB_Conn == nil {
		DB_Conn, DB_ConnError = sql.Open("mysql", DB_CONNECTION)
		check(DB_ConnError)
	}

	return DB_Conn
}
