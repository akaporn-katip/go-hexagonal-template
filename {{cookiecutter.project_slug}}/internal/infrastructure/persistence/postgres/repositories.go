package postgres

import (
	"{{cookiecutter.module_name}}/internal/application/repositories"
	"{{cookiecutter.module_name}}/internal/domain/customerprofile"
)

type PostgresRepositories struct {
	db DatabaseExecutor
}

func NewPostgresRepositories(db DatabaseExecutor) repositories.Repositories {
	return &PostgresRepositories{
		db: db,
	}
}

func (r *PostgresRepositories) CustomerProfileRepository() customerprofile.Repository {
	wrapper := NewDatabaseWrapper(r.db)
	return NewCustomerProfileRespository(wrapper)
}
