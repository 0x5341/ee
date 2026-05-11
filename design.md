# modal file editor
モーダルエディタで、オールインワンな物を実装したい。
tuiエディタだが、描画部分とエンジン部分を分離したい。
描画部分は初期はbubbletea v2を利用するが、いずれは独自のものに置き換えたい。
単体バイナリで実装したい。（外部依存せず、cgoにも依存しない）

## モード
- insert mode (default)
- edit mode (選択、一括変更など)
- ui mode (ui操作のモード)
基本的にはmouseを使わず、キーボードのみで操作したい。
また、insert modeを組み込みとし、その他はプラグインで実装する形としたい。

## 設定
基本的には~/.config/ee/config.tomlで設定をする
~/.config/ee/plugin/wasmにwasmプラグインを置く。
~/.config/ee/plugin/luaにluaプラグインを置く。

## プラグイン
wasmプラグインとluaプラグイン、golang interfaceを実装したネイティブプラグインの三種を実装する。
ネイティブプラグインは組み込み用途で、疎結合を保つために利用する。
ネイティブプラグインにするかの切り分けは後で行う。
wasmプラグインはextismを利用したい。
luaはshopifyのlua実装を利用する。

## treesitter
cのtreesitterをgoに移植することで実装したい。
wasm treesitterのみ対応し、.soのtreesitter文法はebitengine/puregoを利用して対応するが、優先度は低い。
wasmはembed.FSを利用してバイナリの中に保存し、そこからロードする。

## keybinding(最小実装)
- insert
  - <esc> -> edit mode
- edit mode
  - i -> insert mode
  - <leader>u -> ui mode
- ui mode
  - ctrl-q -> quit

## 具体化計画（MVP基準）
### 確定方針
- MVP範囲は `insert/edit/ui + 最小キーバインド + ファイル保存/終了` とする。
- 初期サポートOSは Linux / macOS / Windows。
- 単体バイナリ・cgo非依存を維持する。
- Insert mode は組み込みで常に利用可能にし、他モード機能はプラグイン拡張可能な構造にする。
- プラグインは Native 先行で実装し、WASM（Extism）/Lua（Shopify Lua）は後続で統合する。
- treesitter は MVP対象外とし、後続フェーズで WASM grammar（embed.FS）から段階導入する。

### アーキテクチャ方針
- Engine（編集状態・モード遷移・コマンド実行）と Renderer（描画・入力受理）を明確分離する。
- Bubble Tea v2 は Renderer アダプタとして閉じ込め、将来の独自Renderer置換時に Engine を再利用可能にする。
- Plugin API はランタイム差分を吸収する共通契約（コマンド登録、イベントフック、エラー通知）を先に定義する。
- 設定は `~/.config/ee/config.toml` を基点に、`~/.config/ee/plugin/{wasm,lua}` の探索順と失敗時ポリシーを固定する。

## 実装ステップ（15）
1. リポジトリ初期構成として `cmd/ee` と `internal` の責務分割を確定する。
2. Engineコアの基本型（EditorState, Buffer, Cursor, Mode）を定義する。
3. モード状態機械を実装し、insert/edit/ui の遷移ルールを固定する。
4. 最小キーバインド解決器を実装し、`Esc`/`i`/`<leader>u`/`Ctrl-q` を反映する。
5. ファイル読込・保存のI/O層を実装し、Bufferと接続する。
6. Rendererインターフェース（描画要求・入力イベント）を定義する。
7. Bubble Tea v2 アダプタを作成し、Rendererインターフェースへ接続する。
8. 起動シーケンス（設定読込→プラグイン探索→エディタ初期化→描画開始）を実装する。
9. `config.toml` スキーマとデフォルト値を定義し、設定ローダーを実装する。
10. NativeプラグインAPIを定義し、コマンド登録とモード拡張の最小実装を行う。
11. プラグインロード失敗時のエラー方針（ログ/通知/継続可否）を実装する。
12. Insert mode組み込み保証（プラグイン不在でも編集可能）をテストで固定する。
13. 単体バイナリ・cgo非依存ビルドのCIチェックを追加する。
14. クロスプラットフォーム（Linux/macOS/Windows）の入力・終了動作差分を吸収する。
15. 後続フェーズ仕様として WASM/Lua プラグイン統合と treesitter 導入計画を別章で確定する。
