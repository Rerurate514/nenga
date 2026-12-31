# nenga — 独自バイナリ年賀状 `.nenga` と実行エンジン

2027年（未年）向けの、意味わからん年賀状。
年賀状は `.nenga` という独自ファイル形式で、専用エンジン `nenga` に食わせるとターミナルに羊が描かれ、挨拶が一文字ずつ表示される。

## ビルド

Go 1.21+ で、Windows / Linux にクロスコンパイルできる。

```sh
go build -o nenga .

GOOS=windows GOARCH=amd64 go build -o dist/nenga.exe .
GOOS=linux   GOARCH=amd64 go build -o dist/nenga-linux-amd64 .
GOOS=linux   GOARCH=arm64 go build -o dist/nenga-linux-arm64 .
```

## 使い方

```sh
./nenga demo 2027.nenga                          # 見本の年賀状を生成
./nenga open 2027.nenga                          # 開く（挨拶はタイプ表示）
./nenga open 2027.nenga --to 次郎 --raw          # 宛名を差し替え、一気に表示
./nenga info 2027.nenga                          # 中身の構造を表示
./nenga pack examples/art.txt my.nenga --to 太郎 --from 花子 --msg 'あけおめ'
```

Windows では `nenga.exe open 2027.nenga`。
Windows の古いコンソールでは 24bit カラーが出ないことがあるので、その場合は Windows Terminal を使う。

## ファイル形式 NENGA v1

リトルエンディアン。

```
header : magic "HITSUJI\0" (8 bytes) + version u16 + chunk count u16
chunk  : tag (4 bytes ASCII) + length u32 + payload
```

| tag | payload |
|---|---|
| `META` | UTF-8 JSON `{"to":"...","from":"..."}` |
| `MSG ` | UTF-8 の挨拶文 |
| `ART ` | 幅 u16 + 高さ u16 + 幅×高さ のパレット文字 |

パレット文字（未定義の文字と `.` は透明）:

| 文字 | 色 | 用途 |
|---|---|---|
| `W` | 生成り | 羊毛 |
| `w` | 灰 | 羊毛の影 |
| `K` | 墨 | 顔・脚 |
| `E` | 白 | 目 |
| `P` | 桃 | 鼻・頬 |
| `R` | 朱 | 赤 |
| `G` | 金 | 金 |

エンジンは知らない tag を読み飛ばすので、後方互換の拡張は chunk を足すだけで済む。
描画は Unicode の上半ブロック文字 `▀` で 1 文字に縦 2 ピクセルを出す方式なので、高さは偶数に揃えている。

## 制限

- 署名・公証は未対応。Windows の SmartScreen や macOS の警告はそのまま出る。
- Unicode の `▀` と 24bit カラーが前提。桁幅が半角 1 桁になっていないフォント環境では崩れる。
- 256 色以下の端末でも色は近似されず、単純に色が落ちる。
