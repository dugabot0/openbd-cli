package main

import (
	"github.com/lumiere/openbd-cli/cmd"
	"github.com/lumiere/openbd-cli/cmd/books"
)

func main() {
	cmd.AddCommand(books.NewCmd())
	cmd.Execute()
}
