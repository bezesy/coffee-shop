package main

import (
	"coffee-shop/internal/handles"
	"coffee-shop/internal/middle"
	"coffee-shop/internal/repo"
	"log"
	"net/http"
)

func main() {

	connStr := "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable"

	repository := repo.New(connStr)
	defer func() { _ = repository.Db.Close() }()

	sessions := middle.NewSessionStore()
	h := handles.New(repository, sessions)

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/menu", http.StatusSeeOther)
	})
	mux.HandleFunc("/login", h.LoginPage)
	mux.HandleFunc("/register", h.RegisterPage)
	mux.HandleFunc("/logout", h.Logout)

	mux.HandleFunc("/menu", sessions.RequireAuth(h.MenuPage))
	mux.HandleFunc("/order", sessions.RequireAuth(h.CreateOrder))

	mux.HandleFunc("/admin", sessions.RequireAdmin(h.AdminPage))
	mux.HandleFunc("/admin/products/add", sessions.RequireAdmin(h.AddProduct))
	mux.HandleFunc("/admin/products/delete", sessions.RequireAdmin(h.DeleteProduct))
	mux.HandleFunc("/admin/products/edit", sessions.RequireAdmin(h.EditProduct))
	mux.HandleFunc("/admin/orders/complete", sessions.RequireAdmin(h.CompleteOrder))
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	log.Println("Сервер кофейни запущен: http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
