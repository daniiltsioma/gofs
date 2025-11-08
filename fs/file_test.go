// Package gofs provides tools for a Go file system.
package gofs

import "testing"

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