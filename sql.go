package main

import (
	"database/sql"
	_ "embed"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed schema.sql
var schema string
var db *sql.DB

func ConnectDB() {

	var err error
	db, err = sql.Open("sqlite3", "./app.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(schema)
	if err != nil {
		log.Printf("%q: %s\n", err, schema)
		return
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("Connected to DB")
}

func GetLightById(id int) *Light {
	var light *Light

	err := db.QueryRow("select * from Light where id = ?", id).Scan(&light)
	if err != nil {
		log.Fatal(err)
	}
	return light
}

func GetLightByName(name string) *Light {
	var light *Light

	err := db.QueryRow("select * from Light where name = ?", name).Scan(&light)
	if err != nil {
		log.Fatal(err)
	}
	return light
}

func GetAllLights() []*Light {
	var lights []*Light

	rows, err := db.Query("select * from Light")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var light *Light
		err = rows.Scan(&light)
		if err != nil {
			log.Fatal(err)
		}
		lights = append(lights, light)
	}

	err = rows.Err()
	if err != nil {
		log.Fatal(err)
	}

	return lights
}

func AddLight(name string, IP string, MAC string) {
	tx, err := db.Begin()
	if err != nil {
		log.Fatal(err)
	}
	stmt, err := tx.Prepare("insert into Light(name, IP, MAC) values(?, ?, ?)")
	if err != nil {
		log.Fatal(err)
	}
	defer stmt.Close()

	_, err = stmt.Exec(name, IP, MAC)
	if err != nil {
		log.Fatal(err)
	}
	err = tx.Commit()
	if err != nil {
		log.Fatal(err)
	}
}

func DeleteLight(light Light) {
	_, err := db.Exec("delete from Light where id = ?", light.ID)
	if err != nil {
		log.Fatal(err)
	}
}
