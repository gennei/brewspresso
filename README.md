# brewspresso

**ひと息を、一滴ずつ。Coffee as Code.**

brewspressoは、4:6メソッドでコーヒーを淹れるためのGo CLIです。豆の量と好みの味わいから、各回の注湯量と累計目標を計算します。

レシピはYAMLで管理し、ターミナルで注湯のタイミングと累計目標を確認できます。

> A declarative coffee deployment tool.
> Stop brewing manually. Start deploying coffee.

## 使い方

Go 1.22以降が必要です。初回ビルド時は、YAMLライブラリの取得にネット接続を使用します。MacではApple Silicon・Intelともに、以下の手順でビルドできます。

リポジトリのルートで実行します。

```sh
go build -o bin/brewspresso ./cmd/brewspresso
./bin/brewspresso init
./bin/brewspresso verify
./bin/brewspresso plan
./bin/brewspresso deploy
```

`init` は現在のフォルダーに `brewspresso.yml` を作成します。すでに設定ファイルがある場合は上書きせずエラーになるため、`verify` から進めてください。

| コマンド | できること |
|---|---|
| `init` | 標準レシピのYAMLを新規作成 |
| `verify` | YAMLとレシピの妥当性を検証 |
| `plan` | 注湯時刻・注湯量・累計目標を表示 |
| `deploy` | 実時間のタイマーで抽出を案内 |
| `deploy --manual` | Enterで各注湯と最後の湯落ち確認を進行 |

別のレシピを使う場合は、コマンドの後に `--config` を指定します。

```sh
./bin/brewspresso verify --config examples/brewspresso.yml
./bin/brewspresso plan --config examples/brewspresso.yml
./bin/brewspresso deploy --config examples/brewspresso.yml --manual
```

### 自動進行と手動進行

`deploy` は実行直後に最初の注湯を案内します。以後は設定した間隔で進み、経過時間・累計目標・残り時間を表示します。

`deploy --manual` は最初の注湯前にも待機します。Enterを押して注ぎ始め、湯落ちの状態に合わせて次の工程へ進んでください。標準レシピでは5回の注湯と最後の湯落ち確認で、合計6回のEnterを使います。Enterの先行入力はせず、その工程に進むときに押してください。

どちらも `Ctrl+C` で中止できます。CLIには一時停止機能がありません。Macのスリープを防ぎたい場合は、次のように起動できます。

```sh
caffeinate -i ./bin/brewspresso deploy
```

ヘルプは `--help`。終了コードは成功 `0`、設定・実行エラー `1`、引数エラー `2`、中断 `130` です。手動入力が途中で閉じられた場合は未完了エラーになります。

## 標準レシピ

豆 **20g**、お湯 **300g**、比率 **1:15**。V60・粗挽き・92°Cを初期設定にした、甘さ重視のレシピです。

| 注ぎ始め | 今回注ぐ量 | スケールの累計目標 |
|---|---:|---:|
| 00:00 | 50g | 50g |
| 00:45 | 70g | 120g |
| 01:30 | 60g | 180g |
| 02:15 | 60g | 240g |
| 03:00 | 60g | 300g |

最初の2投で総湯量の40%、残りの注湯で60%を使います。注湯間隔は**注ぎ始めから次の注ぎ始めまで**。最後の注湯から45秒を湯落ちの待機目安とし、標準の終了目安は **03:45** です。

器具とお湯を準備し、スケールを0gにしてから始めてください。注湯ごとにスケールをリセットせず、表示される累計目標まで注ぎます。表示する湯量は目標値です。最後の湯落ちは目で確認してください。

### 好みに合わせる

| 設定 | 選択肢 | 総湯量300gの場合 |
|---|---|---|
| 味のバランス | 甘さ / `sweet` | 最初の2投を50g・70gに |
| | バランス / `balanced` | 最初の2投を60g・60gに |
| | 酸味 / `acidic` | 最初の2投を70g・50gに |
| 濃さ | 軽め / `light` | 残り180gを2投に分割 |
| | ふつう / `standard` | 残り180gを3投に分割 |
| | 濃いめ / `strong` | 残り180gを4投に分割 |

これらはbrewspressoのプリセットです。豆や挽き目、器具によって味わいは変わるので、好みの一杯に合わせて調整してください。

## YAMLでレシピを管理する

```yaml
method: "4:6"
beans:
  origin: Ethiopia
  roast: light
  weight: 20
  grind: coarse
water:
  ratio: 15
  temperature: 92
profile:
  balance: sweet
  strength: standard
dripper: V60
timing:
  interval: 45s
  drawdown: 45s
```

総湯量は `beans.weight × water.ratio` です。設定例は [examples/brewspresso.yml](examples/brewspresso.yml) にあります。

| キー | 内容・入力範囲 |
|---|---|
| `method` | `"4:6"` |
| `beans.weight` | 豆量。1〜1000g |
| `water.ratio` | 湯量÷豆量。1〜100 |
| `water.temperature` | 案内用の水温。1〜100°C |
| `profile.balance` | `sweet` / `balanced` / `acidic` |
| `profile.strength` | `light` / `standard` / `strong` |
| `timing.interval` | 注湯間隔。`45s` などの時間表記で1ms〜10m。省略時45s |
| `timing.drawdown` | 最後の注湯後の待機時間。0s〜30m。省略時45s |
| `beans.origin`, `beans.roast`, `beans.grind`, `dripper` | 任意のメモ。注湯量の計算には影響しません |

上記はCLIの入力範囲であり、推奨する抽出範囲ではありません。

CLIは未知のキー、重複キー、複数のYAML文書、不正な数値を拒否します。総湯量と最初の40%は0.1g単位に丸め、残りの端数を配分して合計を一致させます。

## 開発

```text
cmd/brewspresso/   CLIの起動処理
internal/config/  YAMLの読み込みと検証
internal/recipe/  4:6レシピの計算
internal/brewer/  注湯タイマー
internal/cli/     コマンド処理
examples/         YAML設定例
```

リポジトリのルートで検証できます。

```sh
go test -race -cover ./...
go vet ./...
```

レシピの全9プロファイル、端数配分、入力検証、タイマーの進行・中断などを検証しています。

現在はレシピの作成・検証・抽出ガイドに対応しています。抽出履歴、レシピの差分比較、ロールバックは未実装です。
