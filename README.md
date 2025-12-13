# Clean Lightweight Utility

Versión: 0.0.3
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

## Notas

- Cuidado al agregar nuevas carpetas ya que el script eliminara todos los archivos que cumplan el tiempo configurado.

- Si usas otro directorio para el binario, ajusta las rutas al ejecutar.

- Compilar con versiones de Go anteriores a 1.24 puede producir errores; actualizar Go si es necesario.

## Roadmap

A continuación, se detallan las próximas funcionalidades planificadas para el desarrollo de la herramienta:

### 1. Filtros por extensión  

- Permitir que, además del tiempo de última modificación, solo se eliminen archivos cuya extensión coincida con una lista de filtros configurables.

### 2. Limpieza optimizada sin comandos externos  

- Eliminar el uso de comandos personalizados.  
- Mejorar la limpieza interna mediante reglas más específicas por carpeta.

### 3. Ejecución como tarea programada  

- Permitir configurar una frecuencia de ejecución (cada X horas/días) para automatizar la limpieza.

### 4. Modo de recuperación (sandbox)  

- En lugar de eliminar directamente se movera los archivos a una carpeta temporal.
- Generar un log con la estructura de carpetas original.

### 5. Mejoras de rendimiento y UX

- Procesamiento en paralelo para acelerar la limpieza.  
- Envío de notificaciones/resúmenes tras cada ejecución.
