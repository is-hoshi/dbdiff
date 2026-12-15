// dbdiff は新旧2つの支店CSVを比較し、差分を適用するSQLを update.sql に出力する。
package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"
)

const outputFile = "update.sql"

// SQLの雛形 (documents/replace.md)。$1=銀行コード、$2=支店コード、$3=名称
const (
	deleteTemplate = `DELETE FROM of_bank_branch WHERE (bank_cd, cd) = ("$1", "$2");`
	insertTemplate = `INSERT INTO of_bank_branch VALUES ("$1", "$2", "$3");`
	updateTemplate = `UPDATE of_bank_branch SET name = "$3" WHERE  (bank_cd, cd) = ("$1", "$2");`
)

var (
	bankPattern   = regexp.MustCompile(`^[0-9]{4}$`)
	branchPattern = regexp.MustCompile(`^[0-9]{3}$`)
	// MySQLの二重引用符文字列用のエスケープ
	sqlEscaper = strings.NewReplacer(`\`, `\\`, `"`, `""`)
)

type key struct{ bank, branch string }

type record struct {
	key
	name string
}

// table はCSVの内容を、元の行順を保ったまま保持する。
type table struct {
	records []record
	names   map[key]string
}

type diff struct{ deletes, inserts, updates []record }

func parseCSV(data []byte) (*table, error) {
	data = bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	if !utf8.Valid(data) {
		return nil, errors.New("文字コードがUTF-8ではありません")
	}

	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1 // 列数は行番号付きのエラーにするため自前で検査する
	t := &table{names: map[key]string{}}
	for {
		f, err := r.Read()
		if err == io.EOF {
			return t, nil
		}
		if err != nil {
			return nil, fmt.Errorf("CSVの形式が不正です: %w", err)
		}
		line, _ := r.FieldPos(0)
		if len(f) != 3 {
			return nil, fmt.Errorf("%d行目: 列数が3ではありません (%d列)", line, len(f))
		}
		if !bankPattern.MatchString(f[0]) {
			return nil, fmt.Errorf("%d行目: 銀行コードが4桁の数字ではありません: %q", line, f[0])
		}
		if !branchPattern.MatchString(f[1]) {
			return nil, fmt.Errorf("%d行目: 支店コードが3桁の数字ではありません: %q", line, f[1])
		}
		rec := record{key{f[0], f[1]}, f[2]}
		if _, dup := t.names[rec.key]; dup {
			return nil, fmt.Errorf("%d行目: 銀行コード・支店コードが重複しています: %s-%s", line, rec.bank, rec.branch)
		}
		t.names[rec.key] = rec.name
		t.records = append(t.records, rec)
	}
}

// compare の結果は、DELETEは旧CSVの行順、INSERTとUPDATEは新CSVの行順になる。
func compare(before, after *table) diff {
	var d diff
	for _, r := range before.records {
		if _, ok := after.names[r.key]; !ok {
			d.deletes = append(d.deletes, r)
		}
	}
	for _, r := range after.records {
		name, ok := before.names[r.key]
		switch {
		case !ok:
			d.inserts = append(d.inserts, r)
		case name != r.name:
			d.updates = append(d.updates, r)
		}
	}
	return d
}

// sql は種類ごとにまとめ、空行で区切ったSQLを返す。差分がなければ空文字列を返す。
func (d diff) sql() string {
	var groups []string
	for _, g := range []struct {
		template string
		records  []record
	}{
		{deleteTemplate, d.deletes},
		{insertTemplate, d.inserts},
		{updateTemplate, d.updates},
	} {
		if len(g.records) == 0 {
			continue
		}
		var b strings.Builder
		for _, r := range g.records {
			b.WriteString(strings.NewReplacer(
				"$1", r.bank, "$2", r.branch, "$3", sqlEscaper.Replace(r.name),
			).Replace(g.template))
			b.WriteByte('\n')
		}
		groups = append(groups, b.String())
	}
	return strings.Join(groups, "\n")
}

func load(path string) (*table, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t, err := parseCSV(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

func run(oldPath, newPath string, stdout io.Writer) error {
	before, err := load(oldPath)
	if err != nil {
		return err
	}
	after, err := load(newPath)
	if err != nil {
		return err
	}
	// 出力に失敗したCSVなどを渡して、全件DELETEを生成してしまう事故を防ぐ
	if len(after.records) == 0 {
		return fmt.Errorf("%s: データが1件もありません", newPath)
	}

	d := compare(before, after)
	// 差分がなくても、前回のupdate.sqlが残らないよう空ファイルで上書きする
	if err := os.WriteFile(outputFile, []byte(d.sql()), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "DELETE: %d件 / INSERT: %d件 / UPDATE: %d件\n", len(d.deletes), len(d.inserts), len(d.updates))
	if len(d.deletes)+len(d.inserts)+len(d.updates) == 0 {
		fmt.Fprintf(stdout, "差分はありません (%s は空です)\n", outputFile)
	} else {
		fmt.Fprintf(stdout, "%s に出力しました\n", outputFile)
	}
	return nil
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "使い方: dbdiff [old csv] [new csv]")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "エラー:", err)
		os.Exit(1)
	}
}
