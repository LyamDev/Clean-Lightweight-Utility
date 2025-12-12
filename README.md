# Clean Lightweight Utility

Versión: 0.0.2  
Autor: LyamDev

## Descripción

cln es una herramienta CLI (interfaz de línea de comandos) desarrollada en Go, diseñada para automatizar la limpieza de archivos basándose en su antigüedad. Está enfocada en simplificar el mantenimiento del sistema, eliminando archivos obsoletos dentro de rutas como logs, cache y directorios definidos por el usuario.

Su configuración es completamente personalizable mediante un archivo JSON, permitiendo adaptar su comportamiento a distintos entornos, con énfasis en la seguridad, eficiencia y extensibilidad.

## Funcionalidades destacadas

- 🧹 Eliminación automática de archivos según su última fecha de modificación.

- 📁 Soporte para rutas por defecto y personalizadas.

- ⏱ Definición flexible del umbral de antigüedad (en días) para la eliminación.

- ⚙️ Soporte para ejecución de comandos personalizados adicionales de limpieza.

- 📄 Configuración sencilla mediante archivo config.json.

- 🔒 Validación automática de rutas y filtrado de comandos mediante una lista negra interna.

- 🧾 Registro de errores en un archivo .log dedicado.

- 🗂 Organización modular que permite integrarse en otros entornos automatizados o scripts.

## Instalación

Requisitos:

```text
- Go >= 1.24
```

Compilar desde el código fuente:

1. Sitúate en la raíz del proyecto (donde está go.mod).
2. Ejecuta:

```bash
   go build -o ./bin/cln .
```

Esto generará el binario en la carpeta bin (créala si no existe):

```bash
    mkdir -p bin
```

Usar binario descargado:

- Coloca el binario llamado "cln" dentro de la carpeta bin del proyecto.

- Asegúrate de que tenga permiso de ejecución:

```bash
   chmod +x bin/sdb
```

Ejecución:

- Desde la raíz del proyecto:

```bash
   ./bin/cln
```

- O ejecutar directamente tras compilar:

```bash
   ./bin/cln
```

## Uso

Crear archivo de configuración

```bash
cln -c

# Crea un archivo config.json en el mismo directorio del binario, con parámetros predeterminados listos para personalizar.
```

---

Iniciar limpieza

```bash
cln -s

# Ejecuta el proceso de limpieza según las configuraciones definidas en el archivo JSON.
```

## Seguridad

- Las rutas se validan antes de ser procesadas para evitar errores o manipulaciones no deseadas.

- Los comandos definidos por el usuario se validan contra una lista negra para bloquear instrucciones potencialmente peligrosas (como rm -rf, mkfs, etc.).

- El sistema prioriza la estabilidad y prevención de errores accidentales o maliciosos.

## Logs y errores

- Todos los errores generados durante la ejecución se almacenan automáticamente en un archivo .log dentro del directorio log, ubicado junto al binario.

- Este registro permite revisar el historial de ejecución y facilitar el diagnóstico de problemas.

## Notas adicionales

- Las futuras versiones incluirán soporte para planificación automática (cron), exclusiones específicas por patrón, y notificaciones post-ejecución.

- El diseño modular permite que sea utilizado dentro de sistemas más amplios de mantenimiento o administración de sistemas.

- Si usas otro directorio para el binario, ajusta las rutas al ejecutar.

- Compilar con versiones de Go anteriores a 1.24 puede producir errores; actualizar Go si es necesario.