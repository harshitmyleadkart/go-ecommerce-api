package storage

import "github.com/myleadkart/student-api/internal/types"

type Student interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Student, error)
}
