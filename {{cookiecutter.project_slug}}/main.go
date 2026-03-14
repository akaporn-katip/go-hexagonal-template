/*
Copyright © 2026 {{cookiecutter.author_name}} <{{cookiecutter.author_email}}>
*/
package main

import (
	"os"

	"{{cookiecutter.module_name}}/cmd"
)

func main() {
	os.Exit(cmd.Execute())
}
