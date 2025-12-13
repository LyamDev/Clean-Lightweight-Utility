# Clean Lightweight Utility (cln)

Herramienta minimalista en Go para escaneo, clasificación y limpieza controlada de archivos.
Diseñada para ser ligera, configurable y segura: Está enfocada en simplificar el mantenimiento del sistema, eliminando archivos obsoletos dentro de rutas como logs, cache y directorios definidos por el usuario.

---

## Características principales

- Escaneo configurable de rutas y selección por antigüedad.
- Sistema de filtros basados en extensiones.
- Modo sandbox para mover archivos antes de eliminarlos definitivamente.
- Generación automática de configuración por defecto.
- Logging por fecha en el directorio `logs/`.
- Pensada para ejecutarse en entornos Linux; maneja expansión de `~` y `SUDO_USER`.

---

## Instalación

Requisitos:

- Go 1.24+ instalado en la máquina.

Clonar y compilar:

```bash
git clone <repo-url>
cd Clean-Lightweight-Utility-main
go build -o cln .
```

Ejecutar sin compilar:

```bash
go run .
```

Alternativa:

1. Descarga la version zipada correspondiente a tu sistema operativo.
2. Descomprime donde se quiera almacenar la herramienta.
3. Ejecuta ./bin/cln

---

## Uso

Sintaxis:

```bash
./cln -c    # crea el archivo de configuración por defecto
./cln -s    # escanea y mueve coincidencias al sandbox
./cln -r    # escanea y borra definitivamente las coincidencias
./cln -h    # ayuda
```

Flujo recomendado:

1. `./cln -c` — crea un archivo de configuración por defecto.
2. Editar el archivo de configuración para ajustar rutas, edad mínima y blacklist.
3. Ejecutar `./cln -s` para mover archivos al sandbox y revisar.
4. Si todo está correcto, ejecutar `./cln -r` para eliminar definitivamente.

---

## Configuración

- Ejecutar `./cln -c` genera el fichero de configuración por defecto (ruta mostrada por la herramienta).
- El archivo de configuración define:
  - Rutas a escanear (acepta `~` y `~usuario`).
  - Filtros para las extenciones.
  - Días de antigüedad a considerar.

Filtros admiten:
  
- Se almacenan en forma de listas.
- El parametro `*` se usa para indicar que se aceptan todos los archivos.
- Si solo se desa un grupo pequeno de archivos se puede usar `[".json", ".txt"]`

---

## Logs

- Los logs diarios se generan en `./logs/YYYY-MM-DD.log`.
- Cada línea incluye timestamp y contexto (archivo:línea) para facilitar trazabilidad.
- Si ves mensajes como `exit status 100` en los logs, la herramienta registra también el comando y su salida combinada para facilitar depuración.

---

## Buenas prácticas

- Probar primero con `-s` (sandbox) antes de `-r` (borrar).
- Revisar `./logs` después de ejecuciones para detectar errores o comandos fallidos.
- Añadir reglas a la blacklist en un fichero y cargarlo en la configuración para gestionarlo de forma persistente.

---

## Solución de problemas

- "exit status 100" — proviene de comandos ejecutados por la herramienta; revisar el log asociado para ver el comando y su salida completa. Ejecutar manualmente el comando contenido en el log para diagnosticar.
- Si no se crean logs en `./logs`, comprobar permisos y que la herramienta tenga permisos de escritura en el directorio de ejecución.
- Rutas con `~`: si ejecutas con `sudo`, la resolución intentará usar `SUDO_USER` para obtener la ruta home del usuario original.

---

## Desarrollo y contribución

- Estructura principal en `core/` (validator, blacklist, scanner, operaciones).
- Para contribuir: abrir issue con descripción clara y pasos para reproducir; enviar PR con tests y cambios pequeños.
- Ejecutar `go vet` y `gofmt` antes de enviar PR.

---

## Licencia

Proyecto con licencia MIT — `LICENSE`
