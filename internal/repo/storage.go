package repo

import (
	"coffee-shop/internal/domain"
	"context"
)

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

func (r *Repo) CreateOrder(ctx context.Context, userID, productID int) error {
	_, err := r.Db.ExecContext(ctx,
		"INSERT INTO orders (user_id, product_id, status) VALUES ($1, $2, 'pending')",
		userID, productID,
	)
	return err
}

func (r *Repo) UpdateProduct(ctx context.Context, p domain.Product) error {
	_, err := r.Db.ExecContext(ctx,
		"UPDATE products SET name = $1, description = $2, price = $3 WHERE id = $4",
		p.Name, p.Description, p.Price, p.ID,
	)
	return err
}

func (r *Repo) GetProductByID(ctx context.Context, id int) (domain.Product, error) {
	var p domain.Product
	err := r.Db.QueryRowContext(ctx,
		"SELECT id, name, description, price FROM products WHERE id = $1",
		id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Price)
	return p, err
}

func (r *Repo) GetAllOrders(ctx context.Context) ([]domain.OrderView, error) {
	query := `
		SELECT o.id, u.username, p.name, p.price, o.status
		FROM orders o
		JOIN users u ON o.user_id = u.id
		JOIN products p ON o.product_id = p.id
		ORDER BY o.id DESC
	`
	rows, err := r.Db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var orders []domain.OrderView
	for rows.Next() {
		var o domain.OrderView
		if err := rows.Scan(&o.ID, &o.Username, &o.ProductName, &o.Price, &o.Status); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}

func (r *Repo) CompleteOrder(ctx context.Context, orderID int) error {
	_, err := r.Db.ExecContext(ctx, "UPDATE orders SET status = 'completed' WHERE id = $1", orderID)
	return err
}

func (r *Repo) GetOrdersByUserID(ctx context.Context, userID int) ([]domain.UserOrder, error) {
	query := `
		SELECT o.id, p.name, p.price, o.status 
		FROM orders o
		JOIN products p ON o.product_id = p.id
		WHERE o.user_id = $1
		ORDER BY o.id DESC
	`
	rows, err := r.Db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []domain.UserOrder
	for rows.Next() {
		var o domain.UserOrder
		if err := rows.Scan(&o.ID, &o.ProductName, &o.Price, &o.Status); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	return orders, nil
}
