package main

import (
	"log"

	"github.com/common-selfeduc-git/pkg/db"
	"github.com/common-selfeduc-git/pkg/server"
)

func main() {
	cfg := server.DefaultConfig()

	if err := db.Init(cfg.DBFile); err != nil {
		log.Fatal("db init:", err)
	}
	defer db.DataBase.Close()

	srv := server.NewServer(cfg, db.DataBase)
	log.Printf("server starting on port :%s", cfg.Port)
	log.Fatal(srv.Server.ListenAndServe())
}