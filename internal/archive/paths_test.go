package archive

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestAssignPaths(t *testing.T) {
	inputs := []PathInput{
		{ID: "abcdefgh1111", Name: "IMG_0001.JPG", ContentDate: "2024-05-12T10:00:00.000Z", CreatedDate: "2024-05-13T10:00:00.000Z"},
		{ID: "ijklmnop2222", Name: "IMG_0001.JPG", ContentDate: "2024-05-12T11:00:00.000Z", CreatedDate: "2024-05-13T10:00:00.000Z"},
		{ID: "qrstuvwx3333", Name: "clip.MOV", ContentDate: "", CreatedDate: "2023-11-02T10:00:00.000Z"},
		{ID: "yz0123454444", Name: "", ContentDate: "not-a-date", CreatedDate: ""},
		{ID: "nopqrstu5555", Name: "a/b\\c:d*e?f\"g<h>i|j.jpg", ContentDate: "2024-13-01T00:00:00.000Z", CreatedDate: "2022-01-01T00:00:00.000Z"},
		{ID: "reserved6666", Name: "CON.txt", ContentDate: "2020-02-02T00:00:00.000Z"},
	}

	got := AssignPaths(inputs)
	want := []string{
		"2024/05/IMG_0001__abcdefgh.JPG",
		"2024/05/IMG_0001__ijklmnop.JPG",
		"2023/11/clip.MOV",
		"unknown/file-yz012345",
		"2022/01/a_b_c_d_e_f_g_h_i_j.jpg",
		"2020/02/_CON.txt",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d paths, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("path[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestLongFilenameIsTruncatedButKeepsExtension(t *testing.T) {
	long := strings.Repeat("é", 200) + ".JPEG"
	path := AssignPaths([]PathInput{{ID: "abcdefgh", Name: long, ContentDate: "2024-01-01T00:00:00.000Z"}})[0]
	name := filepath.Base(path)
	if !strings.HasSuffix(name, ".JPEG") {
		t.Fatalf("extension lost: %q", name)
	}
	if len(name) > 160 {
		t.Fatalf("name too long: %d bytes", len(name))
	}
}

func TestResolveRejectsTraversal(t *testing.T) {
	root := t.TempDir()
	if _, err := Resolve(root, "../secret"); err == nil {
		t.Fatal("expected traversal error")
	}
	if _, err := Resolve(root, "/etc/passwd"); err == nil {
		t.Fatal("expected absolute path error")
	}
	got, err := Resolve(root, "2024/05/photo.jpg")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != filepath.Join(root, "2024", "05", "photo.jpg") {
		t.Fatalf("unexpected path %q", got)
	}
}

func TestAlternativePath(t *testing.T) {
	if got := AlternativePath("2024/05/IMG.JPG", 2); got != "2024/05/IMG (2).JPG" {
		t.Fatalf("AlternativePath = %q", got)
	}
	if got := AlternativePath("2024/05/IMG.JPG", 1); got != "2024/05/IMG.JPG" {
		t.Fatalf("AlternativePath(1) = %q", got)
	}
}
