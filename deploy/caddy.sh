#!/usr/bin/env bash
# Sube deploy/Caddyfile a la instancia de Lightsail y recarga Caddy.
#
#   ./deploy/caddy.sh ubuntu@TU_IP          # muestra la diferencia y pregunta
#   ./deploy/caddy.sh ubuntu@TU_IP -y       # sin preguntar, para un script
#
# Un Caddyfile roto tumba los tres dominios a la vez, así que va aparte de
# deploy.sh: se compara, se valida en el servidor con el binario que lo va a
# leer, y solo si es válido se instala. El reload no corta conexiones, y si
# Caddy rechaza la config nueva sigue sirviendo con la anterior.
set -euo pipefail

# npm reenvía el «--» de `npm run deploy:caddy -- usuario@servidor` tal cual.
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

local_caddyfile=deploy/Caddyfile
live=/etc/caddy/Caddyfile

echo "==> Comparando con el servidor"
wait_for_server "$target" || exit 1
remote_caddyfile="$(mktemp)"
trap 'rm -f "$remote_caddyfile"' EXIT
status=0
run_ssh "$target" "sudo cat $live 2>/dev/null || true" >"$remote_caddyfile" || status=$?
if ((status != 0)); then
	ssh_failed "$target"
	exit 1
fi

if cmp -s "$remote_caddyfile" "$local_caddyfile"; then
	echo "    El servidor ya tiene este Caddyfile. Nada que subir."
	exit 0
fi

# Lo que esté solo en el servidor (líneas «-») se pierde al instalar: si alguien
# lo editó allá, hay que pasarlo antes a deploy/Caddyfile.
diff -u --label "servidor: $live" --label "repo: $local_caddyfile" "$remote_caddyfile" "$local_caddyfile" || true
echo
echo "    Las líneas con «-» están solo en el servidor y se van a perder."

if [[ $assume_yes != -y ]]; then
	read -rp "Validar e instalar este Caddyfile y recargar Caddy? [s/N] " answer
	[[ $answer == [sS] ]] || { echo "Cancelado."; exit 1; }
fi

echo "==> Subiendo"
run_ssh "$target" 'cat > /tmp/Caddyfile.hilo' <"$local_caddyfile"

echo "==> Validando e instalando"
run_ssh "$target" 'sudo bash -euo pipefail -s' <<REMOTE
staged=/tmp/Caddyfile.hilo
trap 'rm -f "\$staged"' EXIT

chmod 644 "\$staged"

# Se valida antes de tocar el archivo en vivo: uno roto no llega a instalarse.
# Como el usuario caddy y no como root: validate abre los logs, y uno que no
# existía queda creado por root con 0600, así que el reload que sigue (que corre
# como caddy) falla con «permission denied» sin aplicar nada.
if ! sudo -u caddy caddy validate --adapter caddyfile --config "\$staged" >/tmp/caddy-validate.log 2>&1; then
	cat /tmp/caddy-validate.log >&2
	echo "El Caddyfile no es válido: el servidor sigue con el anterior." >&2
	exit 1
fi

cp $live $live.anterior 2>/dev/null || true
install -m 644 "\$staged" $live

# systemctl reload no falla cuando Caddy rechaza la config: sigue con la vieja
# y lo deja escrito en el journal. Se busca ese error para no decir «listo».
since="\$(date '+%Y-%m-%d %H:%M:%S')"
systemctl reload caddy
sleep 2
if journalctl -u caddy --since "\$since" --no-pager | grep -qi 'error.*\(reload\|load\|permission denied\)'; then
	journalctl -u caddy --since "\$since" --no-pager | tail -20 >&2
	echo "Caddy no aplicó la config nueva y sigue con la anterior." >&2
	echo "Para volver al archivo anterior: sudo cp $live.anterior $live" >&2
	exit 1
fi
REMOTE

echo "==> Comprobando"
run_ssh "$target" 'systemctl is-active caddy'
for url in https://api-tienda.asbel.dev/up https://admin-tienda.asbel.dev/login https://mariel.asbel.dev/login; do
	curl -sS -o /dev/null -w "    $url -> %{http_code}\n" "$url" || echo "    $url -> no respondió"
done

echo "==> Listo (la versión anterior quedó en $live.anterior)"
