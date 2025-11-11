package main

import (
	local "github.com/daniiltsioma/gofs/local"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	// Root folder
	root := local.NewDir("")

	// Docs
	docs, err := root.CreateDir("docs"); check(err)
	docs2024, err := docs.CreateDir("2024"); check(err)
	docs2025, err := docs.CreateDir("2025"); check(err)
	_, err = docs2024.CreateFile("essay.txt"); check(err)
	_, err = docs2024.CreateFile("contract.pdf"); check(err)
	_, err = docs2025.CreateFile("diploma.pdf"); check(err)

	// this error checking is pissing me off...

	// Temp
	_, err = root.CreateDir("temp"); check(err)

	// Images
	images, err := root.CreateDir("images"); check(err)
	_, err = images.CreateFile("family.png"); check(err)
}