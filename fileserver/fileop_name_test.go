package main

import (
	"testing"

	"github.com/haiwen/seafile-server/fileserver/fsmgr"
)

// 2026-11-25：同名保留的两套命名风格。
//
// dup_style 缺省时必须与历史输出逐字一致（含 .gitignore 的前导空格），
// 否则未声明该参数的调用方会被动改变行为；只有 dup_style=cn 才走副本风格。
func TestGenUniqueNameStyles(t *testing.T) {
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
		style   string
		want    string
	}{
		// 缺省：历史行为
		{"a.txt", nil, "", "a.txt"},
		{"a.txt", []string{"a.txt"}, "", "a (1).txt"},
		{"a.txt", []string{"a.txt", "a (1).txt"}, "", "a (2).txt"},
		{"README", []string{"README"}, "", "README (1)"},
		{"a.tar.gz", []string{"a.tar.gz"}, "", "a.tar (1).gz"},
		{".gitignore", []string{".gitignore"}, "", " (1).gitignore"},

		// dup_style=cn：副本风格
		{"a.txt", []string{"a.txt"}, dupStyleCopy, "a（副本1）.txt"},
		{"a.txt", []string{"a.txt", "a（副本1）.txt"}, dupStyleCopy, "a（副本2）.txt"},
		{"README", []string{"README"}, dupStyleCopy, "README（副本1）"},
		{"a.tar.gz", []string{"a.tar.gz"}, dupStyleCopy, "a.tar（副本1）.gz"},
		{".gitignore", []string{".gitignore"}, dupStyleCopy, ".gitignore（副本1）"},
		{"测试（副本1）.txt", []string{"测试（副本1）.txt"}, dupStyleCopy, "测试（副本1）（副本1）.txt"},
	}
	for _, c := range cases {
		if got := genUniqueName(c.name, dents(c.entries...), c.style); got != c.want {
			t.Errorf("genUniqueName(%q, %v, %q) = %q, want %q",
				c.name, c.entries, c.style, got, c.want)
		}
	}
}
