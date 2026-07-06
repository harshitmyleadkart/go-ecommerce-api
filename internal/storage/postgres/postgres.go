package postgres

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"

	"github.com/myleadkart/student-api/internal/config"
	"github.com/myleadkart/student-api/internal/types"
)

type Postgres struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Postgres, error) {

	// DSN = Data Source Name
	var dsn string

	if cfg.Password == "" {
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s dbname=%s sslmode=%s",
			cfg.Host,
			cfg.Port,
			cfg.User,
			cfg.Name,
			cfg.SSLMode,
		)
	} else {
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host,
			cfg.Port,
			cfg.User,
			cfg.Password,
			cfg.Name,
			cfg.SSLMode,
		)
	}

	fmt.Printf("%+v\n", cfg)
	fmt.Println("DSN:", dsn)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Check database connection
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return &Postgres{
		Db: db,
	}, nil
}

func (p *Postgres) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := p.Db.Prepare(`
		INSERT INTO students (name, email, age)
		VALUES ($1, $2, $3)
		RETURNING id
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	var lastID int64

	err = stmt.QueryRow(name, email, age).Scan(&lastID)
	if err != nil {
		return 0, err
	}

	return lastID, nil
}

func (p *Postgres) GetStudentById(id int64) (types.Student, error) {

	stmt, err := p.Db.Prepare(`
		SELECT id, name, age, email
		FROM students
		WHERE id = $1
		LIMIT 1
	`)
	if err != nil {
		return types.Student{}, err
	}
	defer stmt.Close()

	var student types.Student

	err = stmt.QueryRow(id).Scan(
		&student.Id,
		&student.Name,
		&student.Age,
		&student.Email,
	)

	if err == sql.ErrNoRows {
		return types.Student{}, fmt.Errorf("student with id %d not found", id)
	}

	if err != nil {
		return types.Student{}, fmt.Errorf("query error: %w", err)
	}

	return student, nil
}


func (p *Postgres) CreateProduct(product types.Product) (int64, error) {

	stmt, err := p.Db.Prepare(`
		INSERT INTO products (
			name,
			description,
			brand,
			category,
			price,
			stock,
			image_url
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	var productID int64

	err = stmt.QueryRow(
		product.Name,
		product.Description,
		product.Brand,
		product.Category,
		product.Price,
		product.Stock,
		product.ImageURL,
	).Scan(&productID)

	if err != nil {
		return 0, err
	}

	return productID, nil
}

func (p *Postgres) GetProductByID(id int64) (types.Product, error) {

	stmt, err := p.Db.Prepare(`
		SELECT
			id,
			name,
			description,
			brand,
			category,
			price,
			stock,
			image_url,
			created_at,
			updated_at
		FROM products
		WHERE id = $1
		LIMIT 1
	`)
	if err != nil {
		return types.Product{}, err
	}
	defer stmt.Close()

	var product types.Product

	err = stmt.QueryRow(id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Brand,
		&product.Category,
		&product.Price,
		&product.Stock,
		&product.ImageURL,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return types.Product{}, fmt.Errorf("product with id %d not found", id)
	}

	if err != nil {
		return types.Product{}, err
	}

	return product, nil
}

func (p *Postgres) GetAllProducts() ([]types.Product, error) {

	rows, err := p.Db.Query(`
		SELECT
			id,
			name,
			description,
			brand,
			category,
			price,
			stock,
			image_url,
			created_at,
			updated_at
		FROM products
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []types.Product

	for rows.Next() {
		var product types.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Brand,
			&product.Category,
			&product.Price,
			&product.Stock,
			&product.ImageURL,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (p *Postgres) UpdateProduct(id int64, product types.Product) error {

	stmt, err := p.Db.Prepare(`
		UPDATE products
		SET
			name = $1,
			description = $2,
			brand = $3,
			category = $4,
			price = $5,
			stock = $6,
			image_url = $7,
			updated_at = CURRENT_TIMESTAMP
		WHERE id = $8
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(
		product.Name,
		product.Description,
		product.Brand,
		product.Category,
		product.Price,
		product.Stock,
		product.ImageURL,
		id,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product with id %d not found", id)
	}

	return nil
}

func (p *Postgres) DeleteProduct(id int64) error {

	stmt, err := p.Db.Prepare(`
		DELETE FROM products
		WHERE id = $1
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("product with id %d not found", id)
	}

	return nil
}



