package main

import (
	gofs "github.com/daniiltsioma/gofs/fs"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	// Root folder
	root := gofs.NewDir("")

	// Docs
	docs, err := root.CreateDir("docs"); check(err)
	docs2024, err := docs.CreateDir("2024"); check(err)
	docs2025, err := docs.CreateDir("2025"); check(err)
	_, err = gofs.NewFile("essay.txt", docs2024); check(err)
	_, err = gofs.NewFile("contract.pdf", docs2024); check(err)
	_, err = gofs.NewFile("diploma.pdf", docs2025); check(err)

	// this error checking is pissing me off...

	// Temp
	_, err = root.CreateDir("temp"); check(err)

	// Images
	images, err := root.CreateDir("images"); check(err)
	_, err = gofs.NewFile("family.png", images); check(err)
}