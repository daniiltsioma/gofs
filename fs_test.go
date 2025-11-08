package gofs

import "testing"

func TestDir(t *testing.T) {
	cases := []struct{
		name string
		got  func() string	
		want string
	}{
		{
			name: "returns the path to the root directory",
			got: func() string {
				root := Dir{}
				return root.Path()
			},
			want: "/",
		},
		{
			name: "returns the path to the top-level directory",
			got: func() string {
				root := Dir{}
				dir := Dir{Name: "folder", Parent: &root}
				return dir.Path()
			},
			want: "/folder/",
		},
		{
			name: "returns the path to the nested directory",
			got: func() string {
				root := Dir{}
				dir1 := Dir{Name: "hello", Parent: &root}
				dir2 := Dir{Name: "world", Parent: &dir1}
				dir3 := Dir{Name: "foo", Parent: &dir2}
				return dir3.Path()
			},
			want: "/hello/world/foo/",
		},
		{
			name: "lists the contents of an empty directory",
			got: func() string {
				dir := Dir{}
				return dir.List(0)
			},
			want: "",
		},
		{
			name: "lists nested directories",
			got: func() string {
				dir := Dir{}
				dir.Children = append(dir.Children, &Dir{Name: "docs", Parent: &dir})
				dir.Children = append(dir.Children, &Dir{Name: "photos", Parent: &dir})
				dir.Children = append(dir.Children, &Dir{Name: "etc", Parent: &dir})
				return dir.List(0) 
			},
			want: "\ndocs/\nphotos/\netc/\n",
		},
		{
			name: "lists nested directories and files",
			got: func() string {
				dir := Dir{}

				docs := Dir{Name: "docs", Parent: &dir}
				dir.Children = append(dir.Children, &docs)

				doc1 := File{Name: "essay.txt", Parent: &docs}
				doc2 := File{Name: "contract.pdf", Parent: &docs}

				docs.Files = append(docs.Files, &doc1, &doc2)

				return dir.List(0) 
			},
			want: `
docs/
	essay.txt
	contract.pdf
`,
		},
		{
			name: "multiple levels of nesting",
			got: func() string {
				dir := Dir{}

				docs := Dir{Name: "docs", Parent: &dir}
				dir.Children = append(dir.Children, &docs)

				docs2024 := Dir{Name: "2024", Parent: &docs}
				docs2025 := Dir{Name: "2025", Parent: &docs}
				docs.Children = append(docs.Children, &docs2024, &docs2025)
				
				essay := File{Name: "essay.txt", Parent: &docs2024}
				contract := File{Name: "contract.pdf", Parent: &docs2024}
				docs2024.Files = append(docs2024.Files, &essay, &contract)

				diploma := File{Name: "diploma.pdf", Parent: &docs2025}
				docs2025.Files = append(docs2025.Files, &diploma)

				temp := Dir{Name: "temp", Parent: &dir}
				dir.Children = append(dir.Children, &temp)

				images := Dir{Name: "images", Parent: &dir}
				dir.Children = append(dir.Children, &images)

				family := File{Name: "family.png", Parent: &images}
				images.Files = append(images.Files, &family)

				index := File{Name: "index.html", Parent: &dir}
				dir.Files = append(dir.Files, &index)

				return dir.List(0)
			},
			want: `
docs/
	2024/
		essay.txt
		contract.pdf
	2025/
		diploma.pdf
temp/
images/
	family.png
index.html
`,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			val := c.got()
			if val != c.want {
				t.Errorf("incorrect result got %s want %s", val, c.want)
			}
		})
	}
}

func TestFile(t *testing.T) {
	cases := []struct{
		name string
		got  func() string	
		want string
	}{
		{
			name: "returns the path for a standalone file",
			got: func() string {
				file := File{Name: "file.txt"}	
				return file.Path()
			},
			want: "file.txt",
		},
		{
			name: "return the path for a nested file",
			got: func() string {
				dir := Dir{}
				nested := Dir{Name: "photos", Parent: &dir}
				nested2 := Dir{Name: "graduation", Parent: &nested}
				file := File{Name: "IMG_101.png", Parent: &nested2}
				return file.Path()
			},
			want: "/photos/graduation/IMG_101.png",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			val := c.got()
			if val != c.want {
				t.Errorf("incorrect result got %s want %s", val, c.want)
			}
		})
	}
}