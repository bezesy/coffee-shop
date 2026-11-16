package repo

import (
	"coffee-shop/internal/domain"
	"context"
)

// --- ПОЛЬЗОВАТЕЛИ ---

func (r *Repo) CreateUser(ctx context.Context, u domain.User) error {
	_, err := r.Db.ExecContext(ctx,
		"INSERT INTO users (username, password, role) VALUES ($1, $2, $3)",
		u.Username, u.Password, u.Role,
	)
	return err
}

func (r *Repo) GetUserByUsername(ctx context.Context, username string) (domain.User, error) {
	var u domain.User
	err := r.Db.QueryRowContext(ctx,
		"SELECT id, username, password, role FROM users WHERE username = $1",
		username,
	).Scan(&u.ID, &u.Username, &u.Password, &u.Role)
	return u, err
}

// --- ТОВАРЫ (CRUD) ---

func (r *Repo) GetProducts(ctx context.Context) ([]domain.Product, error) {
	rows, err := r.Db.QueryContext(ctx, "SELECT id, name, description, price FROM products ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *Repo) CreateProduct(ctx context.Context, p domain.Product) error {
	_, err := r.Db.ExecContext(ctx,
		"INSERT INTO products (name, description, price) VALUES ($1, $2, $3)",
		p.Name, p.Description, p.Price,
	)
	return err
}

func (r *Repo) DeleteProduct(ctx context.Context, id int) error {
	_, err := r.Db.ExecContext(ctx, "DELETE FROM products WHERE id = $1", id)
	return err
}

// --- ЗАКАЗЫ ---

func (r *Repo) CreateOrder(ctx context.Context, userID, productID int) error {
	_, err := r.Db.ExecContext(ctx,
		"INSERT INTO orders (user_id, product_id, status) VALUES ($1, $2, 'pending')",
		userID, productID,
	)
	return err
}
