//go:build !windows && !darwin

package explorer

import "testing"

func TestFileURI(t *testing.T) {
	if got := fileURI("/home/user/Final Fantasy/file.txt"); got != "file:///home/user/Final%20Fantasy/file.txt" {
		t.Fatalf("fileURI = %q, esperado file:///home/user/Final%%20Fantasy/file.txt", got)
	}
	if got := fileURI("/tmp/a&b.txt"); got != "file:///tmp/a&b.txt" {
		t.Fatalf("fileURI = %q, esperado file:///tmp/a&b.txt", got)
	}
}
