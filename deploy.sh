#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

host="${DEPLOY_HOST:-121.41.119.56}"
user="${DEPLOY_USER:-root}"
key="${DEPLOY_SSH_KEY:-$HOME/.ssh/id_ed25519_beisi_cicd}"
dest="/opt/easygeo/deploy"
image="easygeo:latest"
platform="linux/amd64"
app_port="3000"

if [[ ! -f "$key" ]]; then
  echo "找不到私钥：$key" >&2
  exit 1
fi

ssh_cmd=(ssh -i "$key" -o BatchMode=yes -o ConnectTimeout=20)
scp_cmd=(scp -i "$key" -o BatchMode=yes -o ConnectTimeout=20)
target="${user}@${host}"

echo "在本机构建 ${image}（${platform}）"
docker build --platform "$platform" -t "$image" .

echo "连接 ${target}"
"${ssh_cmd[@]}" "$target" "mkdir -p '${dest}'"

if "${ssh_cmd[@]}" "$target" "test -f '${dest}/.env'"; then
  echo "服务器已有 .env，不覆盖"
else
  echo "写入服务器占位 .env"
  tmp="$(mktemp)"
  priv="$(mktemp)"
  pub="$(mktemp)"
  chmod 600 "$tmp" "$priv" "$pub"
  enc_key="$(python3 -c 'import secrets; print(secrets.token_hex(32))')"
  openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out "$priv" >/dev/null 2>&1
  openssl pkey -in "$priv" -pubout -out "$pub" >/dev/null 2>&1
  priv_b64="$(openssl pkey -in "$priv" -outform DER | base64 | tr -d '\n')"
  pub_b64="$(openssl pkey -pubin -in "$pub" -outform DER | base64 | tr -d '\n')"
  cat >"$tmp" <<EOF
SQLITE_PATH=/data/app.db
ENCRYPTION_KEY=${enc_key}
APP_HOST_PORT=${app_port}

# 支付宝占位。密钥是随机构造的，不能真正收款。之后换成应用私钥和支付宝公钥。
ALIPAY_APP_ID=2021000000000000
ALIPAY_PRIVATE_KEY=${priv_b64}
ALIPAY_PUBLIC_KEY=${pub_b64}
APP_PUBLIC_URL=https://geo.beisi.tech
ALIPAY_GATEWAY=https://openapi.alipay.com/gateway.do
EOF
  "${scp_cmd[@]}" "$tmp" "${target}:${dest}/.env"
  rm -f "$tmp" "$priv" "$pub"
  "${ssh_cmd[@]}" "$target" "chmod 600 '${dest}/.env'"
fi

echo "上传 docker-compose.yml"
"${scp_cmd[@]}" deploy/docker-compose.yml "${target}:${dest}/docker-compose.yml"

echo "传输镜像"
docker save "$image" | "${ssh_cmd[@]}" "$target" "docker load"

echo "启动"
"${ssh_cmd[@]}" "$target" "cd '${dest}' && docker compose --env-file .env -f docker-compose.yml up -d --remove-orphans"

echo "等待健康检查"
"${ssh_cmd[@]}" "$target" "for i in \$(seq 1 30); do if curl -fsS http://127.0.0.1:${app_port}/healthz; then echo; exit 0; fi; sleep 2; done; echo '健康检查失败' >&2; docker compose --env-file '${dest}/.env' -f '${dest}/docker-compose.yml' logs --tail 80 app; exit 1"

"${ssh_cmd[@]}" "$target" "cd '${dest}' && docker compose --env-file .env -f docker-compose.yml ps"
