package handles

import (
	"coffee-shop/internal/domain"
	"coffee-shop/internal/middle"
	"coffee-shop/internal/repo"
	"html/template"
	"net/http"
	"strconv"
)

type Handler struct {
	Repo     *repo.Repo
	Sessions *middle.SessionStore
	Tmpl     *template.Template
}

func New(r *repo.Repo, s *middle.SessionStore) *Handler {
	tmpl := template.Must(template.ParseGlob("templates/*.html"))
	return &Handler{
		Repo:     r,
		Sessions: s,
		Tmpl:     tmpl,
	}
}

func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_ = h.Tmpl.ExecuteTemplate(w, "login.html", nil)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	user, err := h.Repo.GetUserByUsername(r.Context(), username)
	if err != nil || !middle.CheckPasswordHash(password, user.Password) {
		_ = h.Tmpl.ExecuteTemplate(w, "login.html", map[string]string{"Error": "Неверный логин или пароль"})
		return
	}

	token, err := h.Sessions.Create(middle.SessionData{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
	})
	if err != nil {
		http.Error(w, "Ошибка создания сессии", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,
	})
	http.Redirect(w, r, "/menu", http.StatusSeeOther)
}

func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		_ = h.Tmpl.ExecuteTemplate(w, "register.html", nil)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	role := r.FormValue("role")
	if role != "admin" {
		role = "client"
	}

	hash, err := middle.HashPassword(password)
	if err != nil {
		http.Error(w, "Ошибка обработки пароля", http.StatusInternalServerError)
		return
	}

	err = h.Repo.CreateUser(r.Context(), domain.User{
		Username: username,
		Password: hash,
		Role:     role,
	})
	if err != nil {
		_ = h.Tmpl.ExecuteTemplate(w, "register.html", map[string]string{"Error": "Пользователь с таким логином уже существует"})
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_token"); err == nil {
		h.Sessions.Delete(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "session_token",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *Handler) MenuPage(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(middle.UserContextKey).(middle.SessionData)
	products, err := h.Repo.GetProducts(r.Context())
	if err != nil {
		http.Error(w, "Ошибка загрузки меню", http.StatusInternalServerError)
		return
	}

	// Получаем заказы пользователя
	userOrders, err := h.Repo.GetOrdersByUserID(r.Context(), user.UserID)
	if err != nil {
		http.Error(w, "Ошибка загрузки заказов", http.StatusInternalServerError)
		return
	}

	msg := ""
	if r.URL.Query().Get("ordered") == "1" {
		msg = "Заказ успешно оформлен!"
	}

	_ = h.Tmpl.ExecuteTemplate(w, "menu.html", map[string]any{
		"User":       user,
		"Products":   products,
		"UserOrders": userOrders,
		"Message":    msg,
	})
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/menu", http.StatusSeeOther)
		return
	}
	user := r.Context().Value(middle.UserContextKey).(middle.SessionData)
	productID, err := strconv.Atoi(r.FormValue("product_id"))
	if err != nil {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	if err := h.Repo.CreateOrder(r.Context(), user.UserID, productID); err != nil {
		http.Error(w, "Не удалось оформить заказ", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/menu?ordered=1", http.StatusSeeOther)
}

func (h *Handler) AdminPage(w http.ResponseWriter, r *http.Request) {
	products, err := h.Repo.GetProducts(r.Context())
	if err != nil {
		http.Error(w, "Ошибка загрузки товаров", http.StatusInternalServerError)
		return
	}
	orders, err := h.Repo.GetAllOrders(r.Context())
	if err != nil {
		http.Error(w, "Ошибка загрузки заказов", http.StatusInternalServerError)
		return
	}
	_ = h.Tmpl.ExecuteTemplate(w, "admin.html", map[string]any{
		"Products": products,
		"Orders":   orders,
	})
}

func (h *Handler) CompleteOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Некорректный ID заказа", http.StatusBadRequest)
		return
	}
	if err := h.Repo.CompleteOrder(r.Context(), id); err != nil {
		http.Error(w, "Ошибка обновления заказа", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) AddProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	price, err := strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil {
		http.Error(w, "Некорректная цена", http.StatusBadRequest)
		return
	}

	err = h.Repo.CreateProduct(r.Context(), domain.Product{
		Name:        r.FormValue("name"),
		Description: r.FormValue("description"),
		Price:       price,
	})
	if err != nil {
		http.Error(w, "Ошибка добавления товара", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	if err := h.Repo.DeleteProduct(r.Context(), id); err != nil {
		http.Error(w, "Ошибка удаления товара", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (h *Handler) EditProduct(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Некорректный ID товара", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodGet {
		product, err := h.Repo.GetProductByID(r.Context(), id)
		if err != nil {
			http.Error(w, "Товар не найден", http.StatusNotFound)
			return
		}
		_ = h.Tmpl.ExecuteTemplate(w, "edit.html", product)
		return
	}

	if r.Method == http.MethodPost {
		price, err := strconv.ParseFloat(r.FormValue("price"), 64)
		if err != nil {
			http.Error(w, "Некорректная цена", http.StatusBadRequest)
			return
		}

		err = h.Repo.UpdateProduct(r.Context(), domain.Product{
			ID:          id,
			Name:        r.FormValue("name"),
			Description: r.FormValue("description"),
			Price:       price,
		})
		if err != nil {
			http.Error(w, "Ошибка обновления товара", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
	}
}
