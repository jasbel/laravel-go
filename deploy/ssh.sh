#!/usr/bin/env bash
# Lo común de ssh entre deploy.sh y env.sh. No se ejecuta: se carga con «source».

# Sin ConnectTimeout, un servidor que traga los paquetes en vez de rechazarlos
# —una IP vieja, el cortafuegos de Lightsail cerrado— deja el despliegue colgado
# un par de minutos en el timeout del sistema en vez de fallar y devolver la
# terminal.
ssh_opts=(-o ConnectTimeout=10)

run_ssh() {
	ssh "${ssh_opts[@]}" "$@"
}

# Lo mismo para rsync, que recibe el transporte como una sola cadena.
rsh="ssh ${ssh_opts[*]}"

# Al despertar el Mac o cambiar de wifi, macOS pasa unos segundos sin ruta y
# ssh falla al instante con «Network is unreachable», que no es la llave. Se
# espera a que el puerto 22 conteste antes del primer ssh, y si nunca contesta
# se dice que es la red y no se muestra la pista de la llave.
wait_for_server() {
	local host intento
	# nc no conoce ~/.ssh/config: con un alias como hilo no resuelve nada. El
	# hostname real sale de ssh -G, que sí pasa por la configuración.
	host="$(ssh -G "$1" 2>/dev/null | sed -n 's/^hostname //p' | tail -1)"
	host="${host:-${1#*@}}"
	for intento in {1..15}; do
		nc -z -G 3 "$host" 22 2>/dev/null && return 0
		((intento == 1)) && echo "    Esperando a que la red llegue a $host..." >&2
		sleep 2
	done
	cat >&2 <<-FIN

		No hay red hasta $host:22 después de ~1 minuto. No es la llave.

		  - ¿Hay internet? Prueba: curl -sI https://google.com
		  - ¿VPN o wifi de hotel/universidad bloqueando el puerto 22?
		  - ¿El servidor está encendido y con el puerto 22 abierto en Lightsail?
	FIN
	return 1
}

# El «Permission denied (publickey)» pelado no dice cuál es la llave ni dónde se
# configura, y es lo primero que falla en una máquina nueva.
ssh_failed() {
	local target=$1 host=${1#*@}
	cat >&2 <<-FIN

		No se pudo entrar por ssh a $target.

		Si el error fue «Permission denied (publickey)», es que ssh no encontró la
		llave: estos scripts lo llaman sin -i, así que tiene que salir de
		~/.ssh/config. La llave de Lightsail es ~/.ssh/ssh-tienda.pem, no
		~/.ssh/id_rsa.

		    Host $host hilo
		        HostName $host
		        User ubuntu
		        IdentityFile ~/.ssh/ssh-tienda.pem
		        IdentitiesOnly yes

		El archivo va con chmod 600. Está en docs/deploy.md, en «La llave».
	FIN
}
