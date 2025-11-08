package main

import (
	"fmt"

	gofs "github.com/daniiltsioma/gofs/fs"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	// Root folder
	dir, _ := gofs.NewDir("", nil)

	// Docs
	docs, err := gofs.NewDir("docs", dir); check(err)
	docs2024, err := gofs.NewDir("2024", docs); check(err)
	docs2025, err := gofs.NewDir("2025", docs); check(err)
	_, err = gofs.NewFile("essay.txt", docs2024); check(err)
	_, err = gofs.NewFile("contract.pdf", docs2024); check(err)
	_, err = gofs.NewFile("diploma.pdf", docs2025); check(err)

	// this error checking is pissing me off...

	// Temp
	_, err = gofs.NewDir("temp", dir); check(err)

	// Images
	images, err := gofs.NewDir("images", dir); check(err)
	_, err = gofs.NewFile("family.png", images); check(err)

	// index file
	_, err = gofs.NewFile("index.html", dir); check(err)

	fmt.Println("Listing the root directory:")
	fmt.Print(dir.List(0))
}