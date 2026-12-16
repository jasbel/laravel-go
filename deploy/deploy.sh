#!/usr/bin/env bash
# Despliega Hilo desde tu máquina a la instancia de Lightsail.
#
#   ./deploy/deploy.sh ubuntu@TU_IP
#
# Todo se compila acá. En la caja de 1 GB, vite build se queda sin memoria, así
# que allá solo llegan los artefactos ya hechos.
#
# Esto despliega la API y el backoffice. La vitrina vive en Cloudflare y se
# despliega aparte, con `npm --prefix vitrina run deploy`.
set -euo pipefail

# npm reenvía el «--» de `npm run deploy -- usuario@servidor` tal cual, y entonces
# el servidor pasa a ser «--».
if [[ ${1:-} == -- ]]; then
	shift
fi

target="${1:-}"
if [[ -z $target ]]; then
	echo "Uso: $0 usuario@servidor" >&2
	exit 1
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

source "$root/deploy/ssh.sh"

echo "==> Arquitectura del servidor"
wait_for_server "$target" || exit 1
# Compilar para la arquitectura equivocada da un "cannot execute binary file"
# después de haber subido 56 MB, así que se pregunta antes.
#
# Este es además el primer ssh del despliegue, así que es acá donde aparece una
# llave mal configurada.
if ! arch="$(run_ssh "$target" 'dpkg --print-architecture')"; then
	ssh_failed "$target"
	exit 1
fi
case $arch in
amd64 | arm64) ;;
*)
	echo "Arquitectura no contemplada: $arch" >&2
	exit 1
	;;
esac
echo "    $arch"

echo "==> Compilando la aplicación"
rm -rf .deploy
mkdir -p .deploy
# modernc.org/sqlite es Go puro, así que el binario sale estático y no depende
# de las bibliotecas que tenga el servidor.
GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o .deploy/app .

echo "==> Compilando los assets del backoffice"
npm run build

echo "==> Subiendo"
run_ssh "$target" 'rm -rf /tmp/hilo-deploy && mkdir -p /tmp/hilo-deploy'
# public/hot solo existe mientras corre el servidor de Vite: si viaja al
# servidor, el backoffice intenta pedirle los assets a tu portátil y se queda
# sin estilos ni JavaScript.
rsync -az --delete -e "$rsh" \
	--exclude hot \
	.deploy/app public \
	"$target:/tmp/hilo-deploy/"

echo "==> Instalando"
run_ssh "$target" 'sudo bash -euo pipefail -s' <<'REMOTE'
staging=/tmp/hilo-deploy

install -o hilo -g hilo -m 755 "$staging/app" /srv/hilo/app.new
rsync -a --delete "$staging/public/" /srv/hilo/public/
chown -R hilo:hilo /srv/hilo/public

# Las migraciones corren con el binario nuevo, antes de que atienda peticiones.
# --force, no -n: en producción el comando pregunta, y sin preguntas la respuesta
# por omisión es «no», así que un despliegue se instalaba sin migrar. Además es
# lo que crea la base la primera vez, cuando el archivo todavía no existe.
mv /srv/hilo/app.new /srv/hilo/app
sudo -u hilo env -C /srv/hilo /srv/hilo/app migrate --force

systemctl restart hilo-api hilo-worker hilo-scheduler
rm -rf "$staging"
REMOTE

echo "==> Comprobando"
run_ssh "$target" 'systemctl is-active hilo-api hilo-worker hilo-scheduler litestream caddy'

rm -rf .deploy
echo "==> Listo"
