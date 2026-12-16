#!/usr/bin/env bash
# Sube el entorno de producción a la instancia de Lightsail y reinicia los
# servicios, que es lo único que hace que la aplicación lo vuelva a leer.
#
#   ./deploy/env.sh ubuntu@TU_IP          # pregunta antes de reemplazar
#   ./deploy/env.sh ubuntu@TU_IP -y       # sin preguntar, para un script
#
# El archivo que viaja es .env.produccion de esta carpeta: la copia local de lo
# que vive en /srv/hilo/.env. No toca el código ni las migraciones; para eso
# está deploy.sh.
set -euo pipefail

# npm reenvía el «--» de `npm run deploy:env -- usuario@servidor` tal cual, y
# entonces el servidor pasa a ser «--».
if [[ ${1:-} == -- ]]; then
	shift
fi

target="${1:-}"
assume_yes="${2:-}"
if [[ -z $target ]]; then
	echo "Uso: $0 usuario@servidor [-y]" >&2
	exit 1
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$root"

source "$root/deploy/ssh.sh"

local_env=.env.produccion
if [[ ! -f $local_env ]]; then
	echo "No existe $local_env. Es la copia local de /srv/hilo/.env." >&2
	exit 1
fi

# Un .env de producción sin APP_KEY, o con el entorno de desarrollo, deja la
# aplicación sin arrancar o con el depurador abierto al público.
value() { sed -n "s/^$1=//p" "$local_env" | tail -1; }
if [[ -z $(value APP_KEY) ]]; then
	echo "$local_env no trae APP_KEY. Genérala con 'go run . key:generate' antes de subirla." >&2
	exit 1
fi
if [[ $(value APP_ENV) != production ]]; then
	echo "$local_env dice APP_ENV=$(value APP_ENV), y esto va a producción." >&2
	exit 1
fi

echo "==> Comparando con el servidor"
wait_for_server "$target" || exit 1
remote_env="$(mktemp)"
trap 'rm -f "$remote_env"' EXIT
status=0
run_ssh "$target" 'sudo cat /srv/hilo/.env 2>/dev/null' >"$remote_env" || status=$?
if ((status != 0)); then
	# 255 es con lo que ssh avisa de sus propios fallos —no entró—, y cualquier
	# otro código viene del comando de allá, que sí entró y no pudo leer.
	if ((status == 255)); then
		ssh_failed "$target"
	else
		echo "No se pudo leer /srv/hilo/.env." >&2
	fi
	exit 1
fi

if [[ ! -s $remote_env ]]; then
	echo "    El servidor no tiene ningún .env todavía: se instala entero."
else
	# Solo se nombran las claves. Los valores son secretos y no se imprimen.
	changes="$(awk -F= '
		{ sub(/\r$/, "") }
		/^[[:space:]]*#/ || !/=/ { next }
		{ key = $1; gsub(/[[:space:]]/, "", key); value = substr($0, index($0, "=") + 1) }
		FNR == NR { before[key] = value; next }
		{ after[key] = value }
		END {
			for (key in after) {
				if (!(key in before)) print "  + " key " (nueva)"
				else if (before[key] != after[key]) print "  ~ " key " (cambia de valor)"
			}
			for (key in before) if (!(key in after)) print "  - " key " (desaparece)"
		}
	' "$remote_env" "$local_env" | sort)"

	if [[ -z $changes ]]; then
		echo "    El servidor ya tiene este entorno. Nada que subir."
		exit 0
	fi
	echo "$changes"
fi

# Litestream lee las credenciales de R2 de su propio archivo, así que cambiarlas
# acá solo arregla la mitad.
if grep -q '^R2_' <<<"${changes:-}"; then
	echo "    Ojo: las credenciales de R2 también viven en /etc/default/litestream."
fi

if [[ $assume_yes != -y ]]; then
	read -rp "Reemplazar /srv/hilo/.env y reiniciar los servicios? [s/N] " answer
	[[ $answer == [sS] ]] || { echo "Cancelado."; exit 1; }
fi

echo "==> Subiendo"
# umask 077 para que el archivo no pase ni un instante legible por toda la caja.
run_ssh "$target" 'umask 077 && cat > /tmp/hilo.env' <"$local_env"

echo "==> Instalando y reiniciando"
run_ssh "$target" 'sudo bash -euo pipefail -s' <<'REMOTE'
install -o hilo -g hilo -m 600 /tmp/hilo.env /srv/hilo/.env
rm -f /tmp/hilo.env
systemctl restart hilo-api hilo-worker hilo-scheduler
REMOTE

echo "==> Comprobando"
run_ssh "$target" 'systemctl is-active hilo-api hilo-worker hilo-scheduler'
if url="$(value APP_URL)" && [[ -n $url ]]; then
	curl -fsS -o /dev/null -w "    $url/up -> %{http_code}\n" "$url/up"
fi

echo "==> Listo"
