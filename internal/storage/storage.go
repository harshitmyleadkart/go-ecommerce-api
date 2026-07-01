package storage

type Student interface {
	CreateStudent(name string, email string, age int) (int64, error)
}
