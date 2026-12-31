# nenga

年賀状を `.nenga` という独自のバイナリファイルにして、専用のエンジンで開いて見るやつ。2027年の未年向けに羊の絵が入ってる。エンジンは Go 製の単一バイナリで、Windows と Linux で動く。

```
nenga open 2027.nenga
```

`nenga demo` で見本が作れる。ビルドは `go build -o nenga .`。
