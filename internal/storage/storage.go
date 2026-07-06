package storage

import "github.com/myleadkart/student-api/internal/types"

type Student interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
}

type Product interface {
	CreateProduct(product types.Product) (int64, error)
	GetProductByID(id int64) (types.Product, error)
	GetAllProducts() ([]types.Product, error)
	UpdateProduct(id int64, product types.Product) error
	DeleteProduct(id int64) error
}
