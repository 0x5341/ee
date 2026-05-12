# ee (MVP)

`ee` はモーダルな単体バイナリ志向エディタのMVP実装です。  
現在は Engine と Renderer を分離し、Renderer は Bubble Tea v2 アダプタで動作します。

## 現在のMVP範囲

- モード: `insert` / `edit` / `ui`
- キーバインド:
  - insert: `Esc` -> edit
  - edit: `i` -> insert
  - edit: `<leader>u` -> ui（leader 初期値は Space）
  - ui: `Ctrl+Q` -> 終了
- ファイル:
  - 起動時に単一ファイルを読み込み（存在しない場合は新規バッファとして扱う）
  - 保存機能（内部コマンド）あり
  - 保存キーバインドはMVP対象外
- 設定:
  - `~/.config/ee/config.toml`
  - `leader_key = "space"`（または1文字）
- プラグイン探索（MVP基盤）:
  - `~/.config/ee/plugin/wasm` (`.wasm`)
  - `~/.config/ee/plugin/lua` (`.lua`)

## 使い方

```bash
go run ./cmd/ee [file]
```

`[file]` を指定するとそのファイルを開きます。  
未存在ファイルを指定した場合は空バッファで開始します。
