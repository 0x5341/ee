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
