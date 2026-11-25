package main

import (
	"testing"

	"github.com/haiwen/seafile-server/fileserver/fsmgr"
)

// 2026-11-25：同名保留（replace=false）时的副本命名口径。
// 这张表与 C 层 generate_unique_filename、EAP CloudDriveNameRules.resolveCopyName
// 必须保持一致，任一处改动都要同步这里，否则同一次上传会因为入口不同得到两种名字。
func TestGenUniqueNameUsesCopySuffix(t *testing.T) {
	dents := func(names ...string) []*fsmgr.SeafDirent {
		out := make([]*fsmgr.SeafDirent, 0, len(names))
		for _, n := range names {
			out = append(out, &fsmgr.SeafDirent{Name: n})
		}
		return out
	}

	cases := []struct {
		name    string
		entries []string
		want    string
	}{
		{"a.txt", nil, "a.txt"},
		{"a.txt", []string{"a.txt"}, "a（副本1）.txt"},
		{"a.txt", []string{"a.txt", "a（副本1）.txt"}, "a（副本2）.txt"},
		{"README", []string{"README"}, "README（副本1）"},
		{"a.tar.gz", []string{"a.tar.gz"}, "a.tar（副本1）.gz"},
		{".gitignore", []string{".gitignore"}, ".gitignore（副本1）"},
		{"a（副本1）.txt", []string{"a（副本1）.txt"}, "a（副本1）（副本1）.txt"},
	}
	for _, c := range cases {
		if got := genUniqueName(c.name, dents(c.entries...)); got != c.want {
			t.Errorf("genUniqueName(%q, %v) = %q, want %q", c.name, c.entries, got, c.want)
		}
	}
}
