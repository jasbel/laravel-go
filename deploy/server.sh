#!/usr/bin/env bash
# Entra al servidor. Sin más argumentos abre una terminal allá; con argumentos
# corre ese comando de la aplicación como el usuario hilo, en /srv/hilo.
#
#   ./deploy/server.sh ubuntu@TU_IP
#   ./deploy/server.sh ubuntu@TU_IP user:create --scope salon_cashier
#   npm run server -- migrate:status
set -euo pipefail

target="${1:-}"
if [[ -z $target || $target == -- ]]; then
	echo "Uso: $0 usuario@servidor [comando de la aplicación...]" >&2
	exit 1
fi
shift

# npm reenvía el «--» de `npm run server -- comando` tal cual.
if [[ ${1:-} == -- ]]; then
	shift
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
source "$root/deploy/ssh.sh"

wait_for_server "$target" || exit 1

if (($# == 0)); then
	run_ssh -t "$target" || { status=$?; ((status == 255)) && ssh_failed "$target"; exit "$status"; }
	exit 0
fi

# Cada argumento va escapado: ssh junta todo en una sola línea para el shell de
# allá, y un nombre con espacios se partiría en dos.
command="sudo -u hilo env -C /srv/hilo /srv/hilo/app$(printf ' %q' "$@")"
# -t para que los comandos que preguntan (la contraseña de user:create) puedan
# leer del teclado.
run_ssh -t "$target" "$command" || { status=$?; ((status == 255)) && ssh_failed "$target"; exit "$status"; }
