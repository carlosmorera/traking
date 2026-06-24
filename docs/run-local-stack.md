# Ejecución local completa con `full-local-stack-build.sh`

Este documento explica cómo levantar el proyecto completo usando el script
[`scripts/full-local-stack-build.sh`](../scripts/full-local-stack-build.sh).
El script está pensado para validaciones locales reproducibles: contenedores,
migraciones, microservicios web/backend y artefactos móviles.

## Qué hace el script

Al ejecutar el script desde la raíz del repositorio:

1. Levanta los contenedores Docker del proyecto.
2. Incluye el perfil analítico de Druid por defecto.
3. Ejecuta las migraciones de TimescaleDB.
4. Registra el supervisor de Druid si el router está disponible.
5. Levanta el backend Go en `http://localhost:8080`.
6. Compila y levanta el portal Next.js en `http://localhost:3000`.
7. Genera la APK Android release.
8. Intenta resolver el build iOS solo si el entorno lo permite.

## Prerrequisitos

Instala o valida estos comandos antes de correr el script:

```sh
docker --version
docker compose version
go version
node --version
npm --version
curl --version
```

Para Android también se requiere un entorno Android funcional:

- JDK compatible con Gradle/Android.
- Android SDK.
- `mobile/android/gradlew` disponible, ya incluido en el repositorio.
- Dependencias npm instaladas en `mobile`.

Si es la primera vez que ejecutas el proyecto, instala dependencias:

```sh
npm ci --prefix frontend
npm ci --prefix mobile
```

## Ejecución normal

Desde la raíz del repositorio:

```sh
./scripts/full-local-stack-build.sh
```

Al finalizar, las rutas principales son:

| Recurso | Ruta |
| --- | --- |
| Portal web | `http://localhost:3000` |
| API backend | `http://localhost:8080` |
| Readiness backend | `http://localhost:8080/health/ready` |
| Logs backend/frontend | `.local-run/logs/` |
| PIDs backend/frontend | `.local-run/` |
| APK release | `mobile/build/artifacts/fleet-driver-release.apk` |

## Ejecución con pruebas

Para ejecutar pruebas antes de generar los artefactos móviles:

```sh
RUN_TESTS=true ./scripts/full-local-stack-build.sh
```

Esto ejecuta:

- `go test ./...` en `backend`.
- `npm test` en `frontend`.
- `npm test` en `mobile`.

## Configuración por variables de entorno

El script tiene valores por defecto seguros para desarrollo local. Puedes
sobrescribirlos al ejecutar.

### Puertos y URLs

```sh
API_PORT=8080 \
WEB_PORT=3000 \
PUBLIC_API_URL=http://localhost:8080 \
./scripts/full-local-stack-build.sh
```

### Omitir Druid

Si el equipo está corto de memoria, puedes levantar solo TimescaleDB y Kafka:

```sh
INCLUDE_ANALYTICS=false ./scripts/full-local-stack-build.sh
```

### Omitir build Android

```sh
BUILD_ANDROID=false ./scripts/full-local-stack-build.sh
```

### Configurar endpoint de la APK para teléfono físico

Para USB con `adb reverse`:

```sh
adb reverse tcp:8080 tcp:8080

EXPO_PUBLIC_TELEMETRY_API_URLS=http://localhost:8080 \
EXPO_PUBLIC_VEHICLE_ID=mi-a2-lite-physical \
./scripts/full-local-stack-build.sh
```

Para un celular en la misma red Wi-Fi, usa la IP LAN del servidor:

```sh
EXPO_PUBLIC_TELEMETRY_API_URLS=http://192.168.1.50:8080,http://localhost:8080 \
EXPO_PUBLIC_VEHICLE_ID=mi-a2-lite-physical \
./scripts/full-local-stack-build.sh
```

Si cambia la red del PC y cambia su IP, recompila la APK o usa un hostname
estable que resuelva al backend.

## Generación de APK

El script ejecuta:

```sh
./mobile/android/gradlew -p mobile/android assembleRelease
```

Luego copia el artefacto final a:

```sh
mobile/build/artifacts/fleet-driver-release.apk
```

También puedes limitar arquitecturas Android:

```sh
ANDROID_ARCHITECTURES=arm64-v8a ./scripts/full-local-stack-build.sh
```

## Generación de IPA

El repositorio actual no contiene `mobile/ios`, y el entorno Linux no puede
generar un `.ipa` local porque Apple exige macOS/Xcode y configuración de firma.
Por eso el script no reporta un `.ipa` falso.

Hay dos rutas válidas:

1. Build local en macOS:
   - Generar/validar `mobile/ios`.
   - Configurar certificados, provisioning profile y export options.
   - Ejecutar el script en macOS con Xcode instalado.

2. Build remoto con EAS:
   - Agregar `mobile/eas.json`.
   - Exportar `EAS_TOKEN`.
   - Ejecutar:

```sh
BUILD_IOS=true EAS_TOKEN=xxxxx ./scripts/full-local-stack-build.sh
```

Si quieres que el script falle cuando no logre generar `.ipa`, usa:

```sh
IOS_STRICT=true BUILD_IOS=true ./scripts/full-local-stack-build.sh
```

## Logs y diagnóstico

Los logs quedan en:

```sh
.local-run/logs/backend.log
.local-run/logs/frontend.log
```

Para revisar contenedores:

```sh
docker compose ps
```

Para revisar salud del backend:

```sh
curl -fsS http://localhost:8080/health/ready
```

Para revisar que el portal responda:

```sh
curl -fsS http://localhost:3000 >/dev/null
```

## Detener servicios

El script no apaga automáticamente servicios al finalizar porque deja el entorno
listo para pruebas manuales.

Para detener backend y frontend iniciados por el script:

```sh
kill "$(cat .local-run/backend.pid)" 2>/dev/null || true
kill "$(cat .local-run/frontend.pid)" 2>/dev/null || true
```

Para bajar contenedores:

```sh
docker compose --profile analytics down
```

Si solo levantaste TimescaleDB/Kafka:

```sh
docker compose down
```

## Comando recomendado para validación completa

```sh
RUN_TESTS=true \
EXPO_PUBLIC_TELEMETRY_API_URLS=http://localhost:8080 \
EXPO_PUBLIC_VEHICLE_ID=mi-a2-lite-physical \
./scripts/full-local-stack-build.sh
```

Ese comando levanta el stack, valida backend/frontend/mobile y deja la APK
lista para instalar o probar en un dispositivo Android.
