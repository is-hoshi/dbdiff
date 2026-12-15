# dbdiff

新旧2つのCSV(銀行コード・支店コード・名称)を比較し、差分を適用するMySQL用のSQLを生成します。

```powershell
.\dbdiff.exe [old csv] [new csv]
```

カレントディレクトリの `update.sql` に、DELETE → INSERT → UPDATE の順で出力します(既存ファイルは上書き)。

- UPDATEは名称が変わった行だけを出力します。
- 差分がない場合、`update.sql` は空になります。
- CSVはUTF-8(BOMの有無は不問)、ヘッダーなしの3列です。
- 次の場合はエラーで終了し、`update.sql` は変更しません: 桁数・列数の不正、コードの重複、UTF-8以外の文字コード、新CSVが0件。
- 終了コード: 0 = 成功、1 = エラー、2 = 引数の誤り

## ビルド

```powershell
go test ./...
go build -o dbdiff.exe .
```

SQLの雛形は `documents/replace.md` に基づき、`main.go` の先頭で定義しています。

## ライセンス

MIT
