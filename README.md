# arw2i

GitLab CI の OIDC トークンを使って AWS IAM ロールを引き受け、一時クレデンシャルをシェル環境へ出力する CLI です。

`aws sts assume-role-with-web-identity` と `jq` の組み合わせを、単一バイナリで置き換えることを目的としています。GitHub Actions 向けの公式 Action が整っているのに対し、GitLab CI では同等の軽量ツールが少ないため、GitLab 前提で設計しています。

## arw2i が必要な場合

GitLab CI から AWS を使うだけなら、まず arw2i が本当に要るか確認してください。

- ツールが aws-cli 自体、あるいは web identity token に対応した AWS SDK を使っているなら、JWT をファイルに書き出して `AWS_ROLE_ARN` / `AWS_WEB_IDENTITY_TOKEN_FILE` に渡すだけで解決でき、arw2i は不要です。
- arw2i が要るのは、静的な `AWS_ACCESS_KEY_ID` / `AWS_SECRET_ACCESS_KEY` / `AWS_SESSION_TOKEN` の 3 変数しか受け付けないツールを使う場合です。この 3 変数を作るために aws-cli + jq を用意する代わりに、単一バイナリで済ませます。

## できること

- GitLab CI の `id_tokens` から渡された JWT で `AssumeRoleWithWebIdentity` を実行
- `aws-cli` / `jq` なしで一時クレデンシャルを取得
- `export $(arw2i)` でシェルへクレデンシャルを読み込み
- linux/amd64・linux/arm64 向けバイナリを GitHub Releases で配布

## 動作の流れ

```mermaid
sequenceDiagram
    participant Job as GitLab CI Job
    participant arw2i as arw2i
    participant STS as AWS STS

    Job->>Job: id_tokens で JWT を取得
    Job->>arw2i: ROLE_ARN / GITLAB_OIDC_TOKEN 等
    arw2i->>STS: AssumeRoleWithWebIdentity
    STS-->>arw2i: 一時クレデンシャル
    arw2i-->>Job: AWS_ACCESS_KEY_ID=... 形式で出力
    Job->>Job: export $(arw2i)
```

## クイックスタート

### 1. AWS 側の準備

GitLab の OIDC プロバイダーと、信頼ポリシー付き IAM ロールを用意してください。`id_tokens` の `aud` は IAM OIDC プロバイダーの Audience と一致させる必要があります。

### 2. `.gitlab-ci.yml`

```yaml
variables:
  ROLE_ARN: arn:aws:iam::123456789012:role/your-role
  ARW2I_VERSION: v0.1.0
  ARW2I_ARCH: linux-amd64  # arm64 runner の場合は linux-arm64

deploy:
  id_tokens:
    GITLAB_OIDC_TOKEN:
      aud: sts.amazonaws.com
  before_script:
    - curl -fsSL -o arw2i.tar.gz "https://github.com/ixbox/arw2i/releases/download/${ARW2I_VERSION}/arw2i-${ARW2I_ARCH}.tar.gz"
    - tar -xzf arw2i.tar.gz arw2i
    - chmod +x arw2i
    - export $(./arw2i)
  script:
    - aws sts get-caller-identity
```

バイナリをイメージやキャッシュに含めている場合は、最後の行だけで十分です。

```yaml
before_script:
  - export $(arw2i)
```

## インストール

### GitHub Releases から取得

| アーキテクチャ | アセット |
|----------------|----------|
| linux/amd64 | `arw2i-linux-amd64.tar.gz` |
| linux/arm64 | `arw2i-linux-arm64.tar.gz` |

各アセットには `.sha256` ファイルも添付されます。

```bash
curl -fsSL -o arw2i.tar.gz "https://github.com/ixbox/arw2i/releases/download/v0.1.0/arw2i-linux-amd64.tar.gz"
tar -xzf arw2i.tar.gz arw2i
chmod +x arw2i
```

チェックサムを検証する場合は、`.sha256` に記録された元のファイル名で取得して `sha256sum -c` を実行します（`-o` でリネームすると検証が失敗するため `-O` を使います）。

```bash
curl -fsSL -O "https://github.com/ixbox/arw2i/releases/download/v0.1.0/arw2i-linux-amd64.tar.gz"
curl -fsSL -O "https://github.com/ixbox/arw2i/releases/download/v0.1.0/arw2i-linux-amd64.tar.gz.sha256"
sha256sum -c arw2i-linux-amd64.tar.gz.sha256
```

### ソースからビルド

```bash
go build -o arw2i .
```

## 使い方

GitLab CI 上（`GITLAB_CI=true`）では、フラグなしで環境変数から設定を読み込みます。

### 基本的な利用（推奨）

ファイルに書き出して読み込む方式が安全です。`dotenv` 形式は値を適切にクォートするため、値にスペース等が混入してもシェルで壊れません。

