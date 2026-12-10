#!/usr/bin/env bash
# Prepara una instancia nueva de Lightsail (Ubuntu) para Hilo. Se corre una sola
# vez, con sudo, desde una copia de este directorio:
#
#   scp -r deploy ubuntu@TU_IP:/tmp/
#   ssh ubuntu@TU_IP 'sudo bash /tmp/deploy/provision.sh'
#
# Es idempotente: volver a correrlo no rompe nada.
set -euo pipefail

if [[ $EUID -ne 0 ]]; then
	echo "Córrelo con sudo." >&2
	exit 1
fi

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
arch="$(dpkg --print-architecture)"

echo "==> Swap de 2 GB"
# La caja de 1 GB corre seis procesos. El swap no los acelera, pero evita que el
# kernel mate la aplicación en el primer pico de memoria.
if [[ ! -f /swapfile ]]; then
	fallocate -l 2G /swapfile
	chmod 600 /swapfile
	mkswap /swapfile
	swapon /swapfile
	echo '/swapfile none swap sw 0 0' >>/etc/fstab
	# Con poca RAM conviene que el kernel use el swap antes de quedarse sin aire.
	sysctl -w vm.swappiness=20
	echo 'vm.swappiness=20' >/etc/sysctl.d/99-hilo.conf
fi

echo "==> Paquetes base"
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq curl ca-certificates gnupg rsync sqlite3 ufw unattended-upgrades

echo "==> Parches de seguridad automáticos"
dpkg-reconfigure -f noninteractive unattended-upgrades

echo "==> Cortafuegos"
# El cortafuegos de Lightsail ya filtra en la consola de AWS; este es la segunda
# reja, por si alguien abre un puerto ahí sin pensarlo.
ufw allow 22/tcp
ufw allow 80/tcp
ufw allow 443/tcp
ufw --force enable

echo "==> Caddy"
if ! command -v caddy >/dev/null; then
	curl -fsSL https://dl.cloudsmith.io/public/caddy/stable/gpg.key |
		gpg --batch --yes --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
	curl -fsSL https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt |
		tee /etc/apt/sources.list.d/caddy-stable.list >/dev/null
	apt-get update -qq
	apt-get install -y -qq caddy
fi

echo "==> Litestream"
if ! command -v litestream >/dev/null; then
	tag="$(curl -fsSL https://api.github.com/repos/benbjohnson/litestream/releases/latest |
		grep -o '"tag_name": *"[^"]*"' | head -1 | cut -d'"' -f4)"
	# El nombre del archivo no es el del tag: va sin la "v", y llama x86_64 a lo
	# que dpkg llama amd64. Equivocarse en cualquiera de las dos da un 404.
	case $arch in
	amd64) asset_arch=x86_64 ;;
	*) asset_arch="$arch" ;;
	esac
	curl -fsSL -o /tmp/litestream.deb \
		"https://github.com/benbjohnson/litestream/releases/download/${tag}/litestream-${tag#v}-linux-${asset_arch}.deb"
	dpkg -i /tmp/litestream.deb
	rm -f /tmp/litestream.deb
fi

echo "==> Usuario y directorios"
id -u hilo >/dev/null 2>&1 || useradd --system --home /srv/hilo --shell /usr/sbin/nologin hilo
install -d -o hilo -g hilo -m 755 /srv/hilo /srv/hilo/storage
# La base de datos vive fuera del directorio del código, para que un despliegue
# que reemplace la aplicación no pueda tocarla.
install -d -o hilo -g hilo -m 750 /var/lib/hilo
# Del usuario con el que corre Caddy, no de root: el Caddyfile escribe un log por
# nombre, y sobre un directorio de root el servicio no puede ni crear el archivo.
install -d -o caddy -g caddy -m 755 /var/log/caddy

echo "==> Configuración"
install -m 644 "$here/systemd/"*.service /etc/systemd/system/
install -d -m 755 /etc/systemd/system/litestream.service.d
install -m 644 "$here/systemd/litestream.service.d/env.conf" \
	/etc/systemd/system/litestream.service.d/env.conf
install -m 644 "$here/litestream.yml" /etc/litestream.yml
if [[ ! -f /etc/caddy/Caddyfile.hilo ]]; then
	install -m 644 "$here/Caddyfile" /etc/caddy/Caddyfile.hilo
	echo "    Copiado a /etc/caddy/Caddyfile.hilo — pon tus dominios y muévelo a /etc/caddy/Caddyfile"
fi
if [[ ! -f /etc/default/litestream ]]; then
	cat >/etc/default/litestream <<'EOF'
# Credenciales de R2 para Litestream. Las mismas que usa la aplicación.
R2_ENDPOINT=
R2_BACKUPS_BUCKET=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
EOF
	chmod 600 /etc/default/litestream
	echo "    Creado /etc/default/litestream — llénalo antes de arrancar litestream"
fi
if [[ ! -f /srv/hilo/.env ]]; then
	install -o hilo -g hilo -m 600 /dev/null /srv/hilo/.env
	echo "    Creado /srv/hilo/.env vacío — llénalo con las variables de producción"
fi

systemctl daemon-reload

cat <<'EOF'

==> Listo. Falta lo que solo tú puedes poner:

  1. /srv/hilo/.env                 variables de producción (mira docs/deploy.md)
  2. /etc/caddy/Caddyfile           tus dos dominios
  3. /etc/default/litestream        credenciales de R2

Después, desde tu máquina: ./deploy/deploy.sh ubuntu@TU_IP
EOF
