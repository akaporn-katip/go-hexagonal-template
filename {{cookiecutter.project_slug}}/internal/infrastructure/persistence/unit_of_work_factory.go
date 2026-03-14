package persistence

import (
	"fmt"

	"{{cookiecutter.module_name}}/config"
	"{{cookiecutter.module_name}}/internal/application/unitofwork"
	"{{cookiecutter.module_name}}/internal/infrastructure/persistence/mongodb"
	"{{cookiecutter.module_name}}/internal/infrastructure/persistence/postgres"
)

func NewUnitOfWork(conf config.DatabaseConfig) (unitofwork.UnitOfWork, error) {
	switch conf.Type {
	case "postgres":
		return newUnitOfWorkPostgres(conf.Postgres)
	case "mongodb":
		return newUnitOfWorkMongodb(conf.MongoDB)
	default:
		return nil, fmt.Errorf("not supported")
	}
}

func newUnitOfWorkMongodb(conf config.MongoConfig) (unitofwork.UnitOfWork, error) {
	client, err := mongodb.NewMongoClient(conf.URI)
	if err != nil {
		return nil, err
	}
	return mongodb.NewUnitOfWork(client, conf.DBName)
}

func newUnitOfWorkPostgres(conf config.PostgresConfig) (unitofwork.UnitOfWork, error) {
	db, err := postgres.NewPostgres(conf)
	if err != nil {
		return nil, err
	}
	return postgres.NewUnitOfWork(db)
}
