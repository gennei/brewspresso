# brewspresso

**ひと息を、一滴ずつ。Coffee as Code.**

**brewspressoは、コーヒーを `deploy` するジョークCLIです。** 名前とコマンド構成は、Amazon ECSのデプロイツール [kayac/ecspresso](https://github.com/kayac/ecspresso) に着想を得ています。

レシピをYAMLに書くと、ハンドドリップ、エスプレッソ、エアロプレスの目標量と手順を、ターミナルのタイマーで案内します。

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
| `init` | レシピのYAMLを新規作成。`--method` で方式を選択 |
| `verify` | YAMLとレシピの妥当性を検証 |
| `plan` | 抽出の手順、時刻、目標量を表示 |
| `deploy` | 実時間のタイマーで抽出を案内 |
| `deploy --manual` | Enterで各工程を進める |
| `deploy --animate` | 抽出方式に合ったドット絵を表示 |

別のレシピを使う場合は、コマンドの後に `--config` を指定します。

```sh
./bin/brewspresso verify --config examples/brewspresso.yml
./bin/brewspresso plan --config examples/brewspresso.yml
./bin/brewspresso deploy --config examples/brewspresso.yml --manual
```

### エスプレッソとエアロプレスを試す

同梱の設定例を使えば、初期化せずに試せます。`plan` で手順を確認してから `deploy` を実行してください。

```sh
./bin/brewspresso plan --config examples/espresso.yml
./bin/brewspresso deploy --animate --manual --config examples/espresso.yml

./bin/brewspresso plan --config examples/aeropress.yml
./bin/brewspresso deploy --animate --config examples/aeropress.yml
```

自分のレシピを作る場合は `init --method espresso --config espresso.yml` または `init --method aeropress --config aeropress.yml` を実行します。`--method` を省くと4:6です。`verify`、`plan`、`deploy` はYAMLの `method` を読み取ります。

| 方式 | 標準設定 | タイマーの流れ |
|---|---|---|
| 4:6 | 豆20g、お湯300g | 5投と湯落ち待ち。3分45秒が目安 |
| エスプレッソ | 豆18g、カップの抽出量36g、93°C | ショット開始から30秒が目安。実測で36gに達したらマシンを止める |
| エアロプレス | 豆17g、お湯200g、85°C | 正立式。注湯・撹拌の準備15秒、蒸らし60秒、プレス30秒 |

エスプレッソの `--manual` は、最初のEnterで時間計測を開始し、カップの目標量に達してマシンを止めたら再度Enterで終えます。マシンやスケールは手元で操作します。標準値の参考は [La Marzoccoの抽出比率ガイド](https://www.lamarzocco.com/il/en/using-espresso-brew-ratios/) です。

エアロプレスは、フィルターを付けた本体を丈夫なカップの上に正立させて使います。注いで軽く混ぜ、プランジャーを差し込んでから蒸らします。`--manual` では準備、蒸らし、プレス、完了を各Enterで進めます。容量はお使いの器具に合わせてください。手順の参考は [AeroPress公式ガイド](https://aeropress.com/pages/how-to-use) です。湯量と各工程の時間はbrewspresso用に設定しています。

### 4:6の自動進行と手動進行

`deploy` は実行直後に最初の注湯を案内します。以後は設定した間隔で進み、経過時間・累計目標・残り時間を表示します。

`deploy --manual` は最初の注湯前にも待機します。Enterを押して注ぎ始め、湯落ちの状態に合わせて次の工程へ進んでください。標準レシピでは5回の注湯と最後の湯落ち確認で、合計6回のEnterを使います。Enterの先行入力はせず、その工程に進むときに押してください。

どちらも `Ctrl+C` で中止できます。CLIには一時停止機能がありません。Macのスリープを防ぎたい場合は、次のように起動できます。

```sh
caffeinate -i ./bin/brewspresso deploy
```

ヘルプは `--help`。終了コードは成功 `0`、設定・実行エラー `1`、引数エラー `2`、中断 `130` です。手動入力が途中で閉じられた場合は未完了エラーになります。

### ターミナルにドット絵を表示する

```sh
./bin/brewspresso deploy --animate --config examples/brewspresso.yml
```

4:6はケトルとドリッパー、エスプレッソはマシンとデミタス、エアロプレスは筒と動くプランジャーを描きます。絵の下に現在の指示、目標量、次の工程までの時間を表示します。絵の液面はタイマーに連動した演出です。`--manual` と併用できます。

終了・中断すると元の画面に戻り、それまでの手順が残ります。出力をファイルやパイプに送る場合は通常表示になります。

## 4:6の標準レシピ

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
| `method` | `"4:6"` / `espresso` / `aeropress` |
| `beans.weight` | 豆量。1〜1000g |
| `water.ratio` | 4:6の湯量÷豆量。1〜100 |
| `water.temperature` | 案内用の水温。1〜100°C |
| `profile.balance`, `profile.strength` | 4:6の味のプリセット |
| `timing.interval` | 4:6の注湯間隔。`45s` などの時間表記で1ms〜10分。省略時45秒 |
| `timing.drawdown` | 4:6の最後の待機時間。0秒〜30分。省略時45秒 |
| `espresso.yield_ratio` | カップの抽出量÷豆量。0.5〜10 |
| `espresso.duration` | ショット時間の目安。1ms〜10分 |
| `water.weight` | エアロプレスに注ぐ湯量。1〜500gの入力範囲内で器具の容量を守る |
| `aeropress.prepare`, `aeropress.steep`, `aeropress.press` | 注湯と撹拌の準備、蒸らし、プレスの目安。1ms〜10分（蒸らしは30分まで） |
| `beans.origin`, `beans.roast`, `beans.grind`, `dripper` | 任意のメモ。`dripper` は4:6用 |

上記はCLIの入力範囲であり、推奨する抽出範囲ではありません。

CLIは未知のキー、重複キー、複数のYAML文書、不正な数値を拒否します。湯量と抽出量は0.1g単位です。4:6では各回の端数を配分して合計を総湯量に一致させます。

## 開発

```text
cmd/brewspresso/   CLIの起動処理
internal/config/  YAMLの読み込みと検証
internal/recipe/  方式ごとのレシピと手順の計算
internal/brewer/  タイマーとドット絵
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
