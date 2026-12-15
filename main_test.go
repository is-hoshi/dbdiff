package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustParse(t *testing.T, s string) *table {
	t.Helper()
	tbl, err := parseCSV([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return tbl
}

func TestSQL(t *testing.T) {
	before := mustParse(t, "\"0001\",\"001\",\"本店\"\r\n\"0001\",\"002\",\"旧名\"\r\n\"0001\",\"003\",\"廃止A\"\r\n\"0001\",\"004\",\"廃止B\"\r\n")
	// BOM付き・行順違いでも結果に影響しないこと
	after := mustParse(t, "\xEF\xBB\xBF\"0002\",\"001\",\"新設A\"\n\"0001\",\"002\",\"新名\"\n\"0001\",\"001\",\"本店\"\n\"0002\",\"002\",\"新設B\"\n")
	want := `DELETE FROM of_bank_branch WHERE (bank_cd, cd) = ("0001", "003");
DELETE FROM of_bank_branch WHERE (bank_cd, cd) = ("0001", "004");

INSERT INTO of_bank_branch VALUES ("0002", "001", "新設A");
INSERT INTO of_bank_branch VALUES ("0002", "002", "新設B");

UPDATE of_bank_branch SET name = "新名" WHERE  (bank_cd, cd) = ("0001", "002");
`
	if got := compare(before, after).sql(); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestSQLEscape(t *testing.T) {
	after := mustParse(t, `"0001","001","a""b\c$1"`)
	want := `INSERT INTO of_bank_branch VALUES ("0001", "001", "a""b\\c$1");` + "\n"
	if got := compare(mustParse(t, ""), after).sql(); got != want {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	ok := "\"0001\",\"001\",\"本店\"\n"
	for name, c := range map[string]struct{ in, want string }{
		"Shift_JIS": {"\"0001\",\"001\",\"\x96\x7b\x93\x58\"\n", "UTF-8"},
		"列数":        {ok + "\"0001\",\"002\"\n", "2行目: 列数"},
		"銀行コード":     {"\"001\",\"001\",\"x\"\n", "1行目: 銀行コード"},
		"支店コード":     {"\"0001\",\"01\",\"x\"\n", "1行目: 支店コード"},
		"重複":        {ok + ok, "2行目: 銀行コード・支店コードが重複"},
		"引用符":       {"\"0001\",\"001\",\"x\n", "CSVの形式"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := parseCSV([]byte(c.in)); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	write := func(name, s string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	data := write("data.csv", "\"0001\",\"001\",\"本店\"\n")
	empty := write("empty.csv", "")
	write(outputFile, "前回の内容")

	// エラー時は既存のupdate.sqlに触れない
	if err := run(data, empty, io.Discard); err == nil {
		t.Error("新CSVが空ならエラーになるべき")
	}
	if b, _ := os.ReadFile(outputFile); string(b) != "前回の内容" {
		t.Errorf("エラー時に上書きされた: %q", b)
	}
	// 差分なしなら空ファイルで上書きする
	if err := run(data, data, io.Discard); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(outputFile); err != nil || len(b) != 0 {
		t.Errorf("got %q, %v", b, err)
	}
}
