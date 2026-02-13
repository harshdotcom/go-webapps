package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

const (
	DBHost  = "127.0.0.1"
	DBPort  = ":3306"
	DBUser  = "root"
	DBPass  = "admin"
	DBDbase = "my_database"
	PORT    = ":8080"
)

var database *sql.DB

type Page struct {
	Title   string
	Content string
	Date    string
}

func main() {
	dbConn := fmt.Sprintf("%s:%s@tcp(%s%s)/%s", DBUser, DBPass, DBHost, DBPort, DBDbase)

	db, err := sql.Open("mysql", dbConn)
	if err != nil {
		log.Fatal("Couldn't connect:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("DB not reachable:", err)
	}

	log.Println("Connected to MySQL successfully!")

	database = db

	routes := mux.NewRouter()
	routes.HandleFunc("/page/{guid:[0-9a-zA\\-]+}", ServePage)
	http.Handle("/", routes)
	http.ListenAndServe(PORT, nil)
}

func ServePage(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	pageGUID := vars["guid"]

	thisPage := Page{}

	err := database.QueryRow(
		"SELECT page_title,page_content,page_date FROM pages WHERE page_guid=?",
		pageGUID,
	).Scan(&thisPage.Title, &thisPage.Content, &thisPage.Date)

	if err != nil {
		http.Error(w, http.StatusText(404), http.StatusNotFound)
		log.Println("Couldn't get page!", err)
		return
	}

	t, err := template.ParseFiles("templates/blog.html")
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		log.Println("Template parsing error:", err)
		return
	}

	err = t.Execute(w, thisPage)
	if err != nil {
		http.Error(w, "Rendering error", http.StatusInternalServerError)
		log.Println("Template execution error:", err)
	}
}

// func pageHandler(w http.ResponseWriter, r *http.Request) {
// 	vars := mux.Vars(r)
// 	pageID := vars["id"]
// 	fileName := "files/" + pageID + ".html"
// 	_, err := os.Stat(fileName)
// 	if err != nil {
// 		fileName = "files/404.html"
// 	}
// 	http.ServeFile(w, r, fileName)
// }
