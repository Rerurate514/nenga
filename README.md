# nenga

`.nenga` は年賀状の独自バイナリ形式。エンジンに食わせると羊が出る。

```
nenga open 2027.nenga
```

Windows は `nenga.exe`。ビルドは `go build -o nenga .`。Windows/Linux 向けのビルド済みは `dist/` にある。

## 形式

リトルエンディアン。

```
header : "HITSUJI\0" + version u16 + chunk count u16
chunk  : tag(4) + length u32 + payload
```

tag は `META`（JSON `{"to","from"}`）、`MSG `（挨拶文）、`ART `（幅 u16・高さ u16・パレット文字）。知らない tag は読み飛ばす。

パレット: `W` 生成り / `w` 灰 / `K` 墨 / `E` 白 / `P` 桃 / `R` 朱 / `G` 金。`.` と未定義は透明。

## その他

- `nenga info <file>` で中身を表示
- `nenga pack <art.txt> <out.nenga> --to X --from Y --msg TEXT` で作る
- `nenga open <file> --to 名前 --raw` で宛名を差し替えて一気に表示
- 古い Windows コンソールだと 24bit カラーが出ない。Windows Terminal を使う
