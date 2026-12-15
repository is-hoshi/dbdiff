# 置き換え用正規表現

## 名称変更

```csv
銀行コード,支店コード, 新名称
```

- pattern: `"([0-9]{4})","([0-9]{3})","(.*)"\n`
- string: `UPDATE of_bank_branch SET name = "$3" WHERE  (bank_cd, cd) = ("$1", "$2");\n`

## 削除

```csv
銀行コード,支店コード, 名称
```

- pattern: `"([0-9]{4})","([0-9]{3})","(.*)"\n`
- string: `DELETE FROM of_bank_branch WHERE (bank_cd, cd) = ("$1", "$2");\n`

## 新規追加

```csv
銀行コード,支店コード, 名称
```

- pattern: `"([0-9]{4})","([0-9]{3})","(.*)"\n`
- string: `INSERT INTO of_bank_branch VALUES ("$1", "$2", "$3");\n`
