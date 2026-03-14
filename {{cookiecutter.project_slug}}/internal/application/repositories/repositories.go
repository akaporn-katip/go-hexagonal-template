package repositories

import "{{cookiecutter.module_name}}/internal/domain/customerprofile"

type Repositories interface {
	CustomerProfileRepository() customerprofile.Repository
}
