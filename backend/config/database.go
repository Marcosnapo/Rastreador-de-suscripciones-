package config

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

var DB *pgx.Conn

func ConnectDB() error {
	var err error
	connStr := "postgres://myuser:mypassword@db:5432/mydatabase"

	DB, err = pgx.Connect(context.Background(), connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		return err
	}

	fmt.Println("Successfully connected to the database!")
	return nil
}