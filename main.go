package main

import (
	"fmt"

	gofs "github.com/daniiltsioma/gofs/fs"
)

func main() {
	// Root folder
	dir := gofs.Dir{}

	// Docs
	docs := gofs.Dir{Name: "docs", Parent: &dir}
	dir.Children = append(dir.Children, &docs)

	docs2024 := gofs.Dir{Name: "2024", Parent: &docs}
	docs2025 := gofs.Dir{Name: "2025", Parent: &docs}
	docs.Children = append(docs.Children, &docs2024, &docs2025)
	
	essay := gofs.File{Name: "essay.txt", Parent: &docs2024}
	contract := gofs.File{Name: "contract.pdf", Parent: &docs2024}
	docs2024.Files = append(docs2024.Files, &essay, &contract)

	diploma := gofs.File{Name: "diploma.pdf", Parent: &docs2025}
	docs2025.Files = append(docs2025.Files, &diploma)

	// Temp
	temp := gofs.Dir{Name: "temp", Parent: &dir}
	dir.Children = append(dir.Children, &temp)

	// Images
	images := gofs.Dir{Name: "images", Parent: &dir}
	dir.Children = append(dir.Children, &images)

	family := gofs.File{Name: "family.png", Parent: &images}
	images.Files = append(images.Files, &family)

	// index file
	index := gofs.File{Name: "index.html", Parent: &dir}
	dir.Files = append(dir.Files, &index)

	fmt.Println("Listing the root directory:")
	fmt.Print(dir.List(0))
}