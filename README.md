# nenga

## 導入

`dist/` から使う OS のバイナリを取ってくる。

- Windows: `dist/nenga.exe`
- Linux (x86_64): `dist/nenga-linux-amd64`
- Linux (arm64): `dist/nenga-linux-arm64`

Linux では実行権限を付ける。

```
chmod +x nenga-linux-amd64
./nenga-linux-amd64 demo 2027.nenga --to ソフ研 --from れるらて
./nenga-linux-amd64 open 2027.nenga
```

Windows はダウンロードした `nenga.exe` をフォルダに置き、そのフォルダでターミナルを開いて実行する。

```
.\nenga.exe demo 2027.nenga --to ソフ研 --from れるらて
.\nenga.exe open 2027.nenga
```

コマンドプロンプトなら先頭の `.\` を付けずに `nenga.exe demo 2027.nenga --to ソフ研 --from れるらて` と書く。色が正しく出ないときは Windows Terminal を使う。

ソースからビルドするなら Go を入れて `go build -o nenga .`。
