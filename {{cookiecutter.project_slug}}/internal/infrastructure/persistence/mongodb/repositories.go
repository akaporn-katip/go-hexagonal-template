package mongodb

import (
	"{{cookiecutter.module_name}}/internal/application/repositories"
	"{{cookiecutter.module_name}}/internal/domain/customerprofile"
	"go.mongodb.org/mongo-driver/mongo"
)

type MongoRepositories struct {
	db *mongo.Database
}

func NewMongoRepositories(db *mongo.Database) repositories.Repositories {
	return &MongoRepositories{
		db: db,
	}
}

func (r *MongoRepositories) CustomerProfileRepository() customerprofile.Repository {
	coll := r.db.Collection("customer_profile")
	wrapper := NewCollectionWrapper(coll)
	return NewCustomerProfileRepository(wrapper)
}