```bash
arw2i --format dotenv --file .aws-creds.env
set -a && source .aws-creds.env && set +a
```

### 簡易利用

`export $(arw2i)` はワードスプリットに依存し、値にスペース等が含まれると壊れます。STS の認証情報は通常スペースを含まないため短命な CI ジョブでは実用上問題になりにくいですが、安全性を優先するなら上記のファイル方式を使ってください。

```bash
export $(arw2i)
```

デフォルトの出力は `export $(...)` 向けの 1 行形式です。

```
AWS_ACCESS_KEY_ID=... AWS_SECRET_ACCESS_KEY=... AWS_SESSION_TOKEN=...
```

### 環境変数

| 変数 | 必須 | 説明 |
|------|------|------|
| `ROLE_ARN` | はい | 引き受ける IAM ロール ARN |
| `GITLAB_OIDC_TOKEN` | はい* | `id_tokens` で取得した JWT（`AWS_ID_TOKEN` も可） |
| `ROLE_SESSION_NAME` | いいえ | STS セッション名の上書き |
| `AWS_ROLE_SESSION_NAME` | いいえ | 同上 |
| `AWS_REGION` | いいえ | STS 呼び出しリージョン |
| `AWS_DURATION_SECONDS` | いいえ | セッション有効期限（秒）。既定値は `3600` |

\* フラグ `--web-identity-token` で指定した場合は不要です。

> **注意**: arw2i はジョブ開始時に一度だけ STS を呼び出し、静的な認証情報を出力します。`AWS_DURATION_SECONDS`（既定 3600 秒）を超えて実行されるジョブでは、認証情報が途中で失効しても自動更新されません。長時間ジョブでは duration を長めに設定してください。

`GITLAB_CI=true` かつセッション名未指定時の既定値:

```
GitLabRunner-<CI_PROJECT_ID>-<CI_PIPELINE_ID>
```

別形式を使う場合は `ROLE_SESSION_NAME` を設定してください。

```yaml
variables:
  ROLE_SESSION_NAME: "ci-${CI_PIPELINE_ID}"
```

### フラグ

```text
  -role-arn string
        IAM role ARN to assume
  -web-identity-token string
        OIDC web identity token
  -role-session-name string
        STS role session name
  -region string
        AWS region for STS
  -duration-seconds int
        Session duration in seconds
  -web-identity-token-env string
        OIDC トークンの環境変数名（既定: GITLAB_OIDC_TOKEN）
  -format string
        出力形式: export, dotenv, json（既定: export）
  -file string
        標準出力の代わりにファイルへ書き込み
```

### 出力形式

| format | 用途 |
|--------|------|
| `export` | `export $(arw2i)` 向け（既定） |
| `dotenv` | `KEY=VALUE` を改行区切りで出力。`--file` と併用しやすい |
| `json` | AWS STS の Credentials 相当を JSON で出力 |

```bash
arw2i --format dotenv --file .aws-creds.env
set -a && source .aws-creds.env && set +a
```

## 開発

### テスト

```bash
go test ./...
```

### ローカル実行

GitLab CI 外では、3 つのフラグをすべて指定してください。

```bash
./arw2i \
  --role-arn "$ROLE_ARN" \
  --web-identity-token "$GITLAB_OIDC_TOKEN" \
  --role-session-name "local-test"
```

## リリース

`v*` タグを push すると GitHub Actions がテスト・ビルド・Release 公開を行います。

```bash
git tag v0.1.0
git push origin v0.1.0
```

## 置き換え例

### Before（aws-cli + jq）

```bash
CREDS=$(aws sts assume-role-with-web-identity \
  --role-arn "$ROLE_ARN" \
  --role-session-name "ci-${CI_PIPELINE_ID}" \
  --web-identity-token "$AWS_ID_TOKEN" \
  --query 'Credentials' --output json)
export AWS_ACCESS_KEY_ID=$(echo "$CREDS" | jq -r .AccessKeyId)
export AWS_SECRET_ACCESS_KEY=$(echo "$CREDS" | jq -r .SecretAccessKey)
export AWS_SESSION_TOKEN=$(echo "$CREDS" | jq -r .SessionToken)
```

### After

```bash
export $(arw2i)
```

### Before（printf パターン）

```bash
export $(printf "AWS_ACCESS_KEY_ID=%s AWS_SECRET_ACCESS_KEY=%s AWS_SESSION_TOKEN=%s" \
  $(aws sts assume-role-with-web-identity \
    --role-arn "${ROLE_ARN}" \
    --role-session-name "GitLabRunner-${CI_PROJECT_ID}-${CI_PIPELINE_ID}" \
    --web-identity-token "$GITLAB_OIDC_TOKEN" \
    --duration-seconds 3600 \
    --query 'Credentials.[AccessKeyId,SecretAccessKey,SessionToken]' \
    --output text))
```

### After

```bash
export $(arw2i)
```

## ライセンス

[MIT License](LICENSE)
