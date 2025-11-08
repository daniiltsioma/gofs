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
	dir.Dirs = append(dir.Dirs, docs)

	docs2024 := gofs.NewDir("2024", docs)
	docs2025 := gofs.NewDir("2025", docs)
	docs.Dirs = append(docs.Dirs, docs2024, docs2025)
	
	essay := gofs.NewFile("essay.txt", docs2024)
	contract := gofs.NewFile("contract.pdf", docs2024)
	docs2024.Files = append(docs2024.Files, essay, contract)

	diploma := gofs.NewFile("diploma.pdf", docs2025)
	docs2025.Files = append(docs2025.Files, diploma)

	// Temp
	temp := gofs.NewDir("temp", dir)
	dir.Dirs = append(dir.Dirs, temp)

	// Images
	images := gofs.NewDir("images", dir)
	dir.Dirs = append(dir.Dirs, images)

	family := gofs.NewFile("family.png", images)
	images.Files = append(images.Files, family)

	// index file
	index := gofs.NewFile("index.html", dir)
	dir.Files = append(dir.Files, index)

	fmt.Println("Listing the root directory:")
	fmt.Print(dir.List(0))
}