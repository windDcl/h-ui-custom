# Docker Deployment

This repository builds a self-contained H-UI image. The image includes the
compiled frontend, compiled Go backend, and a first-start entrypoint that can
generate a self-signed certificate for Hysteria2.

## Ports

Open these inbound ports on the server and cloud security group:

```text
TCP 19867
UDP 443
TCP 22
```

## Quick Start

On a new server:

```bash
apt update
apt install -y docker.io docker-compose-plugin curl git
systemctl enable --now docker

git clone <this-repo-url> h-ui-custom
cd h-ui-custom
cp .env.example .env
```

Edit `.env` and set:

```text
SUBSCRIPTION_PUBLIC_HOST=SERVER_PUBLIC_IP
```

Then start:

```bash
docker compose up -d --build
```

Or use the helper script:

```bash
./docker/deploy-node.sh SERVER_PUBLIC_IP
```

Open:

```text
http://SERVER_PUBLIC_IP:19867
```

Create users in H-UI after the service is running.

## Defaults

The Docker defaults are:

```text
Panel: TCP 19867
Hysteria2: UDP 443
TLS: self-signed cert at /h-ui/bin/selfsigned.crt
SNI: bing.com
Client certificate verification: skipped by generated subscriptions
```

`HYSTERIA2_AUTO_CONFIG=1` writes a default Hysteria2 server config only when
the database has no Hysteria2 config yet. Set `HYSTERIA2_FORCE_CONFIG=1` only
when you intentionally want `.env` to overwrite the panel's Hysteria2 config on
restart.

Data is stored under:

```text
./h-ui-data/bin
./h-ui-data/data
./h-ui-data/export
./h-ui-data/logs
```

Back up `./h-ui-data` if you want to preserve users, traffic counters, and
certificates.

## Subscription URLs

The account list page has two copy buttons:

```text
Clash        -> /hui/sub/clash/CONNECTION_PASSWORD
Shadowrocket -> /hui/sub/shadowrocket/CONNECTION_PASSWORD
```

Shadowrocket receives a plaintext `hysteria2://` link. Clash receives YAML with
`skip-cert-verify: true`.

## Updating

Pull or copy the new source, then run:

```bash
docker compose up -d --build
```

The bind-mounted `./h-ui-data` directory is preserved.
