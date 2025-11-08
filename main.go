package main

import (
	"fmt"

	gofs "github.com/daniiltsioma/gofs/fs"
)

func main() {
	// Root folder
	dir := gofs.NewDir("", nil)

	// Docs
	docs := gofs.NewDir("docs", dir)
	docs2024 := gofs.NewDir("2024", docs)
	docs2025 := gofs.NewDir("2025", docs)
	_ = gofs.NewFile("essay.txt", docs2024)
	_ = gofs.NewFile("contract.pdf", docs2024)
	_ = gofs.NewFile("diploma.pdf", docs2025)

	// Temp
	_ = gofs.NewDir("temp", dir)

	// Images
	images := gofs.NewDir("images", dir)
	_ = gofs.NewFile("family.png", images)

	// index file
	_ = gofs.NewFile("index.html", dir)

	fmt.Println("Listing the root directory:")
	fmt.Print(dir.List(0))
}