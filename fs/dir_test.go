package gofs

import "testing"

func TestDir(t *testing.T) {
	cases := []struct{
		name string
		got  func() string	
		want string
	}{
		{
			name: "creates new directory with no parent",
			got: func() string {
				dir := NewDir("", nil)
				return dir.Path()
			},
			want: "/",
		},
		{
			name: "creates new directory with parent",
			got: func() string {
				dir := NewDir("", nil)
				child := NewDir("hello", dir)
				return child.Path()
			},
			want: "/hello/",
		},
		{
			name: "creates new directory with multiple parents",
			got: func() string {
				dir := NewDir("", nil)
				hello := NewDir("hello", dir)
				world := NewDir("world", hello)
				foo := NewDir("foo", world)
				return foo.Path()
			},
			want: "/hello/world/foo/",
		},
		{
			name: "returns the path to the root directory",
			got: func() string {
				root := NewDir("", nil)
				return root.Path()
			},
			want: "/",
		},
		{
			name: "returns the path to the top-level directory",
			got: func() string {
				root := NewDir("", nil)
				dir := NewDir("folder", root)
				return dir.Path()
			},
			want: "/folder/",
		},
		{
			name: "returns the path to the nested directory",
			got: func() string {
				root := NewDir("", nil)
				dir1 := NewDir("hello", root)
				dir2 := NewDir("world", dir1)
				dir3 := NewDir("foo", dir2)
				return dir3.Path()
			},
			want: "/hello/world/foo/",
		},
		{
			name: "lists the contents of an empty directory",
			got: func() string {
				dir := NewDir("", nil)
				return dir.List(0)
			},
			want: "",
		},
		{
			name: "lists nested directories",
			got: func() string {
				dir := NewDir("", nil)
				dir.Dirs = append(dir.Dirs, NewDir("docs", dir))
				dir.Dirs = append(dir.Dirs, NewDir("photos", dir))
				dir.Dirs = append(dir.Dirs, NewDir("etc", dir))
				return dir.List(0) 
			},
			want: `docs/
photos/
etc/
`,
		},
		{
			name: "lists nested directories and files",
			got: func() string {
				dir := NewDir("", nil)

				// docs := Dir{Name: "docs", Parent: &dir}
				docs := NewDir("docs", dir)
				dir.Dirs = append(dir.Dirs, docs)

				doc1 := File{Name: "essay.txt", Parent: docs}
				doc2 := File{Name: "contract.pdf", Parent: docs}

				docs.Files = append(docs.Files, &doc1, &doc2)

				return dir.List(0) 
			},
			want: `docs/
	essay.txt
	contract.pdf
`,
		},
		{
			name: "multiple levels of nesting",
			got: func() string {
				dir := NewDir("", nil)

				docs := NewDir("docs", dir)
				dir.Dirs = append(dir.Dirs, docs)

				docs2024 := NewDir("2024", docs)
				docs2025 := NewDir("2025", docs)
				docs.Dirs = append(docs.Dirs, docs2024, docs2025)
				
				essay := File{Name: "essay.txt", Parent: docs2024}
				contract := File{Name: "contract.pdf", Parent: docs2024}
				docs2024.Files = append(docs2024.Files, &essay, &contract)

				diploma := File{Name: "diploma.pdf", Parent: docs2025}
				docs2025.Files = append(docs2025.Files, &diploma)

				temp := NewDir("temp", dir)
				dir.Dirs = append(dir.Dirs, temp)

				images := NewDir("images", dir)
				dir.Dirs = append(dir.Dirs, images)

				family := File{Name: "family.png", Parent: images}
				images.Files = append(images.Files, &family)

				index := File{Name: "index.html", Parent: dir}
				dir.Files = append(dir.Files, &index)

				return dir.List(0)
			},
			want: `docs/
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
