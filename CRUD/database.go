package CRUD

import (
	"PreProyecto2/utilidadedaes"
	"database/sql"
	"errors"
	"fmt"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"os"
)

func conect_database() (dbb *sql.DB, b error) {
	fmt.Println("Empieza pesadilla DB")
	if _, err := os.Stat(utilidadedaes.Database_file); err == nil {

	} else if errors.Is(err, os.ErrNotExist) {
		os.Create("/.database.db")
		log.Println("base de datos creada")
	} else {

		return nil, err
	}

	db, err := sql.Open("sqlite3", "./database.db")
	if err != nil {
		return nil, err
	}
	return db, nil
}
