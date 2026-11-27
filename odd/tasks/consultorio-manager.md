# Consultorio Manager — Aveniq

SaaS multi-tenant para consultorios de psicología: pacientes con historia clínica, agenda y
facturación. Backend Go bajo Clean Architecture, Frontend Next.js. Documento vivo: se actualiza
en cada transición de tarea.

## Specs

**S1 — Gestión de clientes: CRUD + historia clínica**
> "Gestion de clientes: CRUD + Historia Clínica"

Nota (L68): en esta spec "clientes" son los pacientes. Desde S26, "cliente" es quien paga y el paciente es quien se atiende.

**S2 — Gestión de contabilidad: CRUD facturación + histórico + integración de envío**
> "Gestión de contabilidad: CRUD Facturación + Historico de facturación + Integración con plataforma de envio de facturación"

**S3 — Gestión de usuarios del sistema: CRUD users + tipos de usuario**
> "Gestión de usuarios del sistema: CRUD Users + Tipo de users"

**S4 — Objetivo MVP primero, versión de producción después**
> "quiero que me des un plan completo de tareas y etapas para crear, poner un objetivo de un MVP primero y luego una versión para ir a producción"

**S5 — Multi-tenant completo, en modo SaaS**
> "Multi-tenant completo"
> "SaaS: otros consultorios contratan el servicio"

**S6 — Agenda básica incluida en el MVP**
> "Sí, agenda básica en el MVP"

**S7 — Facturación electrónica decidida más adelante; el MVP solo registra comprobantes internos**
> "Decidimos más adelante"

**S8 — Stack acordado**
> "TypeScript + Next.js + Go + PostgresSQL + Redis + Docker + Docker Compose"

**S9 — Clean Architecture**
> "Quiero que sumes a la configuración que quiero usar CleanArchitecture"

**S10 — Estructura física con Backend y Frontend como carpetas separadas**
> "que fisicamente quiero una estructura de carpetas con Backend y Frontend y dentro de ellos el codigo (Go y Next.js)"

**S11 — SOLID, patrones de diseño, clean code y buenas prácticas**
> "Quiero usar principios SOLID siempre que se pueda, usar patrones de programación, clean code y buenas practicas"

**S12 — pnpm como manejador de paquetes de Next.js**
> "Mi manejador de package de Next.js es pnpm"

**S13 — Todo lo necesario instalado para correr en local**
> "quiero que instales todo lo que sea necesario para la aplicación correr en local"

**S14 — Historia clínica del MVP: ficha estructurada más evoluciones por encuentro**
> "Ficha estructurada + evoluciones"

**S15 — Agenda del MVP: turnos con estado más series recurrentes**
> "Turnos + series recurrentes"

**S16 — El paciente se registra con datos fiscales desde el inicio**
> "+ datos fiscales"

**S17 — E2 no incluye la gestión de usuarios del sistema; users CRUD e invitaciones van en E3**
> "No incluir users CRUD"

**S18 — Un professional ve solo sus propios pacientes y turnos (E3)**
> Decisión en AskQuestion: "Solo sus pacientes y turnos (Recomendado)"

**S19 — Papel `assistant` (recepción): agenda y cadastro, sin historia clínica (E3)**
> Decisión en AskQuestion: "Sí, agenda y cadastro sin historia clínica (Recomendado)"

**S20 — Invitación por enlace generado por el owner, sin email automático (E3)**
> Decisión en AskQuestion: "Link generado por el owner y copiado en la pantalla, sin email (Recomendado)"

**S21 — La ficha de identificación es compartida; la historia clínica solo con autorización (E3)**
> "La ficha de información de paciente (nombre, ID, DNI, CUIT) es compartida, la HC solo es compartida si existe una autorización"

**S22 — El papel `accountant` ve solo facturación (E3)**
> "Solo facturación"

**S23 — Autorización de HC: la concede el profesional tratante, por defecto la ve el tratante, revocable sin plazo (E3)**
> Decisiones en AskQuestion: "Lo concede el profesional tratante, para otros profesionales del consultorio"; "Sí, el tratante siempre ve la HC de sus pacientes (Recomendado)"; "Revocable a cualquier momento, sin validez fija (Recomendado)"

**S24 — La primera pantalla es una landing del consultorio, resuelto por el dominio (E8)**
> "A primeira pagina que eu quero ver, é uma landing page acerca de meu consultorio. Não quero que seja a primeira coisa a ver a janela de login, porque como cada tenant chega lá por seu propio dominio, então, não preciso selecionar o consultorio, e.g. o dominio consultorio123.com -> É o consultorio DEMO"
> Decisiones en AskQuestion: "Campos de texto editables por el dueño: nombre, frase, sobre, dirección, teléfono, email y horario (Recomendado)"; "Subdominio por el slug automático + dominio propio cargado por nosotros, a mano (Recomendado)"

**S25 — Crear, ver y editar abren en popup con blur; filtros siempre visibles (E8)**
> Agenda: barra de filtros (Semana anterior, Hoy, Semana siguiente + profesional), tablero con todos los turnos, botón "Nuevo turno" en popup con modal y blur; cada reserva se abre en popup y, con permiso, se edita (cambiar fecha, cancelar). Pacientes, Mutuales y Usuarios: crear y editar en popup; Usuarios suma barra de búsqueda y botón "Nuevo" para invitaciones. Facturación: botón "Emitir comprobante" y cada ítem del historial en popup; el filtro de fechas visible arriba. Liquidaciones y Tarifario quedan como están.
> Decisión en AskQuestion: "Página propia /patients/[id] con pestañas; solo crear y editar en popup (Recomendado)"

**S26 — El cliente (quien paga) es distinto del paciente (quien se atiende) (E8)**
> "O paciente e o cliente, não são a mesma pessoa o paciente é a pessoa que é atendida, o cliente é a pessoa que paga, um cliente pode ter varios pacientes asociados, um paciente, só tem um cliente. [...] quando damos a alta de un paciente com dados para a historia clínica, não leva dados de faturação, esa informação esta no cliente."
> Decisiones en AskQuestion: "Mutual y n.º de afiliado en el paciente; moneda y datos fiscales en el cliente (Recomendado)"; "Por defecto 'el propio paciente es el cliente' (se crea solo), con opción de elegir otro (Recomendado)"; "Se mantiene un comprobante por sesión, pero el comprador es el cliente; la emisión en lote queda para después (Recomendado)"

**S27 — E8 va después de T56 y de E7 (prioridad)**
> Decisión en AskQuestion: "Terminar T56 y E7 antes y después hacer E8"

## Tasks

| ID | Spec | Etapa | Descripción | Ruta | Commit |
| --- | --- | --- | --- | --- | --- |
| T1 | S10, S12 | E0 | Repo propio `Aveniq` y estructura Backend/Frontend/infra/scripts | inline | `06f745a` |
| T2 | S4, S9, S11 | E0 | Documento de feature con specs y tareas | inline | `06f745a` |
| T3 | S13 | E0 | Toolchain Go local: sqlc, goose, air | inline | `06f745a` |
| T4 | S13 | E0 | Postgres y Redis portables en `.local/` con scripts de ciclo de vida | inline | `06f745a` |
| T5 | S9, S10, S11 | E0 | Esqueleto Clean Architecture con `cmd/api` y `cmd/worker` | inline | `06f745a` |
| T6 | S13 | E0 | Migraciones goose, configuración sqlc y migración inicial `tenants` | inline | `06f745a` |
| T7 | S9, S11, S5 | E0 | Vertical slice `tenants`: dominio → caso de uso → adaptador → handler + tests | inline | `06f745a` |
| T8 | S10, S12 | E0 | Next.js con pnpm, Tailwind y estructura por features | inline | `06f745a` |
| T9 | S11 | E0 | Cliente OpenAPI generado y página que consume la API Go | inline | `06f745a` |
| T10 | S8 | E0 | `docker-compose` + Caddy para el camino con Docker | inline | `06f745a` |
| T11 | S13, S11 | E0 | CI, scripts de operación, README/RUNBOOK y verificación end-to-end | inline | `06f745a` |
| T12 | S5, S3 | E1 | Esquema IAM + RLS forzado + catálogo de roles y permisos + test de aislamiento en base | worker | `a65c581` |
| T13 | S3, S9 | E1 | Dominio IAM y repositorio sqlc | worker | `13bdc2d`, `970221d` |
| T14 | S3 | E1 | Auth: argon2id, login/refresh/logout con rotación y detección de reuso, middleware | inline | `6a3f9eb`, `1905de1`, `3b09615`, `5f50e49`, `98f2dd3`, `011d1ca` |
| T15 | S3, S11 | E1 | Matriz de permisos por dominio, invitaciones y alta de tenant en trial | worker | `ab7c605`, `942812c`, `0cb1918`, `2b5430a` (cubierto por T33–T36) |
| T16 | S5 | E1 | Test de fuga cross-tenant en CI y tests de la capa HTTP | inline | `c1f0f89` |
| T17 | S3 | E2 | API: el refresh token viaja en cookie `HttpOnly`; login/refresh/logout la setean y la limpian | inline | `6930a07` |
| T18 | S3, S12 | E2 | Frontend: login, guard de sesión y refresco silencioso | inline | `34dbd60` |
| T19 | S5, S11 | E2 | API: tenant desde el token y guard grueso por rol en las rutas de dominio | inline | `aa422af`, `51d4779` |
| T20 | S1, S16 | E2 | Migración `0004`: pacientes con datos fiscales, unicidad de documento por tenant, RLS forzado | inline | `2cf9dd7` |
| T20b | S16, S5 | E2 | Migración `0005`: países, catálogo de documentos y datos fiscales por país, con seed AR/ES/PT/BR | inline | `b1daf13` |
| T21 | S1, S11 | E2 | Dominio `patient` + repositorio sqlc + tests de aislamiento | inline | `50cb193`, `db2f998`, `b36a756` |
| T22 | S1, S11 | E2 | HTTP de pacientes (alta, listado con búsqueda, detalle, edición, baja lógica) | worker + inline | `5182547`, `5d467fb` |
| T23 | S1, S12 | E2 | Frontend: pacientes (listado, alta, detalle, datos fiscales) | inline | `13c7d72` |
| T24 | S1, S16 | E2 | Migración `0007`: ficha clínica 1:1 con el paciente + evoluciones, RLS forzado | inline | `4d54a24` |
| T25 | S1, S11 | E2 | Dominio `clinical` + repositorio sqlc + tests de aislamiento | inline | `bc4163a` |
| T26 | S1 | E2 | HTTP de historia clínica (ficha y evoluciones; autoría desde el token, nunca del cuerpo) | inline | `771c80f`, `fbbc46b` |
| T27 | S1, S12 | E2 | Frontend: ficha clínica y evoluciones | inline | `6fc1299` |
| T28 | S15, S5 | E2 | Migración `0009`: turnos, series recurrentes, zona horaria del tenant, exclusión de solapamiento | inline | `c727eaa` |
| T29 | S15, S11 | E2 | Dominio `schedule` + repositorio sqlc (solapamiento, expansión de series, estados) | inline | `c727eaa` |
| T30 | S15 | E2 | HTTP de agenda (turnos por rango, alta, cambio de estado, series) | inline | `c727eaa`, `074dee8` |
| T31 | S15, S12 | E2 | Frontend: agenda semanal por profesional | inline | `c727eaa`, `82a9e79` |
| T32 | S4, S11 | E2 | Verificación end-to-end de E2 y regeneración del cliente OpenAPI | Playwright local | `e0a48ab`, `82a9e79` |
| T33 | S3, S18, S19, S21, S22, S23 | E3 | Matriz de permisos por dominio (owner, admin, professional, assistant, accountant) que reemplaza el guard grueso de L14 | inline | ab7c605 |
| T34 | S3, S19 | E3 | Usuarios del consultorio: listado, detalle, directorio de autores, cambio de papel, baja y reactivación con reglas de autorización. Sin alta (ver T35) | inline | 942812c |
| T35 | S3, S20 | E3 | Invitaciones: token de uso único con vencimiento, enlace generado por el owner. La aceptación crea la cuenta con contraseña (el alta) | inline | 0cb1918 |
| T36 | S3, S5 | E3 | Alta de consultorio en trial: signup público con rate limiting. Verificación por email fuera del MVP (L57) | inline | `2b5430a` |
| T37 | S3, S12 | E3 | Frontend: usuarios, invitación, aceptación y signup público | inline | `f7954ed` |
| T38 | S18, S19 | E3 | Gates por permiso en frontend y tests E2E de aislamiento (un professional no ve pacientes ajenos, assistant no ve historia clínica) | inline | 82a9e79 |
| T39 | S2, S7 | E4 | Migración `0014`: comprobantes internos con numeración correlativa sin huecos por consultorio, estados emitido y anulado, snapshot del paciente y del consultorio, inmutables salvo la anulación, nunca se borran, RLS forzado | inline | `ecc6b81` |
| T40 | S2, S7 | E4 | Dominio `billing` + repositorio sqlc: emitir, anular (sin reusar número), snapshot al emitir, tests de aislamiento y de correlatividad | inline | `7e83c45` |
| T41 | S2, S7, S22 | E4 | HTTP: listar (rango, paciente, estado), detalle, emitir, anular, y sujetos de facturación (sin padrón). Audit en la misma transacción | inline | `0941c15` |
| T42 | S2, S7, S22 | E4 | Frontend: comprobantes (listado histórico, alta, detalle, anulación), `schema.d.ts` regenerado, RoleGate por rol | inline | `c30e75f` |
| T43 | S22, S3 | E4 | Dashboard y menú por rol: accountant entra a facturación y no a pacientes, agenda ni usuarios; professional no ve facturación | inline | `fd0fe24` |
| T44 | S2, S22 | E4 | E2E de E4: accountant emite y anula; owner lee; admin solo lee; professional y assistant no entran; cierre de E4 | inline | `00bedc8`, `a8b3cd6` |
| T45 | S5 | E5 | Decisión: qué pasa al vencer el trial. Opción A: solo lectura (L58) | inline | decisión (L58) |
| T46 | S5 | E5 | API: consultorio con trial vencido no escribe (POST/PUT/PATCH/DELETE responden 403 `trial_expired`); login, refresh y logout siguen. Seed de desarrollo sin vencimiento | inline | `447c1b0` |
| T47 | S5 | E5 | Frontend: banner de trial vencido con la fecha y formularios de alta deshabilitados | inline | `cf482fd` |
| T48 | S5 | E5 | E2E: dentro del trial se escribe; con trial vencido solo se lee | inline | `efa53eb` |
| T49 | S2, S5 | E6 | Registrar el plan de tarifas, cobertura e informes en el tablero (L61) | inline | — |
| T50 | S16, S2 | E6 | Migración `0016`: catálogo de mutuales por consultorio; cobertura del paciente (particular o mutual con número de afiliado); moneda de cobro (ARS, EUR, USD) obligatoria en el esquema, con backfill a ARS para los pacientes existentes. RLS forzado | inline | `4b8615d` |
| T51 | S16, S2 | E6 | Contrato: dominio, HTTP y pantallas de mutuales y del paciente con cobertura y moneda. La moneda es obligatoria en la API (cambio de contrato confirmado) | inline | `1e32399` |
| T52 | S6, S15 | E6 | Modalidad del turno y de la serie (online o presencial): migración, dominio, HTTP y agenda. Los turnos existentes quedan presenciales | inline | `5cad1d8` |
| T53 | S2, S7 | E6 | Tarifario: valor por profesional × cobertura (particular o mutual concreta) × modalidad × moneda, con vigencia. Mutual con dos partes (lo que paga la mutual y el copago). Sin valor cargado no se propone nada. Dominio `pricing`, migración, HTTP y pantalla (owner y admin editan; accountant lee) | inline | `02bf98a` |
| T54 | S2, S7, S22 | E6 | Emisión desde el turno con valor propuesto por el tarifario, editable al emitir. Comprobante con foto de cobertura, modalidad y profesional. Comprobante suelto con profesional opcional | inline | `3ae6518` |
| T55 | S2, S7 | E6 | Liquidación mensual a la mutual: elegir mutual y período, agrupar sesiones atendidas, una sesión no se liquida dos veces, anular libera las sesiones | inline | `391f69d` |
| T56 | S2, S5 | E6 | E2E de E6: alta de mutual y paciente, tarifario por profesional, emisión con valor propuesto, liquidación a la mutual; cierre de E6 | inline | `6f08cb5` |
| T57 | S3, S2 | E7 | Permiso `reports:read:own` para el profesional (catálogo, matriz y test de drift) | inline | `d4b0e15` |
| T58 | S2 | E7 | API de reportes: facturado (emitido, no anulado) y atendido sin facturar (valuado con el tarifario vigente a la fecha del turno; sin valor se cuenta aparte). Totales por moneda, sin conversión. Rango en zona horaria del consultorio. Cortes por profesional, cobertura, mutual, modalidad y período. Alcance "solo lo mío" para el profesional, sin lista de comprobantes | inline | `28f2e68` |
| T59 | S2 | E7 | Pantalla de dashboard con gráficos en SVG o CSS (sin librería) y menú por rol | inline | `74f751a` |
| T60 | S2 | E7 | Informes guardados compartidos dentro del consultorio, con filtros, y exportación CSV | inline | 86816d8 |
| T61 | S2, S5 | E7 | E2E de E7 y cierre de E7 | inline | 796e6c2 |
| T62 | S25 | E8 | Base de UI: `Modal` y `FormModal` (`<dialog>` nativo con blur, Esc, foco, aviso de cambios sin guardar, hoja a pantalla completa en celular), `FilterBar`, control segmentado y cabecera con acción primaria. `ConfirmDialog` pasa a usar el `Modal` | inline | 292269e |
| T63 | S24, S25 | E8 | Shell: sidebar con rótulos desde `lg`, "Más" en el celular (hoy las secciones desde la quinta no se alcanzan), `/` público y el dashboard pasa a `/panel` | inline | 07bcc2d |
| T64 | S24, S5 | E8 | Backend de la landing: migración con `tenant_profiles` (contenido público) y `tenant_domains` (host único por consultorio), endpoint público por host con rate limit y solo los campos publicados, edición por owner y admin | inline | 8b8813d |
| T65 | S24 | E8 | Landing SSR y login resuelto por el host: el campo Consultorio queda solo como respaldo cuando el host no resuelve; `demo.localhost` en desarrollo | inline | 814f380 |
| T66 | S24 | E8 | Pantalla "Mi consultorio": el dueño edita el contenido de la landing | inline | 349fe4f |
| T67 | S25, S15 | E8 | Backend de reprogramar turno: chequeo de solapamiento, solo turno agendado, auditoría y tests | inline | cbcade6 |
| T68 | S25 | E8 | Agenda: barra de filtros, "Nuevo turno" en popup (con serie semanal), clic en celda vacía y popup de detalle con edición según permiso | inline | 708bfba |
| T69 | S25 | E8 | Mutuales: crear y editar en popup | inline | 56f135d |
| T70 | S25 | E8 | Usuarios: búsqueda, filtros, "Invitar" y editar en popup; el enlace de invitación se muestra en el popup con botón de copiar | inline | e2aa818 |
| T71 | S26, S5 | E8 | Backend del cliente: migración `clients` con `patients.client_id` obligatorio y backfill del cliente propio de cada paciente, dominio, repositorio, HTTP y permisos `client:*` con test de drift. RLS forzado | inline | 55669e8 |
| T72 | S26 | E8 | Contrato del paciente: los datos fiscales y la moneda pasan al cliente; el paciente conserva la mutual y el n.º de afiliado | inline | 99f8d41 |
| T73 | S26, S2 | E8 | Comprobantes y "sin facturar" por cliente: el comprador es el cliente y los comprobantes viejos conservan su snapshot | inline | `13f93b0` |
| T74 | S26 | E8 | Pantalla "Clientes" y selector de cliente al crear el paciente (por defecto, el propio paciente) | inline | `2b3cace` |
| T75 | S25 | E8 | Pacientes: crear y editar en popup y página de ficha `/patients/[id]` con pestañas | inline | `740941b` |
| T76 | S25 | E8 | Facturación: "Emitir comprobante" y detalle en popup, barra de filtros fija arriba y tarjeta "Sin facturar" | inline | `73c7ffc` |
| T77 | S25, S5 | E8 | Reescribir los E2E por fatia, suite completa y cierre de E8 | inline | `fb0fc9e` |
| T78 | S5 | E5 | E5.1 (L59): el estado del trial llega a todo usuario autenticado (`GET /api/v1/practice/status`), de modo que el contador y los demás roles sin `tenant:read` ven el banner y los formularios deshabilitados | inline | `fafceab` |
| T79 | S5 | E5 | E5.1 (L58): aceptar o previsualizar una invitación de un consultorio con trial vencido se rechaza con 403 `trial_expired`, con mensaje claro en `/invitacion` | inline | `e99e824` |
| T80 | S25 | E8 | Selector de paciente de la agenda con búsqueda: el popup de turno cargaba los primeros 50 pacientes activos sin buscador, así que un consultorio con más de 50 no podía reservar para el resto | inline | `b2c4788` |
| T81 | S26, S2 | E8 | El espejo fiscal muere como fuente: buscador de comprobantes, condiciones de facturación, informe de pendientes y liquidación leen la fila del cliente, no la copia del paciente | inline | `db76810` |
| T82 | S5 | E5 | Los e2e corren en CI: job con Postgres y Redis como servicios, migraciones, seed portable, API y web levantados, `demo.localhost` resuelto y el seed password minteado por corrida | inline | `18579d0` |
| T83 | S5 | E5 | Pinear `goose` y `sqlc` en el workflow y en `bootstrap.ps1`: el job que protege la suite no puede instalar `@latest` | inline | `f13e509` |
| T84 | S25 | E8 | Paginación del listado de pacientes: el tope de 50 dejaba alcanzable sólo por búsqueda a quien estuviera después | inline | `6241a4c` |
| T85 | S26, S2 | E8 | Borrar el espejo fiscal de `patients` (migración 0028, con OK explícito del dueño): las cinco columnas y sus constraints se van con el camino de escritura que las mantenía | inline | `a796819` |
| T86 | S25 | E5 | Cabos sueltos de E8: `busyLabel` en `FormModal` para que emitir diga "Emitiendo…", `PatientLoadError` en su propio módulo y la sección de integración continua en el README | inline | `7dffacb` |
| T87 | S5 | v1 | Observabilidad, primera fatia: paquete `metrics` sin dependencias nuevas (requests por método/ruta/estado, duración por ruta, gauge de in-flight), `/metrics` en un listener propio por `METRICS_ADDR` (vacío = apagado) y gauges de cola del worker desde el inspector de asynq | inline | `0f2ab28` |
| T88 | S5 | v1 | El log de request dice a qué consultorio y a qué usuario perteneció: un holder por request cruza el límite de contexto que abren las middlewares de auth, y la identidad ausente se omite en vez de escribir vacío | inline | `6073cb8` |

E0 (T1–T11) publicado en el commit `06f745a`.

## Log

**L1 — Pedido original (verbatim)**
> Vamos a comenzar un nuevo proyecto. Quiero que piense y me ayudes a pensarlo de la mejor manera.
> Quiero hacer un gestor de tareas de un consultorio de un Psicologo.
> Estas tareas pueden ser:
> - Gestion de clientes: CRUD + Historia Clínica
> - Gestión de contabilidad: CRUD Facturación + Historico de facturación + Integración con plataforma de envio de facturación
> - Gestión de usuarios del sistema: CRUD Users + Tipo de users
> Quiero que me sugieras el mejor stack para una aplicación de este tipo.
> Adicionalmente quiero que me des un plan completo de tareas y etapas para crear, poner un objetivo de un MVP primero y luego una versión para ir a producción

**L2 — Decisiones de arquitectura (respuestas del usuario)**
- "Multi-tenant completo"
- "Sí, agenda básica en el MVP"
- "Decidimos más adelante" (facturación electrónica)
- "TypeScript + Next.js + Go + PostgresSQL + Redis + Docker + Docker Compose"
- "SaaS: otros consultorios contratan el servicio"

**L3 — Pedido de estructura y entorno (verbatim)**
> Quiero que sumes a la configuración que quiero usar CleanArchitecture, que fisicamente quiero una
> estructura de carpetas con Backend y Frontend y dentro de ellos el codigo (Go y Next.js). Quiero usar
> principios SOLID siempre que se pueda, usar patrones de programación, clean code y buenas practicas.
> Mi manejador de package de Next.js es pnpm.
> Adicionalmente, quiero que instales todo lo que sea necesario para la aplicación correr en local.

**L4 — Hallazgo de entorno**
Docker y WSL no están instalados y no pueden instalarse sin elevación (UAC) y probable reinicio.
Decisión: entorno local **hermético sin admin** en `.local/` (Postgres y Redis portables, con scripts),
manteniendo `infra/docker-compose.yml` como camino canónico para cuando Docker esté disponible.

**L5 — E0 completado y verificado**

Evidencia observada, no declarada:

- `go test ./...` verde en `internal/domain/tenant` y `internal/application/tenant` (RED observado primero:
  `no non-test Go files`, luego GREEN).
- `go vet ./...` sin hallazgos; `go build ./...` limpio.
- `sqlc generate` produce `sqlcgen/` desde las migraciones goose; CI falla si queda desactualizado.
- Migración `0001_create_tenants.sql` aplicada con goose. Constraints verificadas en el catálogo de
  Postgres: `tenants_slug_unique`, `tenants_slug_canonical`, `tenants_slug_length`,
  `tenants_name_not_blank`, `tenants_status_known`.
- API en `127.0.0.1:8080`: `/healthz` 200, `/readyz` 200 (postgres + redis),
  `POST /api/v1/tenants` 201, mismo slug 409, slug inválido 422, `GET /api/v1/tenants` 200.
- OpenAPI servido en `/openapi.json` con paths completos (`/api/v1/tenants`) y schemas
  `TenantBody`, `ListTenantsOutputBody`, `ErrorModel`.
- Frontend: `pnpm typecheck` y `pnpm build` limpios. `http://localhost:3000` renderiza el consultorio
  creado por la API y el proxy mismo-origen `/api/v1/tenants` responde 200.

Hallazgo de entorno que costó tiempo y queda documentado en `README.md`:
Postgres arrancaba y decía "ready to accept connections", pero cada backend moría con
`STATUS_DLL_INIT_FAILED (0xC0000142)` porque `TEMP` apuntaba a `C:\\Users\\Gastón` (ruta no-ASCII).
Los scripts fijan `TEMP`/`TMP`/`PGTMPDIR` a `.local/tmp`.

Riesgo de revisión declarado: el commit inicial tiene ~5.5k líneas porque no existe historial previo
contra el cual trocear. Los cortes por unidad de review empiezan en E1.

**L6 — Decisiones de diseño de E1**

El aislamiento multi-tenant se diseña en la base, no solo en el código. Cuatro decisiones que no son
negociables, porque cada una tiene una forma silenciosa de fallar:

1. **`FORCE ROW LEVEL SECURITY`.** En PostgreSQL el dueño de una tabla *ignora* sus políticas RLS. Como
   el rol de la aplicación es el dueño de las tablas en el entorno local, sin `FORCE` las políticas no se
   aplican y todo parece funcionar. Es el error más caro de esta etapa.
2. **Cerrar por defecto.** `current_setting('app.tenant_id', true)` devuelve NULL cuando no se seteó. La
   política debe usar `NULLIF(..., '')::uuid` y comparar contra `tenant_id`; una sesión sin contexto no ve
   **ninguna** fila. Nunca al revés.
3. **`WITH CHECK`, no solo `USING`.** `USING` filtra lecturas; sin `WITH CHECK` un bug podría *escribir*
   una fila en el tenant equivocado. Las dos cláusulas van juntas.
4. **El contexto se setea por transacción** con `SET LOCAL app.tenant_id`, nunca por conexión
   (`SET`), porque las conexiones vienen del pool y se reusan entre requests de tenants distintos.

Además: `roles` y `permissions` son catálogos **globales** (código fijo), no por tenant. Roles
personalizados por tenant quedan fuera de E1. El rol `admin` **no** recibe permisos `clinical:*`: el
administrador del sistema no lee historias clínicas. Ese es el punto entero de la matriz.

**L7 — E1/T12: IAM, roles y RLS (completado)**

**Hallazgo crítico.** Al verificar las políticas con datos reales, RLS no hacía nada: cada tenant veía
las filas del otro, y una sesión sin contexto también veía todo. Causa: el rol `aveniq` con el que se
inicializó el clúster local tiene `rolsuper = true` y `rolbypassrls = true`, y PostgreSQL deja que
ambos atributos ignoren RLS por completo. `FORCE ROW LEVEL SECURITY` **no** alcanza a un superusuario.
La migración 0002 era, en la práctica, decorativa: el código parecía correcto y el aislamiento no
existía. Si esto se descubre en producción, se descubre con datos clínicos de dos consultorios
mezclados.

**Corrección.** Migración 0003 crea `aveniq_app` (`NOSUPERUSER`, `NOBYPASSRLS`, dueño de nada), le
otorga privilegios sobre todas las tablas y `ALTER DEFAULT PRIVILEGES` para las futuras. La API y el
worker conectan con ese rol; las migraciones siguen con el dueño. Los tres entornos lo crean:
`scripts/local-up.ps1`, `infra/docker/init/01-app-role.sql` y el workflow de CI.

Evidencia observada, antes y después:

| Escenario | Con el rol dueño | Con `aveniq_app` |
| --- | --- | --- |
| `app.tenant_id` = A | 2 filas | 1 fila |
| `app.tenant_id` = B | 2 filas | 1 fila |
| Sin contexto | 2 filas | 0 filas |
| Contexto vacío | 2 filas | 0 filas |
| INSERT en tenant ajeno | aceptado | `SQLSTATE 42501` |

- `TestIsolation` pasa con 6 subtests y deja cero bases huérfanas. Sin `TEST_DATABASE_URL` y
  `TEST_APP_DATABASE_URL` se saltea, así que `go test ./...` sigue verde sin base de datos.
- `go vet` limpio, `sqlc generate` sin cambios, `go build` limpio.
- API corriendo con el rol de aplicación: `/readyz` 200, `GET /api/v1/tenants` 200,
  `POST /api/v1/tenants` 201.

Pendiente de E1: T13 dominio IAM y repositorio sqlc; T14 auth con argon2id, rotación de refresh y
detección de reuso; T15 matriz de permisos e invitaciones; T16 tests de la capa HTTP.

**L8 — Corte de jornada (T12 cerrado, T13 sin iniciar)**

Estado al detener:

- Rama `feat/e1-iam-rls`, commit `a65c581`, árbol limpio. **Sin pushear.**
- Revisión nativa: el usuario desactivó el switch para este clon (`clone_local: off`). La lineage
  `review-709b7cd4cda86349` quedó en `reviewing` porque el reviewer `nan/deepseek-v4-flash` agotó su
  ventana de salida (`stopReason: length`, 184k caracteres de razonamiento, 0 de texto) y no se recolectó
  ningún artefacto. Queda resumible vía `STATUS` o abandonable con decisión explícita. **Esta candidata no
  fue revisada por la vía nativa**: la verificación existente es la del writer.

Punto de reanudación de T13, para no reabrir la discusión:

El adaptador de Postgres necesita exponer el contexto de tenant **por transacción** (algo como
`WithTenant(ctx, tenantID, func(tx) error)`), porque RLS lee `app.tenant_id`. Setearlo por conexión con
`SET` filtaría tenants entre requests: el pool reutiliza conexiones entre consultorios distintos. Ese
diseño se define antes de escribir el dominio.

**L9 — E1/T13: dominio IAM y repositorio de usuarios (completado)**

Cortes de review, en dos unidades sobre `feat/e1-t13-iam-domain`:

| Commit | Unidad | Líneas |
| --- | --- | --- |
| `13bdc2d` | Dominio IAM puro (user, role, session, errors) + tests | ~960 |
| `970221d` | Transactor, repositorio, queries, sqlcgen y tests de base | ~1040 |

El corte no es cosmético: el segundo slice es el que toca aislamiento multi-tenant, así que la review
nativa lo puede tomar solo, sin el dominio de por medio.

Decisiones materializadas:

- `NormalizeEmail` replica `users_email_canonical` (`lower(btrim(...))`) y `users_email_shape` exactamente,
  incluida la rareza de que `btrim` recorta espacios pero no tabs. El caso `"\ta@b"` queda fijado por test.
- `PasswordHash` es opaco y solo exige no-vacío. Hashear es T14: un dominio que sabe hashear pierde la
  frontera que lo hace testeable sin stack de auth.
- `RoleCode` es un conjunto cerrado de los 5 roles sembrados, y `TestRoleCatalogDrift` compara contra la
  tabla `roles` en las dos direcciones (ningún constante huérfano, ningún rol sembrado ausente).
- `Transactor.WithTenant` usa `set_config('app.tenant_id', $1, true)`, la forma parametrizada de
  `SET LOCAL` — que no acepta bind parameters y obligaría a interpolar el identificador en el SQL. La
  transacción viaja en el contexto bajo una clave no exportada, así que solo el paquete de postgres
  puede ponerla o sacarla.
- Las queries **no** llevan filtro por tenant a propósito: RLS lo deriva de `app.tenant_id`, y un
  `WHERE tenant_id = $n` sugeriría que el filtro es lo que protege el dato. Fuera de una transacción de
  tenant las políticas cierran por defecto (lecturas 0 filas, escrituras `SQLSTATE 42501`).

Evidencia observada:

- RED del dominio: `go test ./internal/domain/iam/` → `no non-test Go files` (build failed).
- RED de infraestructura: `go vet` → `undefined: postgres.Transactor`, `undefined: postgres.NewUserRepository`.
- `go build ./...` y `go vet ./...` limpios.
- `sqlc generate` no modifica ningún archivo existente; solo agrega `sqlcgen/iam.sql.go` desde las queries nuevas.
- `go test ./...` con ambos DSN: `TestUserRepository` 7/7 subtests, `TestRoleCatalogDrift`,
  `TestIsolation` 6/6 (intacto), 10 subtests de validación de usuario, 8 de `NormalizeEmail`,
  8 de transiciones, `TestNewSession` y `TestSessionRevocation`.
- `go test ./...` sin DSN sigue verde: los tests de base se saltean limpiamente.

Corrección sobre el trabajo del worker: `WithTenant` no tenía rollback diferido, así que un `panic`
dentro de la unidad de trabajo dejaba tomada una conexión del pool por el resto de la vida del proceso.
Se agregó `defer tx.Rollback` y se quitaron los dos rollbacks explícitos que quedaban redundantes.

Hallazgo de esquema para T15+, sin acción en T13: `audit_log.tenant_id` es nullable y su política RLS
compara contra esa columna, así que una fila de auditoría sin tenant (operador de soporte, tenant
borrado) no se puede leer nunca a través de RLS, porque NULL no matchea. Parece intencional para
auditoría de solo-escritura, pero quien escriba el visor de auditoría tiene que saberlo.

Pendiente de E1: T14 auth con argon2id, rotación de refresh y detección de reuso; T15 matriz de
permisos e invitaciones; T16 tests de la capa HTTP.

**L10 — T13 bajo verificación adversarial: veredicto y correcciones (commit `5a857c7`)**

Se corrió un verificador independiente con el encargo explícito de romper el aislamiento, no de
confirmarlo. Veredicto: **la garantía se sostiene** — ninguna ruta devuelve datos de otro tenant — pero
el código que la rodea mentía sobre lo que pasaba. Un defecto real y varias advertencias.

Corregido:

1. **`scoped` dejó de caer al pool.** Antes, sin transacción de tenant, la respuesta la daba RLS: cero
   filas, que el llamador veía como `ErrNotFound`. Un bug de scope quedaba indistinguible de un usuario
   borrado. Ahora devuelve `ErrTenantScopeMissing` antes de tocar la base, en los seis métodos.
2. **`42501` ya no se reporta como falta de scope.** El mapeo asumía que solo un `app.tenant_id` sin
   setear produce ese código. Es falso: un `REVOKE INSERT` o un INSERT en tenant ajeno dan lo mismo, así
   que una regresión de permisos mandaba a leer los logs buscando el problema equivocado. Ahora mapea a
   `ErrInsufficientPrivilege`.
3. **Los comentarios decían que UPDATE y DELETE "levantan 42501" fuera de scope. No lo hacen.** `USING`
   filtra la fila, la sentencia afecta cero y sqlc reporta `ErrNoRows`; solo el INSERT es rechazado por
   `WITH CHECK`. La asimetría quedó escrita y fijada por test, porque leer "cero filas" como veredicto de
   permisos es exactamente cómo se malinterpreta una frontera.
4. **`NewPool` se niega a arrancar** si el rol de conexión es superusuario o tiene `BYPASSRLS`. No es
   teórico: el rol original del clúster local tenía ambos atributos y volvía decorativa toda la capa de
   aislamiento mientras los tests seguían verdes. Verificado: con el rol dueño la API aborta con mensaje
   explícito; con `aveniq_app` escucha normal.
5. La aserción de compilación ahora nombra `port.UserRepository` en vez de repetir su conjunto de
   métodos, así un rename en el port es un error de build acá y no una sorpresa en el composition root.

Hallazgo nuevo del propio test: **una sentencia fallida aborta la transacción completa**. Por eso cada
intento cross-tenant del test corre en su propia `WithTenant`, y por eso un caso de uso no puede intentar
recuperarse dentro de la misma unidad de trabajo: si una sentencia falla, la unidad terminó.

Advertencias **no** corregidas, preexistentes en `a65c581` o fuera del alcance de T13, asignadas a T14/T15:

- Una fila de `sessions` en tenant A puede referenciar un `user_id` de tenant B si se conoce el UUID: el
  chequeo de FK no pasa por RLS. **T14 no puede construir sesiones sobre un `user_id` sin validar.**
- `audit_log` con `tenant_id NULL` no se puede leer ni **escribir** con el rol de aplicación (42501). L9
  decía solo "no se puede leer"; el plan de auditoría de solo-escritura necesita una ruta propia.
- `Create` en un tenant inexistente devuelve el `PgError` 23503 crudo, violando el contrato de `port.go`,
  y es un oráculo de existencia de tenants una vez que T15 resuelva tenants desde el request.
- `List(-1, -1)` devuelve `2201X` crudo: la paginación no se valida en el port.

Evidencia: `go build`, `go vet` y `gofmt` limpios; `go test ./...` con ambos DSN verde, con
`TestUserRepositoryRefusesToRunOutsideTenantScope` y `TestUserRepositoryRejectsCrossTenantAccess`
(5 subtests) nuevos, y `TestIsolation` intacto.

**L11 — Decisiones de diseño de T14 (auth), antes de escribir código**

La autenticación tiene una diferencia con T12/T13: el aislamiento multi-tenant lo resuelve la base,
pero *quién es el que llama* no lo puede resolver RLS. Estas decisiones se fijan acá porque cada una
cambia el contrato del endpoint y equivocarse implica reescribir.

1. **El login necesita el tenant, no solo el email.** El email es único por tenant, no global: el mismo
   humano puede existir en dos consultorios. Por eso `POST /api/v1/auth/login` recibe
   `{tenant_slug, email, password}`. Resolver el tenant por slug ocurre **fuera** del scope (la tabla
   `tenants` no tiene RLS); a partir de ahí todo corre dentro de `WithTenant`.
2. **El refresh token lleva el tenant en claro.** Para rotar hay que abrir el scope antes de buscar la
   sesión, y RLS no deja buscar sin scope. Formato `v1.<tenant-uuid>.<32 bytes base64url>`, y en
   `sessions.refresh_hash` se guarda el SHA-256 **del token completo**. Cambiar el prefijo cambia el
   hash y no matchea ninguna fila: el tenant no es un permiso, es una pista de búsqueda. El secreto
   sigue siendo el segundo segmento.
3. **Reuso = matar la cadena, no la hoja.** Si se presenta un token cuyo `revoked_at` no es NULL, no se
   responde "vencido": se revoca toda la cadena de sucesores (`replaced_by`) porque el token robado y
   el legítimo compiten, y no se sabe cuál es cuál. Se responde error, no un token nuevo.
4. **T14 autentica; T15 autoriza.** El middleware resuelve identidad (tenant, usuario, rol) y la pone en
   el contexto. La matriz de permisos por dominio es T15: mezclarlas ahora haría que el middleware
   tenga que importar cada dominio futuro.
5. **Access token firmado con HMAC-SHA256, sin dependencias nuevas.** Claims `sub`, `tid`, `role`, `iat`,
   `exp`. Se implementa con `crypto/hmac` y `encoding/base64` del stdlib en vez de sumar una librería
   JWT cuyo `alg` haya que defender: no se acepta `alg` del token, se verifica siempre HS256 propio.
   Vida corta (15 min) porque no hay revocación de access tokens en E1.
6. **Argon2id con parámetros explícitos y verificables.** `m=64 MiB, t=3, p=4`, salt de 16 bytes, key de
   32 bytes, codificación PHC estándar. El verificador parsea los parámetros **del hash almacenado**, no
   de una constante: si mañana se suben los costos, los hashes viejos siguen verificando.
7. **El agujero de la FK cross-tenant se cierra en el adaptador.** `SessionRepository.Create` verifica en
   la misma transacción que el `user_id` es visible en el scope (`SELECT 1 FROM users WHERE id = $1`):
   RLS devuelve cero filas para un usuario de otro tenant y la sesión no se crea. Se resuelve en el
   adaptador y no en el caso de uso para que ningún llamador futuro pueda olvidarlo.
8. **Sin usuarios activos no hay login, y sin revelar cuál falló.** `is_active = false` y contraseña
   incorrecta producen el mismo error y el mismo tiempo de respuesta: se verifica el hash contra un
   dummy cuando el usuario no existe o está inactivo. Un oráculo de "este email existe" en un SaaS de
   salud es un problema de privacidad, no de UX.

Cortes de review previstos, sobre `feat/e1-t14-auth`:

| Unidad | Contenido | Por qué se separa |
| --- | --- | --- |
| 1 | `platform/authn` (argon2id, tokens, verificación) + `SessionRepository` y queries | Primitivas sin HTTP: se pueden romper sin tocar la API |
| 2 | Casos de uso login/refresh/logout + middleware + handlers + wiring | Es donde vive la lógica de rotación y reuso |


**L12 — E1/T14 unidad 1: primitivas de auth y sesiones (commiteado)**

Unidad 1 de L11 completa, en tres cortes sobre `feat/e1-t14-auth`:

| Commit | Unidad | Contenido |
| --- | --- | --- |
| `6a3f9eb` | authn: hashing | argon2id PHC, parámetros leídos del hash almacenado |
| `1905de1` | authn: tokens | refresh `v1.<tenant>.<32B>` + SHA-256 del token completo; access HMAC-SHA256 propio |
| `3b09615` | sesiones | `SessionRepository`, queries, guard cross-tenant, rotación y `RevokeChain` |

Decisión de dependencia tomada por el orquestador, no por el worker: `golang.org/x/crypto`
no figuraba en `go.mod` (solo transitivamente en `go.sum`), y argon2id vive ahí. Se agregó
`v0.58.0` — la versión que ya estaba en el árbol — en vez de dejarla subir a `v0.59.0`, para
que el corte no arrastre un bump ajeno a T14.

Evidencia observada:

- RED de las primitivas: `go test ./internal/platform/authn/` → `no non-test Go files`.
- RED del adaptador: **no se observó**. El writer de ODD falló dos veces con
  `Writer repository preparation was unavailable or its session/target changed`, sin encolar
  tarea, así que la unidad se escribió inline y la implementación precedió a los tests. Se
  compensó con prueba de mutación, no con una declaración de confianza (ver abajo).
- `gofmt` limpio en todo lo tocado; `go build ./...` y `go vet ./...` limpios.
- `sqlc generate` idempotente: segunda corrida no agrega diff.
- `go test ./...` verde **sin** DSN (los de base se saltean) y **con** ambos DSN.
- `TestSessionRepository`: 7/7 subtests. `TestPasswordHasher*` y `TestAccessTokens*` verdes.

**Prueba de mutación del guard cross-tenant.** No es ceremonia: es la única evidencia de que
los tests muerden cuando no hubo RED. Se neutralizó el chequeo de visibilidad
(`SessionUserVisible`) y el subtest falló exactamente como debía:
`error = <nil>, want iam: not found: a foreign user must look like a missing one`. Sin el guard,
la FK de `sessions.user_id` acepta un usuario de otro tenant y la sesión se crea. Esto confirma
empíricamente la advertencia que dejó L10: el chequeo de FK **no** pasa por RLS. Restaurado y
reverificado verde.

Hallazgos que la unidad 2 necesita:

- `Rotate` recibe la sesión previa **ya revocada** por el dominio (`Session.ReplaceWith`), e
  inserta el sucesor antes de escribir `replaced_by` porque esa columna es FK.
- Una actualización de cero filas se reporta como `iam.ErrInvalidTransition`, no `ErrNotFound`:
  "gasto ya usado, posible replay" tiene que ser distinguible de "token que nunca existió".
- `ByRefreshHash` devuelve filas revocadas a propósito. Filtrarlas convertiría "este token ya se
  usó" en "este token no existe" y apagaría la detección de reuso.
- `gofmt -l` reporta `Backend/internal/interfaces/http/tenant_handlers.go`, preexistente a esta
  tarea y no tocado acá.

**L13 — E1/T14 completo: casos de uso, HTTP y un bug que solo aparecía de punta a punta**

T14 cerrado en seis commits sobre `feat/e1-t14-auth`. La unidad 2 se partió en dos por
tamaño de review: casos de uso con sus dobles (`5f50e49`) y capa HTTP + wiring (`011d1ca`).

| Commit | Contenido |
| --- | --- |
| `5f50e49` | `application/auth`: login, refresh, logout + 18 subtests con dobles en memoria |
| `98f2dd3` | corrección del bug de rollback en la revocación por reuso |
| `011d1ca` | middleware de identidad, handlers huma, esquema bearer en OpenAPI, `AUTH_ACCESS_SECRET` |

**El bug que motivó el commit de corrección.** La primera versión revocaba la cadena de
sucesores **dentro** del `WithTenant` que después devolvía `ErrRefreshReused`. Como
`WithTenant` hace rollback cuando la unidad de trabajo devuelve error, la revocación se
deshacía a sí misma: el token robado se rechazaba, el sucesor legítimo seguía vivo y
seguía rotando. El bug es invisible en los tests de casos de uso porque el doble de
`TenantScope` no tiene rollback que deshacer; apareció recién al ejercitar la API real.
Diseño corregido: la negativa se decide en la transacción de lectura, que no escribe; la
revocación corre después, en su propia transacción que commitea. El test de reuso ahora
fija la forma (dos aperturas de scope) en vez de confiar en el efecto.

Regla general que dejó: **en este proyecto, "escribir y después devolver error" dentro de
`WithTenant` no funciona.** Cualquier efecto que deba sobrevivir a un fallo va en su propia
transacción.

**Evidencia end-to-end** (API en `127.0.0.1:8081` sobre la base local, tenant y usuario
reales creados por SQL con un hash argon2id minteado con los parámetros de producción):

| Paso | Respuesta |
| --- | --- |
| `POST /auth/login` credenciales válidas | 200, `expiresIn=900`, `tokenType=Bearer`, `role=owner` |
| `GET /auth/me` con el token | 200, id/tenantId/role del usuario |
| `GET /auth/me` sin token / token basura | 401 / 401 |
| login con password incorrecta | 401 |
| login con email inexistente | 401, **mismo cuerpo** que la password incorrecta |
| login con tenant inexistente | 401 |
| `POST /auth/refresh` | 200, refresh nuevo (rotación real) |
| reuso del token gastado | 401 "already used; the session chain was revoked" |
| refresh con el sucesor después del reuso | **401** (antes del fix: 200) |
| `POST /auth/logout` | 204 |
| logout repetido / con basura | 204 / 204 |
| refresh después de logout | 401 |

**Prueba de mutación de la paridad de tiempo.** Se quitó la verificación contra el hash
dummy en la rama de email inexistente y el subtest falló con
`verified hashes = [], want exactly the dummy hash`. Restaurado y verde.

Decisiones materializadas en la capa HTTP:

- Solo `/auth/me` exige identidad. Gatear `/tenants` habría inventado una política que es
  de T15, y habría roto el cliente actual.
- El refresh token viaja en el cuerpo, no en cookie `HttpOnly`. Es una decisión de
  transporte que el frontend todavía no tomó: si el cliente es un navegador, debería ser
  cookie. Queda anotado, no resuelto.
- `AUTH_ACCESS_SECRET` tiene default de desarrollo para no romper la promesa de "clon
  nuevo corre sin `.env`", y `validate()` rechaza ese default fuera de desarrollo. Un
  secreto de firma commiteado dejaría a cualquiera mintear un token para cualquier tenant.
- `me` no consulta la base: la identidad viaja firmada en el token, que es el punto entero
  de un access token.

Pendiente de E1: T15 matriz de permisos por dominio, invitaciones y alta de tenant en trial;
T16 tests de la capa HTTP y de fuga cross-tenant en CI.

Notas de higiene: `gofmt -l` reporta `tenant_handlers.go` como preexistente; reformatearlo
quedó fuera de este corte a propósito. El writer de ODD no estuvo disponible en toda la
jornada (dos intentos, `repository preparation unavailable`, sin tarea encolada), así que
T14 se escribió inline; por eso la columna Ruta dice `inline` y no `worker`.

**L14 — Desglose de E2: pacientes, historia clínica y agenda**

Decisiones del usuario, verbatim: "Ficha estructurada + evoluciones", "Turnos + series recurrentes",
"+ datos fiscales", "No incluir users CRUD". Es la rama cara de las dos que importaban: ficha **y**
evoluciones, y series recurrentes. E2 pasa a ser la etapa más grande hasta ahora (T17–T32).

Reglas de diseño fijadas acá, porque cada una tiene una forma silenciosa de fallar:

1. **Toda tabla nueva nace con RLS forzado.** `tenant_id`, `ENABLE` + `FORCE ROW LEVEL SECURITY` y
   política contra `NULLIF(current_setting('app.tenant_id', true), '')::uuid`, igual que `0002`.
   Los `GRANT` **no** deberían hacer falta porque `0003` dejó `ALTER DEFAULT PRIVILEGES`, pero eso se
   verifica en T20 en vez de confiarse: si el default privilege no alcanza, el síntoma es `42501` en
   producción y un test de aislamiento que igual pasa.
2. **El tenant sale del token, nunca del cuerpo ni del host.** Un `tenant_id` en el body es un
   agujero: firmado no es lo mismo que autorizado. El host sigue sirviendo para la marca, no para el
   scope.
3. **Guard grueso hasta E3.** Las rutas de dominio exigen un rol con acceso (owner, admin,
   professional). Es deliberadamente tosco y lo reemplaza la matriz de E3. Riesgo residual aceptado y
   explícito: un `assistant` queda afuera aunque en la práctica necesite ver la agenda. Prefiero negar
   de más a filtrar de menos.
4. **La autoría de una evolución sale del token.** Si el `author_user_id` viniera del cuerpo, cualquiera
   podría firmar una nota clínica ajena. Esto no es un detalle de validación: es la diferencia entre un
   registro y un relato.
5. **Lectura de historia clínica con auditoría.** T26 incluye registrar quién leyó qué HC. Es la deuda
   que L10 dejó abierta: `audit_log` con `tenant_id NULL` no se puede escribir con el rol de aplicación
   (`42501`), así que T26 empieza resolviendo esa ruta de escritura. Sin eso, en E2 se leen datos
   clínicos sin rastro, y no hay matriz de permisos (E3) que compense.
6. **Series materializadas, no calculadas al leer.** Al crear o editar una serie se emiten los turnos
   concretos del rango; cada turno se edita y cancela por separado. Regla dura: **una edición de la
   serie no toca un turno ya atendido**. Sin esa regla, mover el horario semanal reescribe sesiones que
   ya ocurrieron.
7. **Zona horaria por tenant.** `tenants.timezone` (default `America/Argentina/Buenos_Aires`),
   instantes guardados en UTC, expansión de series en la zona del tenant. Sin esto, "todos los martes
   18:00" se corre una hora dos veces por año.
8. **Solapamiento en la base.** `EXCLUDE USING gist (professional_user_id WITH =, tstzrange(starts_at,
   ends_at) WITH &&) WHERE (status <> 'cancelled')`, que exige `btree_gist`. Si el entorno de
   despliegue no permite extensiones, el fallback es un chequeo dentro de la misma transacción; el
   default es la constraint, porque una validación en Go pierde contra dos requests concurrentes.
9. **Refresh en cookie `HttpOnly`** (T17). El cliente es un navegador, así que el token deja de viajar
   en el cuerpo: `SameSite=Lax`, `HttpOnly`, `Secure` fuera de desarrollo. Sin token CSRF mientras el
   frontend siga siendo mismo-origen; se revisa el día que haya un origen distinto.

Orden: primero sesión en el navegador (T17, T18), después el guard (T19), y recién ahí los dominios.
Sin T19 no hay nada que proteger; sin T17/T18 no hay forma de ejercitar T19 desde el producto.
Cada dominio entra en tres cortes (migración → dominio y repositorio → HTTP) más su corte de frontend,
para que cada uno quede cerca de las 400 líneas de review.

Fuera de E2, a propósito: facturación (S2), notificaciones al paciente, adjuntos, y users CRUD con
invitaciones (S17). T15 sigue pendiente y se hace en E3, con dominios reales sobre los que razonar; T16
se cierra junto con T19, porque los tests de la capa HTTP cubren justamente el guard nuevo.

Riesgo de la etapa, para que quede dicho: T17–T32 son ~16 cortes y del orden del doble de código que
E1. Y hasta E3, la única barrera entre un usuario autenticado de un consultorio y la historia clínica de
sus pacientes es el guard grueso del punto 3.

**L15 — E2/T17: el refresh grant pasa a cookie `HttpOnly` (commiteado)**

Cambio de contrato, no cosmético: `POST /auth/login` y `POST /auth/refresh` ya no devuelven
`refreshToken` en el cuerpo; setean `aveniq_refresh` con `HttpOnly`, `SameSite=Lax`,
`Path=/api/v1/auth` y `Secure` fuera de desarrollo. `POST /auth/logout` la borra con
`Max-Age=0`. El cuerpo sigue aceptando el token como fallback para clientes que no son
navegador (tests, CLI), y la cookie gana cuando llegan las dos.

¿Por qué importa: el refresh es la mitad de vida larga del par (30 días). En el cuerpo,
todo cliente estaba obligado a guardarlo donde JavaScript lo lee, y un XSS pasaba a ser
toma de cuenta completa. El access token sigue en el cuerpo: es corto (15 min) y el cliente
lo necesita en memoria para el header `Authorization`.

Evidencia end-to-end (API en `8081`, tenant y usuario reales):

| Paso | Resultado |
| --- | --- |
| login | 200; `Set-Cookie: aveniq_refresh=v1.…` con `HttpOnly`, `SameSite=Lax`, `Max-Age=2592000` |
| cuerpo del login | 0 ocurrencias de `refreshToken`; campos: `accessToken`, `tokenType`, `expiresIn`, `refreshExpiresAt`, `user` |
| refresh con **solo** la cookie, sin body | 200 y cookie rotada |
| reuso de la cookie anterior | 401 "already used; the session chain was revoked" |
| la cookie rotada después del reuso | 401 (cadena muerta) |
| logout | 204 con `aveniq_refresh=; Max-Age=0; …` |
| refresh tras logout | 401 |
| `openapi.json` | declara el parámetro cookie |

Un detalle que costó un ciclo y queda fijado por test: `http.Cookie` serializa
`MaxAge: -1` como `Max-Age=0`. Mi primer test esperaba `Max-Age=-1` y falló; el test estaba
mal, no el código. La RFC 6265 define `Max-Age=0` como "expirar ya", que es exactamente la
instrucción de borrado. Es la clase de aserción que conviene tener escrita: si alguien
"arregla" el `-1` del código para que coincida con el número del wire, rompe el borrado.

Deuda declarada, no olvidada: no hay token CSRF porque el frontend es mismo-origen y
`SameSite=Lax` ya bloquea POST cross-site. El día que haya un origen distinto (o un
subdominio sirviendo la app) hay que sumarlo. Y en producción conviene evaluar el prefijo
`__Host-`, que exige `Secure` y `Path=/`, incompatible con el path acotado que usamos hoy.

Pendiente de E2: T18 login en el frontend, T19 guard de tenant y rol, y los tres dominios.

**L16 — E2/T18: sesión en el navegador (commiteado)**

Decisión del usuario, entre tres opciones: **memoria + coordinación entre pestañas**. El access
token vive solo en un store en memoria; nunca en `localStorage` ni `sessionStorage`.

El detalle que obligó a elegir con cuidado, y que conviene no olvidar: **cada refresh gasta el
token presentado, y el servidor responde a un token gastado revocando la cadena entera**. Con dos
pestañas abiertas, cada una con su propio ciclo de refresco, la segunda presenta un token que la
primera ya gastó, y las dos quedan deslogueadas. Eso no es un bug del servidor: es la detección de
reuso de T14 haciendo su trabajo. El cliente es el que no puede provocarla.

Cómo se resolvió:

- `navigator.locks` (Web Locks) serializa el refresco: una sola pestaña lo ejecuta.
- `BroadcastChannel` publica el token resultante; las demás lo adoptan en vez de rotar por su
  cuenta.
- Al montar, cualquier pestaña sin token pide uno bajo el lock, y dentro del lock vuelve a
  verificar si ya hay sesión: si otra pestaña refrescó mientras esperaba, no gasta otra rotación.
- Un temporizador refresca a los ~14 minutos, no al recibir un 401: un request que falla por token
  vencido ya es un request perdido.

Evidencia observada (Next en `3000` con `API_ORIGIN` a la API local):

| Verificación | Resultado |
| --- | --- |
| `pnpm typecheck` | limpio |
| `pnpm build` | limpio; rutas `/` (dinámica) y `/login` (estática) |
| `GET /login` | 200 con los tres campos (`tenantSlug`, `email`, `password`) y el botón |
| `GET /` | 200; el gate renderiza "Verificando sesión…" |
| `POST /api/v1/auth/login` vía el proxy de Next | 200 y `Set-Cookie` llega al navegador |
| `POST /api/v1/auth/refresh` con **solo** la cookie, vía el proxy | 200 |

Ese último par importa: confirma que el proxy mismo-origen de `next.config.ts` no rompe ni el
`Set-Cookie` ni el path acotado de la cookie.

Límite honesto de esta verificación: **la coordinación entre pestañas no se ejercitó en tiempo de
ejecución**. No hay automatización de navegador en el proyecto, así que Web Locks y
`BroadcastChannel` están verificados por tipos y revisión, no por una prueba. Un smoke test con
Playwright —dos contextos, refresco simultáneo, sesión viva— corresponde a T32.

Riesgo declarado que T19 debe cerrar: el gate es de UX, no de seguridad. `page.tsx` sigue siendo un
Server Component que consulta la API antes de que el gate corra en el browser, así que el payload
renderizado contiene los consultorios aunque el visitante no tenga sesión. Hoy la API no exige token
para `/tenants`; en cuanto T19 lo exija, el gate pasa a acompañar a una barrera real en vez de
sustituirla.

`Frontend/AGENTS.md` entra al repo porque lo escribe `next dev` en cada arranque y el propio archivo
pide commitearlo en vez de pelear con el árbol sucio.

**L17 — E2/T19: el tenant sale del token y las rutas de dominio exigen identidad (commiteado)**

Hasta este corte, la sesión del navegador era una idea de UX: `/tenants` respondía a cualquiera.
Ahora no.

- `GET /api/v1/tenants` y `GET /api/v1/tenants/{slug}` exigen bearer token y resuelven la práctica
  desde el claim `tid` **firmado**, no desde la URL ni del cuerpo. `app.tenant_id` deja de ser
  elegible por el llamador.
- `GET /tenants` cambia de semántica: devuelve **la práctica de la sesión**, una sola. La vista
  plataforma-wide es de operador y no tiene ruta todavía; mantener la lista completa habría dejado
  un endpoint que enumera consultorios detrás de un guard.
- Un slug ajeno responde **404**, no 403. Confirmar que otra práctica existe ya es información.
- Guard de rol grueso: owner, admin, professional. `accountant` recibe 403.
- `POST /tenants` queda **público a propósito**: es la única puerta por la que una práctica puede
  existir. E3 lo convierte en signup verificado con rate limiting. Está escrito como decisión, no
  como olvido.

Consecuencia arquitectónica que hay que registrar, porque invierte lo decidido en E0: **el panel
pasa a ser Client Component**. El access token vive en memoria del navegador, así que el servidor no
tiene credencial para pedir datos en nombre del usuario; un Server Component ahí recibe 401. Lo que
sigue igual es la frontera que importaba: `API_ORIGIN` es server-only y todo pasa por el proxy
mismo-origen. Y el formulario de alta de consultorio sale del panel: una práctica se crea desde
afuera, en el onboarding, no desde adentro de una sesión. Vuelve en E3 como pantalla pública.

El cambio de `port.TenantRepository` (se agregó `ByID`) rompió los dos dobles de test que lo
implementan, que es exactamente lo que se espera de un puerto: los ajustes aparecieron en el build,
no en producción.

Evidencia end-to-end (API real, tenant y usuarios reales: owner y accountant):

| Caso | Resultado |
| --- | --- |
| `GET /tenants` sin token | 401 |
| `GET /tenants/{slug}` sin token | 401 |
| `GET /tenants` con owner | 200, **1** ítem, `slug=e2e-t14` |
| `GET /tenants/e2e-t14` con owner | 200 |
| `GET /tenants/consultorio-sur` con owner | 404 (existe, pero no es mía) |
| `GET /tenants` con accountant | 403 |
| `GET /auth/me` con accountant | 200 (identidad, sin guard de rol: correcto) |
| `POST /tenants` sin token | 201 (onboarding público) |

Suite Go completa (con y sin DSN), `gofmt` limpio, `sqlc generate` idempotente, `pnpm typecheck` y
`pnpm build` limpios; el build ahora marca `/` como estática, porque ya no consulta la API en el
servidor.

Lo que este corte **no** trae: los tests de la capa HTTP completa (T16). Se agregaron dos unitarios
reales —`bearerToken` con 9 casos y la ausencia de identidad sin middleware— pero ejercitar el router
entero con dobles de puertos sigue siendo T16, y ahora tiene un motivo más claro: el guard nuevo es
justo lo que hay que fijar con tests. Riesgo aceptado y escrito desde L14: un `assistant` queda
afuera del dominio aunque en la práctica pueda necesitar ver la agenda.

**L18 — E2/T20: esquema de pacientes (commiteado)**

Migración `0004` (commiteada en `2cf9dd7`), aplicada a la base local (`goose` → versión 4) y
verificada con un test que corre **como el rol de aplicación**, no como el dueño.

Decisiones de esquema que quedan fijadas:

- **Documento opcional como par, no como dos campos.** Tipo sin número (o al revés) es una fila a
  medio llenar que no se puede cruzar con nada: `patients_document_complete` lo prohíbe.
- **Único por tenant, compartible entre tenants.** Índice único parcial sobre
  `(tenant_id, document_type, document_number)`. La misma persona puede ser paciente de dos
  consultorios; el mismo documento, una sola vez en cada uno.
- **`full_name` es lo único obligatorio.** Exigir documento empujaría a registrar a alguien en las
  notas administrativas, donde no se valida nada.
- **Baja lógica, nunca `DELETE`.** `is_active` existe porque `0005` va a colgar notas clínicas de
  esta fila: un borrado o se lleva la historia por cascada o falla en la FK. El índice de listado es
  parcial (`WHERE is_active`).
- **Condición fiscal como conjunto cerrado** de los cuatro valores que AFIP acepta, y **CUIT con
  forma de 11 dígitos**: un typo tiene que fallar en el formulario y no en la plataforma de
  facturación.
- **`administrative_notes` no es clínica.** Está dicho en el comentario de la columna, porque es
  exactamente donde la información clínica se filtra cuando no hay otro lugar.

**Lo que L14 mandó verificar en vez de confiar, verificado.** La pregunta era si los
`ALTER DEFAULT PRIVILEGES` de `0003` alcanzan a una tabla creada por una migración posterior.
Respuesta: **sí**. La migración `0004` tiene **cero** sentencias `GRANT`, y el rol `aveniq_app`
inserta, lee y filtra sin que nadie le otorgue nada.

Evidencia (`TestPatientsSchemaPrivileges`, 5 subtests, todos verdes):

| Caso | Resultado |
| --- | --- |
| `aveniq_app` inserta en `patients` sin GRANT explícito | OK |
| tenant B cuenta pacientes de A | 0 |
| tenant A se cuenta a sí mismo | > 0 |
| sin `app.tenant_id` | 0 filas (cierra por defecto) |
| insert con `tenant_id` ajeno | `SQLSTATE 42501` |
| mismo documento dos veces en un tenant | `SQLSTATE 23505` |
| mismo documento en otro tenant | permitido |

`go test ./...` verde con y sin DSN; `gofmt` limpio; `sqlc generate` idempotente y agrega el modelo
`Patient` (+ `CreatePatient`/queries vendrán en T21).

Nota de higiene: el test de esquema reusa `newScratchDatabase`, `migrate` y `seedTenants` de la
suite existente y agrega un helper local `withTenantSetting`, porque `set_config` transaccional es
la única forma que RLS lee y no estaba expuesto como utilidad de test.

**L19 — E2/T20b: el país es dato, no una rama (commiteado)**

Corrección de una suposición mía, hecha por el usuario: **0004 asumía Argentina**. Estaba horneado en
tres lugares —`CHECK` de `document_type` con DNI/LC/LE/CUIT, `patients_cuit_shape` de once dígitos, y
`fiscal_condition` con la lista de AFIP— y ninguno sobrevive a España, Portugal o Brasil.

Se arregló **antes** de escribir el dominio (T21), que es el único momento en que sale barato: la tabla
estaba vacía. Después de T21 habría sido una migración de datos de identidad.

Decisiones del usuario: países iniciales AR, ES, PT, BR; **el país se elige por consultorio y por
paciente**, con herencia del consultorio cuando el paciente no lo define.

### El modelo

`countries`, `document_kinds`, `tax_id_kinds` y `fiscal_conditions`. Cada uno lleva lo que el dominio
necesita para validar sin conocer el país: `pattern` (forma canónica), `normalizer` (`digits`,
`alnum_upper`, `as_is`) y `checksum` (nombre de la estrategia en Go: `ar_cuit`, `es_dni`, `es_nie`,
`pt_nif`, `br_cpf`, `br_cnpj`, `pt_cc`). Agregar un país es insertar filas; agregar una estrategia de
verificación es una entrada en un mapa, no un `switch` por capa.

`tax_id_kinds` es una tabla **separada** de `document_kinds` a propósito: con una sola tabla y un flag
`is_tax`, ninguna FK podría exigir "este código tiene que ser fiscal", y ese chequeo terminaría en un
trigger.

Una limitación queda escrita en la migración para que nadie la reintente: **un `CHECK` no puede leer
otra tabla**, así que el `pattern` por país lo aplica el dominio. La base se queda con lo que sí puede
sostener declarativamente: el tipo existe *y pertenece al país de la fila*.

### Cambios en `patients`

- `country` (FK a `countries`), que el adaptador escribe siempre resuelto — el paciente hereda el del
  consultorio cuando no lo define, así ninguna fila lleva documento sin país contra el cual validarlo.
- `document_normalized` y el índice único reconstruido sobre `(tenant_id, document_type,
  document_normalized)`: `30.111.222` y `30111222` son la misma persona.
- `cuit` → `tax_id` + `tax_id_kind`, con FK a `tax_id_kinds`.
- `fiscal_condition` pasa a FK a `fiscal_conditions` por país: `monotributo` ya no es válido en Portugal.
- Los catálogos quedan de **solo lectura** para `aveniq_app` (`REVOKE INSERT, UPDATE, DELETE`): agregar
  un país es una migración, no un request.

### Un bug que encontró mi propio test

La primera versión de `patients_document_complete` exigía que el país estuviera **ausente** cuando no
hay documento. El test de condición fiscal lo rompió: un paciente con condición fiscal y sin documento
es el caso normal de cualquier consultorio que empieza. Corregido: el país se exige cuando hay algo
que validar, no cuando hay documento.

Evidencia (`TestPatientsCountryModel`, 6 subtests, todos verdes):

| Caso | Resultado |
| --- | --- |
| país por defecto del tenant | `AR` |
| NIE español con número alfanumérico | aceptado |
| NIE bajo `AR` | `SQLSTATE 23503` |
| documento sin país | `SQLSTATE 23514` |
| `monotributo` bajo `AR` / bajo `PT` | aceptado / `23503` |
| mismo documento normalizado dos veces en un tenant | `23505` |
| `aveniq_app` lee catálogos | OK |
| `aveniq_app` inserta un país | `SQLSTATE 42501` |

Y el test de T20 tuvo que actualizarse: sus inserts de documento ahora necesitan país y forma
normalizada. Es la consecuencia esperada de un modelo más estricto, no una regresión.

`goose up` + `goose down` + `goose up` verificado sobre la base local; suite completa con y sin DSN en
verde; `sqlc generate` idempotente (agrega `Country`, `DocumentKind`, `TaxIDKind`, `FiscalCondition`).

**Renumeración:** la historia clínica pasa a ser la migración `0006` (T24) y la agenda `0007` (T28).

**L20 — E2/T21: dominio y persistencia de pacientes (commiteado)**

Tres cortes en `feat/e2-t21-patient-domain`: dominio (`50cb193`), corrección de precisión de
timestamps (`db2f998`) y persistencia (`b36a756`).

### El dominio no sabe en qué país está

Una regla de país llega **como dato** (`DocumentKind`: `pattern`, `normalizer`, `checksum`) y el
agregado la aplica. Agregar un país es una fila de catálogo más una entrada en
`map[string]func(string) error`; no hay un `if country == ...` en ninguna capa.

Orden del pipeline, y el orden es la mitad del diseño: **normalizar → patrón → dígito verificador**.
Normalizar primero es lo que hace que `30.111.222` y `30111222` sean la misma persona y que un NIE
en minúsculas no burle el índice único.

Estrategias implementadas y verificadas con vectores conocidos: `ar_cuit` (mod 11 con pesos),
`br_cpf`, `br_cnpj`, `es_dni` (tabla de 23 letras), `es_nie` (X/Y/Z como 0/1/2), `pt_nif`.
**`es_nif` y `pt_cc` quedan como `shapeOnly`, escrito por nombre**: el patrón sigue rechazando
basura y el hueco se encuentra buscándolo, en vez de descubrirse cuando un dígito inválido pasa.

**Una estrategia desconocida falla cerrado.** Si el catálogo nombra un `checksum` que nadie
implementó, el documento se rechaza. Saltearlo en silencio haría que todos los documentos de ese
tipo parezcan validados.

### Dos cosas que el código me obligó a cambiar

1. **`Reconstitute` con 17 parámetros posicionales.** Dos `*string` intercambiados compilan, corren,
   y escriben el contacto de emergencia en la dirección fiscal. Pasó a un struct `Stored`.
2. **Precisión de timestamps.** Postgres guarda microsegundos y `time.Now()` trae nanosegundos, así
   que "CreatedAt no cambió" dependía de dónde corriera la comparación. Lo encontró el test de
   edición; se corrigió en el agregado (`stored()`), que es el lugar más barato para que dominio y
   almacenamiento coincidan.

### Persistencia

Mismo molde que el repositorio de usuarios de T13, que ya había sido verificado adversarialmente:
`scoped()` que **se niega antes de tocar la base** en vez de caer al pool, **cero `WHERE tenant_id`**
en las queries (lo pone RLS), y los códigos del driver traducidos a centinelas del dominio:

| SQLSTATE | Se traduce a | Por qué |
| --- | --- | --- |
| `23505` en el índice del documento | `ErrDocumentTaken` | es un conflicto de negocio, no un error de driver |
| `23503` en una referencia al catálogo | `ErrDocumentInvalid` | "este país no tiene ese tipo" es lo que el llamador hizo mal |
| `42501` | `ErrInsufficientPrivilege` | un grant faltante no es un problema de scope |

El adaptador del catálogo corre **sin** scope de tenant a propósito: los catálogos son globales y
un caso de uso necesita normalizar el documento **antes** de abrir la transacción donde va a escribir.

**Migración `0006`**: `patients.country` pasa a `NOT NULL`. 0005 la dejó nullable porque un paciente
puede existir sin documento, pero el agregado siempre resuelve un país (elegido o heredado del
consultorio), así que un NULL solo podía significar una escritura que salteó el dominio. Moverlo al
esquema es lo que permite que el adaptador deje de tratar la columna como opcional.

Búsqueda: fragmento del nombre **o documento normalizado exacto**. Una coincidencia parcial sobre un
identificador es cómo la ficha de un paciente termina mostrándose por otro.

### Evidencia

- Dominio: 29 tests/subtests verdes, incluidos los seis algoritmos de dígito verificador con vectores
  reales (`20-12345678-6`, `529.982.247-25`, `11.222.333/0001-81`, `12345678Z`, `X1234567L`,
  `123456789`) y sus pares inválidos.
- Persistencia: 7 subtests de repositorio (alta y lectura con datos de país, documento duplicado,
  tipo inexistente para el país rechazado por la FK, scope ausente, invisibilidad cross-tenant,
  edición, filtros de listado) y 4 de catálogo.
- Suite completa con y sin DSN; `gofmt` limpio; `sqlc generate` idempotente.

### Efectos en el plan

`0006` corre la numeración otra vez: historia clínica pasa a `0007` (T24) y agenda a `0008` (T28).
Los tests de esquema de T20 y T20b se actualizaron porque `country` ahora es obligatorio — es la
consecuencia esperada de un invariante más fuerte, no una regresión.

Pendiente: T22 (HTTP de pacientes), T23 (frontend), T16 (tests de la capa HTTP) y T15 (matriz).

**L21 — E2/T22: casos de uso y HTTP de pacientes (commiteado)**

Dos cortes: capa de aplicación (`5182547`, delegada al writer) y HTTP con wiring (`5d467fb`, inline).
Fue el primer writer que aceptó la tarea desde T14.

### Lo que el worker entregó, verificado

Diez archivos en `internal/application/patient/`: seis casos de uso, `ProfileInput`/`PatientView` y un
`normalizeProfile` compartido. Verifiqué sin confiar en el reporte: `gofmt` limpio, `build`/`vet`
limpios, 18 tests verdes, y la propiedad que más importaba —**la normalización de catálogo corre antes
de `WithTenant`**— confirmada leyendo `create.go`: el único `WithTenant` envuelve el alta, y las
llamadas al catálogo viven en `normalizeProfile`, fuera.

`List` valida paginación en el caso de uso (rechaza `limit` fuera de 1..100 y `offset` negativo) en vez
de dejar que el driver devuelva `2201X`, que es lo que L10 había registrado.

### Lo que agregué en el corte de HTTP

Seis rutas, todas detrás del guard de rol de T19 y con el tenant saliendo del token. El mapeo de
errores es la parte que hace usable el formulario:

| Error | Respuesta |
| --- | --- |
| `*patient.ValidationError` | 422 con el campo |
| `patient.ErrDocumentInvalid` (tipo desconocido, dígito verificador) | 422 con el motivo |
| `patient.ErrDocumentTaken` | 409 |
| `patient.ErrNotFound` | 404 |
| `patient.ErrInvalidTransition` | 409 |

**No hay `DELETE`.** La baja es `POST /patients/{id}/deactivate`: la fila sobrevive porque la historia
clínica va a colgar de ella, y un `DELETE` que responde 204 estaría mintiendo sobre lo que pasó.

### Evidencia end-to-end (API real, base local, dos usuarios reales)

| Caso | Resultado |
| --- | --- |
| alta con `30.111.222` | 201, `number` tal cual se tipeó, `country=AR`, `isActive=true` |
| el mismo documento como `30111222` | 409 |
| NIE bajo AR (el catálogo no lo tiene) | 422 |
| NIE español con dígito verificador inválido | 422 |
| NIE español válido (`x-1234567-l`) | 201 |
| nombre en blanco | 422 |
| sin token / con `accountant` | 401 / 403 |
| detalle, PATCH y baja lógica | 200, 200 (`isActive=false`), 200 |
| listado con `activeOnly=true` tras la baja | 0 filas |
| reactivación | 200 (`isActive=true`) |
| id inexistente | 404 |
| `limit=500` | 422 |

### Un falso positivo que vale registrar

La primera pasada mostró que buscar `Lucía` devolvía 0 filas, y parecía un bug de búsqueda con acentos.
No lo era: los bytes guardados eran `efbfbd` (U+FFFD) porque **mi terminal mandó Latin-1, no UTF-8**.
Repetido con el cuerpo en UTF-8 crudo (`printf` con escapes), la fila se guardó como `c3b1` (ñ) y la
búsqueda acentuada devolvió su fila. Limpié las dos filas corruptas que había dejado en la base de
desarrollo.

Hallazgo real que queda anotado, de menor prioridad: **`encoding/json` reemplaza UTF-8 inválido por
U+FFFD en vez de rechazar el request**, así que un cliente que mande bytes mal formados guarda un
nombre corrupto en lugar de recibir un 400. Atajarlo exige validar el cuerpo crudo antes de decodificar;
queda para cuando haya más superficie de entrada, no para el MVP.

Pendiente: T23 (frontend de pacientes), T24 (historia clínica), T28 (agenda), T16 y T15.

**L22 — T16: HTTP layer tests (committed)**

Note on language: entries up to L21 were recorded in Spanish because the conversation was in
Spanish. Everything committed to the repository is now written in English (L19 of the Engram record
`aveniq/language-policy`), so this entry and the ones that follow are in English. Previous entries
stay as they were: they are history, not drafts.

### What was added

One file, `Backend/internal/interfaces/http/http_layer_test.go`, package `http_test`. It drives the
real router through `httptest` — real huma registration, real `requireRoles`, real `problem()` — with
in-memory doubles for `PatientRepository`, `DocumentCatalog`, `TenantScope`, `TenantRepository`,
`Clock` and `IDGenerator`.

Access tokens are minted directly with `authn.NewAccessTokens(...).Issue(...)` instead of going
through the login use case: the signed token is the contract the guard reads, and a test that had to
authenticate first would fail for two reasons at once.

Covered:

| Area | Cases |
| --- | --- |
| Authentication | no header on patients, create, tenants and me → 401; a token signed with a foreign key → 401 |
| Role guard | `accountant` → 403 on both domain routes, with no body leaked; `owner` → 200 |
| Cross-tenant isolation | a patient created with practice A's token is 404 by id and absent from the list under practice B's token, and readable by A |
| Error mapping | unknown document kind for the country → 422 naming the field; duplicate normalized document → 409; unknown id → 404; second deactivation → 409; editing a deactivated patient → 409; `limit=500` → 422 |
| Identity | `/auth/me` answers the tenant and role that came from the token |

### On evidence

**No RED was observed.** The tests were written against working code, so they are regression tests by
construction and passing proves nothing on its own. Verified by mutation instead: adding
`iam.RoleAccountant` to the allowed roles in `patient_handlers.go` makes
`TestDomainRoutesAreGuardedByRole` fail with `/api/v1/patients with accountant = 200, want 403`.
Reverted and green again.

That is the same gap L21 recorded for the UTF-8 false positive, and the reason the mutation step is
worth its two minutes: a test that has never failed is a hypothesis, not a guarantee.

### What this still does not cover

- `/auth/login`, `/auth/refresh` and `/auth/logout` at the HTTP level. Their use cases are covered by
  unit tests and the cookie helpers by `auth_cookie_test.go`, but the routes themselves are verified
  end-to-end only. Adding them needs doubles for the user and session repositories in this package,
  which is a slice of its own.
- The OpenAPI document is served but not asserted: no test fails if an operation loses its `Security`
  requirement or a schema drifts. Worth a small test when the frontend client is generated again.

### State of E1 and E2

E1 is now complete except T15 (permission matrix, invitations, trial sign-up), which L14 moved to E3.
E2 has the whole patient slice: schema (T20, T20b), domain and persistence (T21), application and HTTP
(T22), and the HTTP layer under test (T16). Remaining in E2: T23 (patient frontend), T24–T27 (clinical
record), T28–T31 (agenda), T32 (end-to-end verification).

**L23 — E2/T23: the patient screen (committed)**

`entities/patient` (types and labels), `features/patients` (table, form, detail) and
`app/patients` (the page), plus a link from the dashboard. `schema.d.ts` regenerated: it now carries
the six patient operations, which is what makes the screen type-check against the API instead of
against a hand-written copy of it.

### Product decisions the spec did not settle

- **The document kind select is filtered by the chosen country**, and changing the country drops a
  kind the new one does not have. The API would answer 422 anyway, but an offer that cannot be
  fulfilled is a bug in the offer, not in the server.
- **The document and the tax id are validated as pairs in the form** before the request. The server
  refuses a kind without a number; a receptionist should read that in the form, not as a failed
  request.
- **Deactivation lives in the detail panel**, not as a button per row: it is a deliberate act on a
  person's record, and a per-row button is one somebody clicks while scrolling.
- **Unknown document kinds render as the raw code.** The catalog grows by migration; a screen that
  hides what it does not recognise would show a patient with no document at all.
- The selected patient is re-read from the list after every change, so the detail panel cannot show
  stale data after an edit or a deactivation.

### Evidence and its limits

- `pnpm typecheck` clean after `pnpm build` regenerated the typed routes. Two errors were fixed on
  the way: `Link href="/patients"` needed the route map (same trap as T18), and `Notice` has no
  `neutral` tone.
- `pnpm build` clean; the route table now lists `/`, `/login` and `/patients`, all static.
- `GET /patients` served by `next start` → 200, and the HTML contains the session gate. That is the
  honest limit: without a browser the interactive flow — login, create, edit, deactivate — is not
  exercised. It is verified at the API level from L21 and by types at the client, not end to end
  through the UI.

Two environment notes from this session: the owner's dev server on port 3000 (PID 1272, started the
previous day) accepted the connection but never answered a request, and Next 16 refuses to start a
second dev server in the same directory, so the check ran against `next start` on 3001 instead. Worth
restarting that server before using the screen by hand.

**L24 — E2/T24: the clinical schema, and closing the foreign-key hole for good (committed)**

Migration `0007`. Two tables: `clinical_records` (1:1 with a patient: chief complaint, background,
objectives) and `clinical_notes` (one per encounter, with author and `encountered_at`). The split is
not cosmetic — mixing the stable frame with the running story is what makes a permission matrix
unable to say "the frame is administrative, the notes are clinical".

### The decision worth keeping

**The tenant travels inside the foreign keys.** A foreign key does not consult row-level security, so
`references patients (id)` would let a note hang off another practice's patient if someone knew the
UUID. That is the hole L10 recorded for sessions, and T14 had to close in Go with an explicit
visibility query.

For clinical data the guard belongs in the schema: `(tenant_id, patient_id) -> patients (tenant_id, id)`,
and the same for the author. It needed two unique indexes on the parents (`patients`, `users` on
`(tenant_id, id)`), added here.

This is the difference between a guarantee and a habit: the adapter can forget a visibility check; a
constraint cannot.

### Verified, including the mutation

`TestClinicalSchema`, 7 subtests, all green:

| Case | Result |
| --- | --- |
| application role writes both tables with zero GRANT statements | OK |
| a second record for the same patient | `23505` |
| a note pointing at another practice's patient | `23503`, and nothing written |
| a note signed by a user of another practice | `23503` |
| blank content | `23514` |
| tenant B sees A's clinical rows | 0 |
| no `app.tenant_id` | 0 rows on both tables |

**The mutation matters, and the first attempt was invalid.** Replacing the composite key with a
syntax error made the test fail for the wrong reason — the migration did not apply at all — which
proves nothing. The valid mutation, dropping the tenant from the key, produced exactly the failure the
test exists for:

```
clinical_schema_test.go:87: note pointing at a foreign patient: error = <nil>, want SQLSTATE 23503
--- FAIL: TestClinicalSchema/a_note_cannot_hang_off_another_practice's_patient
```

`error = <nil>` is the vulnerability itself: without the composite key the insert succeeds.

Also recorded in the schema, as comments, for the next reader: notes are never deleted (a correction
is a new note), and `encountered_at` is not constrained to the past because `now()` is not immutable
and a `CHECK` cannot express it — the domain validates that, not the database.

`goose up` / `down` / `up` verified on the local database; full suite with DSNs green; `sqlc generate`
idempotent (adds the two models).

### Next

T25 (clinical domain and repository), T26 (HTTP, which starts by giving `audit_log` a write path),
T27 (frontend), then the schedule in T28–T31 and T32 for the end-to-end pass.

**L25 — E2/T25: clinical domain and persistence (committed)**

`internal/domain/clinical` (record, note, errors), the `ClinicalRepository` port, the queries, the
adapter and its tests. `sqlc generate` adds `clinical.sql.go`.

### Where the invariants live, and why that split

| Invariant | Enforced by | Why not the other side |
| --- | --- | --- |
| One record per patient | the schema (`UNIQUE (tenant_id, patient_id)`) | it is a storage fact, and the adapter uses it as an upsert key |
| The patient and the author are in this tenant | the schema (composite FKs, 0007) | a foreign key cannot consult RLS, so the guard belongs in the key |
| Content not blank | both | the schema refuses it and the domain names the field |
| Author present | the domain | the token decides it; the column is NOT NULL, but "which claim" is not a schema question |
| **The encounter is not in the future** | **only the domain** | `now()` is not immutable, so a `CHECK` cannot express it. The schema comment says so, to stop the next reader from trying |
| Notes are never revised | the domain (no method) and the comment on the table | a delete would cascade clinical history away; an in-place edit erases who changed what |

### Two aggregates, one port

`ClinicalRepository` covers both, because the screen reads them as a unit and the writes share a
tenant transaction. Splitting it would create two seams that always move together — the kind of
abstraction that costs a decision every time it is touched and never pays for it.

### Verified

- Domain: 13 tests/subtests. **Mutation-checked**: removing the future-date check makes
  `TestNewNoteValidation/future_encounter` fail with `error = <nil>, want a ValidationError`. That is
  the one invariant no constraint can back up, so it is the one worth proving a test holds.
- Repository: 7 subtests — upsert creates once and updates after, notes append and list newest first
  with their author, a note cannot hang off another practice's patient (`ErrPatientNotVisible`), the
  rows are invisible across tenants, a missing record is `ErrNotFound`, everything is refused outside
  a tenant transaction, and a malformed id is a `ValidationError` naming the field rather than a
  driver error.
- Schema tests from T24 still green (7 subtests). Full suite with and without DSNs; `gofmt` clean;
  `sqlc` idempotent.

### Next

T26 (HTTP). It starts with the decision recorded in L10 and repeated in L24: `audit_log` cannot be
written by the application role when the row has no tenant (`42501`). Reading clinical data without a
trail is a compliance problem, and two routes are on the table — widen the policy, or a narrow
`SECURITY DEFINER` writer. The choice belongs to the owner, with the code in front of them.

**L26 — Audit log: correcting an overstated blocker, and a seeded development practice**

### The correction

L10, L24 and L25 all implied that `audit_log` "cannot be written by the application role". That is
imprecise, and the imprecision mattered: it made T26 look blocked behind a `SECURITY DEFINER`
function that nothing needs.

What the schema actually says (`0002`):

```sql
CREATE POLICY audit_log_tenant_isolation ON audit_log
    FOR ALL
    USING      (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
```

- An INSERT whose `tenant_id` equals the tenant set for the transaction **passes**.
- An INSERT with `tenant_id IS NULL` **fails** with `42501`, because `NULL = <uuid>` is not true.

A clinical access event always has a tenant: the record belongs to a practice and the reader belongs
to that practice. So it writes today, inside the same `WithTenant` as the read. No policy widening, no
`SECURITY DEFINER`.

The NULL case existed for platform events — the schema even documents it: `actors` "may be a support
operator outside the tenant", and the foreign key is `ON DELETE SET NULL`. E2 has no platform events.

**One real consequence worth recording.** `ON DELETE SET NULL` means that deleting a practice turns
its audit rows into NULL-tenant rows, which then match no policy and become unreadable by anyone. The
trail of a deleted practice is lost. When deletion becomes a feature (E3 or later), it has to become a
soft delete on `tenants` or a dedicated archival path — not a cascade.

What T26 still needs, and it is smaller than advertised:

1. Write the audit row inside the same transaction as the clinical read, so an unaudited read cannot
   commit.
2. Decide failure semantics. Recommendation: fail closed — if the audit insert fails, the read fails.
   It runs on the same engine in the same transaction, so a failure there means the database is
   already broken.
3. Make `audit_log` append-only for the application role: `REVOKE UPDATE, DELETE`. Today the `FOR ALL`
   policy lets an application bug delete the trail it is supposed to leave.

### The seeded practice

`scripts/local-seed.ps1` creates the practice `demo` and an owner `demo@aveniq.local`, idempotently,
with a development password printed on screen. Not a migration: a seeded practice with a known
password must never ship to production, and migrations run wherever the schema runs.

The argon2id hash is embedded because PowerShell cannot compute it; it was minted with the production
parameters, so the seeded login exercises the real verification path. Verified end to end: login 200
with `role: owner`, wrong password 401, and the patients endpoint answers an empty roster for the new
practice.

The script is written as UTF-8 **with BOM**: PowerShell 5.1 reads a BOM-less file as ANSI and mangles
accents, which would have silently corrupted a practice name the day somebody types one with a tilde.

**L27 — E2/T26: clinical HTTP, and the audit trail that makes reading it accountable (committed)**

Two slices: the audit path (`771c80f`) and the clinical endpoints (`fbbc46b`).

### The audit trail, finished

`0008` revokes UPDATE and DELETE on `audit_log` from the application role. SELECT and INSERT stay. The
policy was `FOR ALL`, which meant an application bug could rewrite or erase the trail it is supposed to
leave; privileges are what make "append-only" true rather than intended.

**Mutation-checked**: removing the revoke makes the schema test report
`updating the audit log: error = <nil>, want SQLSTATE 42501` for both UPDATE and DELETE.

The adapter writes through the tenant transaction in the context, never through the pool. If the audit
insert had its own connection, a read could commit while its trail did not — and a read without a trail
is the exact thing the table exists to prevent. Fail closed is nearly free here: same engine, same
transaction, so a failure means the database is already broken.

### The endpoints

Four routes under the patient they belong to, because that is how the data is read and how the E3 matrix
will reason: access is decided per patient, not per table.

| Route | |
| --- | --- |
| `GET /patients/{id}/clinical-record` | the frame, audited as `clinical.read` |
| `PUT /patients/{id}/clinical-record` | upsert of the frame, audited as `clinical.write` |
| `GET /patients/{id}/clinical-notes` | one page, newest encounter first, audited as `clinical.read` |
| `POST /patients/{id}/clinical-notes` | append, audited as `clinical.write` |

**The author is not a body field.** It comes from the verified token; a body field with that name would
let a client sign a clinical note as somebody else. The request type simply has no such field, which is
a stronger statement than validating one.

### Evidence

End to end, against the real API on the seeded `demo` practice:

| Step | Result |
| --- | --- |
| create patient | 201 |
| `PUT` record | 200 |
| `GET` record | 200, `chiefComplaint=Insomnio` |
| `POST` note | 201, `authorId` equals the logged user |
| `GET` notes | 200, 1 item |
| note dated in the future | 422 `clinical: invalid encountered_at: must not be in the future` |
| no token | 401 |
| another practice | 404 |

And the trail, read straight from the table:

```
clinical.write clinical_record por 5ad0f7fc
clinical.read  clinical_record por 5ad0f7fc
clinical.write clinical_note   por 5ad0f7fc
clinical.read  clinical_note   por 5ad0f7fc
```

Every entry attributed to the caller, in the order the operations happened.

Tests: `internal/application/clinical` has four (read is audited once and shares the transaction; a
broken audit fails the read; the note author is the caller; pagination is validated here), plus
`TestAuditLogAppendOnly` with four subtests against the real database. Full suite with DSNs green,
`gofmt` clean, `sqlc` idempotent.

### What this still does not do, deliberately

- **No per-role authorization.** Any owner, admin or professional of a practice can read every patient's
  clinical record of that practice. The permission matrix (T15, E3) is what will say "a professional
  sees their own patients"; until then the guarantee is "within the practice", not "within the
  treatment".
- Reading is audited; *which fields* were shown is not. The event records the entity and its id, not a
  summary of the content. That is enough to answer "who looked", which is what the trail is for.

**L28 — E2/T27: the clinical screen (uncommitted)**

`entities/clinical` (wire types and date helpers), `features/patients/clinical-panel` (ficha +
evoluciones) and a tab on the existing patient detail. `schema.d.ts` regenerated so the screen
type-checks against the four clinical operations, not a hand-written copy.

### Product decisions the spec did not settle

- **Historia clínica is a tab on the patient, not a route.** Access is decided per patient; a
  second page would be a second place to forget the session gate.
- **The clinical panel mounts only when that tab is opened.** Opening the administrative data of a
  patient must not write `clinical.read`. Switching patients resets to Datos so the previous
  record cannot linger.
- **404 on the frame is an empty form**, not an error. The first save creates the row. Any other
  status is a real problem.
- **Notes have no edit and no author field.** A correction is a new note. The encounter date is
  `datetime-local`, converted to RFC 3339; a future date is refused in the form before the 422.
- **Author UUIDs are not shown.** There is no user-name API yet (E3). Displaying the raw id would
  look like identity without being one.

### Evidence

- `pnpm typecheck` clean after `pnpm api:types` against the running API.
- Interactive flow (login, open a patient, save the frame, append a note) is verified in the
  browser against the local stack.

Pendiente de E2: T28–T31 (agenda), T32 (E2E). T15 sigue en E3.

**L29 — E2/T28–T31: agenda (uncommitted)**

The schedule is migration `0009` because `0008` already made `audit_log` append-only. `tenants.timezone`
defaults to `America/Argentina/Buenos_Aires`. Occurrences are rows; overlap is
`EXCLUDE USING gist` on live (non-cancelled) slots of the same professional. Series expansion
runs in the practice timezone so "every Tuesday at 18:00" does not slide on DST.

HTTP: `GET/POST /appointments`, attend/cancel, `POST/PATCH /appointment-series` and cancel remaining
scheduled occurrences. A series edit deletes future *scheduled* rows and rematerializes; attended
slots stay (L14).

Frontend: `/agenda`, week grid for the signed-in professional, one-off booking and weekly series.
`schema.d.ts` regenerated from the new OpenAPI.

### Evidence

- `go test` of domain, application, HTTP layer, and postgres schema tests (with DSNs) green.
- `pnpm typecheck` clean.
- Local `goose up` applied `0009` on the hermetic stack.

Pendiente de E2: T32 (E2E). T15 sigue en E3. The API process on :8080 must be restarted to serve
the new routes.

**L30 — E2/T32: Playwright journeys and OpenAPI client (uncommitted)**

Playwright against the local stack (`pnpm e2e`): login, two tabs calling
`window.__aveniqEnsureSession` in parallel without killing the session, then alta of a
patient, ficha + evolución, and a one-off booking that shows on the week grid.

The access token stays in memory; a cookie-only `GET /auth/me` from Playwright is 401
and is not a session proof. The two-tab proof is both tabs still showing "Cerrar sesión".
The booking must land inside the visible Monday–Sunday window — a +3 day slot from
Friday is next week and never appears. The patient name in the hidden `<option>` is not
a visible locator.

`schema.d.ts` regenerated from `http://127.0.0.1:8080/openapi.json` (`pnpm api:types`).
The hook `__aveniqEnsureSession` is assigned only when `NODE_ENV !== "production"`.

### Evidence

- `pnpm typecheck` clean.
- `pnpm e2e` 3 passed (Chromium): login, two-tab refresh, patient + clinical + agenda.

E2 (T17–T32) is closed on this machine. T15 remains in E3. Not on CI: the journeys need
Postgres, Redis, the API, the seed, and a browser.

**L31 — Decisiones de E3 (antes de codar)**

Tres decisiones tomadas en AskQuestion, registradas como S18–S20:

- Un professional ve **solo sus pacientes y sus turnos** (S18). Esto cambia el alcance de la historia
  clínica: deja de ser "dentro del consultorio" y pasa a ser "dentro de la relación del profesional con
  el paciente". Hay que definir qué pasa con un paciente que atienden dos profesionales.
- Existe el papel `assistant` con agenda y cadastro, **sin historia clínica** (S19).
- Los convites son **por enlace** y no hay email automático (S20). Por eso la verificación de la alta
  en trial (T36) queda abierta: no hay proveedor de correo.

Tareas T33–T38 en la tabla. T33 (matriz) va primero: T34–T38 dependen de los permisos que defina.

**L32 — Respuestas de E3: ficha compartida, HC con autorización, accountant solo facturación**

Dos decisiones más, verbatim en S21 y S22:

- **Ficha de identificación compartida** (nombre, ID, DNI, CUIT) dentro del consultorio. Es lo que
  cualquiera con acceso a pacientes puede ver, incluido el `assistant`.
- **Historia clínica solo con autorización** (S21). Esto desdobla el permiso de paciente: ver que
  existe y cómo se llama no es lo mismo que leer sus evoluciones. Un `assistant` ve la ficha de
  identificación y no la HC, en línea con S19.
- **`accountant` ve solo facturación** (S22). No ve agenda ni HC. Esto se suma a lo que T33 tiene que
  cerrar: la facturación (S2) todavía no existe, así que el papel queda con permisos vacíos hasta que
  exista ese dominio.

La autorización de HC queda definida en S23 (ver L33). Antes de T33 solo falta decidir si el paciente
también tiene que consentir (la respuesta del usuario apunta al profesional tratante como único
concedente, así que no hay paso del paciente en E3).

**L33 — Autorización de HC (S23)**

- La concede el **profesional tratante** a otro profesional del consultorio. El paciente no aparece en
  el flujo de E3.
- El **tratante ve la HC de sus pacientes por defecto**. La autorización es para terceros, no para él.
- Es **revocable sin plazo**. No hay fecha de vencimiento.

Consecuencias para el modelo de datos (T33–T34):

- Una tabla de concesiones `(tenant, paciente, profesional concedido, concedida por, revocada_at)`,
  con RLS forzado como toda tabla nueva (L14, regla 1).
- Ver la HC = el profesional es tratante del paciente **o** tiene una concesión activa para ese paciente.
- `assistant` y `accountant` nunca leen HC, con o sin concesión (S19, S22).
- La revocación no borra nada: se marca `revocada_at`, para mantener el rastro en la auditoría.

Snyk: el usuario indicó que no se usa en este proyecto. No se corre `snyk_code_scan` ni `snyk_auth`
en Aveniq.

**L34 — E3/T33: the permission matrix replaces the coarse role guard (uncommitted)**

`requireRoles(owner, admin, professional)` is gone. Domain routes ask `iam.Allows` /
`iam.AllowsAny` through `requirePermission`. The identity still comes from the token;
the matrix only answers "does this role have this verb".

Migration `0010` adds `schedule:read/write`, `tenant:read` and `clinical:grant`, and
drops `billing:read` from professional and assistant (S19, S22). Admin still has no
`clinical:*`. Owner still holds every catalog row.

| Role | Identification | HC | Agenda | Billing | Practice |
| --- | --- | --- | --- | --- | --- |
| owner | read/write | any + grant | read/write | all | read + settings |
| admin | read/write | — | read/write | read | read + settings |
| professional | read/write | own + grant | read/write | — | read |
| assistant | read/write | — | read/write | — | read |
| accountant | — | — | — | all | — |

Instance-level (which patient is "own", the grant table) is T38. `clinical:grant` is
seeded so that cut does not need another catalog change.

### Evidence

- `go test ./internal/domain/iam/` and `./internal/interfaces/http/` green.
- `TestPermissionMatrixDrift` green against a scratch database with the real migrations.
- HTTP: assistant lists patients (200) and is refused on HC (403); admin is refused on
  HC; accountant is refused on patients, tenants, clinical and appointments.

Pendiente de E3: T35 (invites), T36 (trial signup), T37 (frontend), T38
(instance-level + E2E). The running API process must be restarted to pick up the guard.

**L35 — E3/T34: cuentas del consultorio, directorio de autores y cambio de acceso (sin commit)**

El alta no entra en T34. `users.password_hash` es `NOT NULL` y solo el invitado puede elegir su
contraseña, así que una cuenta nace al aceptar una invitación (T35). Crear un usuario desde el
panel sin ese paso obligaría a inventar una contraseña temporal o a relajar el esquema.

Rutas (`0011` agrega `users:directory`):

| Ruta | Permiso | Quién |
| --- | --- | --- |
| `GET /users` | `users:read` | owner, admin |
| `GET /users/directory` | `users:directory` | owner, admin, professional, assistant |
| `GET /users/{id}` | `users:read` | owner, admin |
| `PUT /users/{id}/role` | `users:manage` | owner, admin (reglas abajo) |
| `POST /users/{id}/deactivate`, `/activate` | `users:manage` | owner, admin (reglas abajo) |

`users:directory` existe para que un profesional vea **quién** escribió una evolución sin ver los
emails de sus colegas. Es nombre, id y papel, nada más.

Reglas de cambio (`iam.AuthorizeChange`), que son la respuesta a "quién puede dejar el consultorio
sin dueño":

1. **Nadie cambia su propio acceso.** El único owner no puede degradarse; por eso el consultorio
   siempre conserva un owner. Un admin tampoco se cambia a sí mismo.
2. **Solo un owner otorga o toca el papel owner.** Un admin gestiona el personal de abajo y no
   reparte ni quita la cima.

Cada cambio corre en una sola transacción de tenant: carga, autoriza, persiste y escribe en la
auditoría (`user.role_changed` con `from`/`to`, `user.deactivated`, `user.activated`). Si la
auditoría falla, el cambio se revierte.

Errores: 403 con mensaje fijo cuando la regla lo impide (no dice qué regla), 409 si la cuenta ya
tiene ese papel o ya está en ese estado, 404 para cuentas de otro consultorio.

Lo que T34 **no** hace y queda explícito: filtrar el listado por papel o por nombre, y regenerar el
cliente OpenAPI (`schema.d.ts`), que pasa a T37 cuando el frontend lo consuma.

### Evidencia

- `go test ./internal/domain/... ./internal/application/... ./internal/interfaces/...` verde.
- `AuthorizeChange`: 7 casos (propio acceso, owner por admin, owner por owner, admin cediendo owner).
- HTTP: assistant 403 en `/users` y 200 en directorio; el directorio no trae email ni estado; accountant
  403 en directorio y detalle; cuenta ajena 404; trail con `from>to` y actor.
- `0011` aplicada en la base local; `TestPermissionMatrixDrift`, `TestRoleCatalogDrift` y
  `TestIsolation` verdes con base real.
- `go build ./...` limpio.

**L36 — E3/T35: invitaciones y aceptación con contraseña (sin commit)**

Una invitación es una oferta pendiente, no una cuenta. Solo al aceptarla nace la fila en `users`,
con la contraseña que elige el invitado (hash argon2id). Sin email: el owner o admin copia el
enlace de la pantalla (S20).

Decisiones:

- **Token** `inv1.<tenant-uuid>.<43 base64url>`, 32 bytes aleatorios. La base guarda el SHA-256 de
  la cadena completa. El segmento de tenant es solo una pista para abrir el scope correcto: el mismo
  secreto bajo otra práctica no coincide con ninguna fila.
- **Vigencia**: 7 días (`iam.InvitationTTL`).
- **Contraseña**: entre 12 y 256 caracteres, sin reglas de composición (`iam.ValidatePassword`).
  Violarla responde 422 y el enlace sigue vivo para reintentar.
- **Quién invita**: `users:manage` (owner, admin). Solo un owner invita como owner o retira una
  invitación de owner (`iam.AuthorizeInvitation`). Mismo criterio que cambiar papeles.
- **Email ya con cuenta en el consultorio**: 409 al **crear**, no al aceptar, para que el owner lo
  sepa mientras puede retirar la invitación.
- **Enlace público** (sin sesión): `GET /invitations/preview?token=` y `POST /invitations/accept`.
  Malformado, desconocido, aceptado, vencido o de otra práctica responden **410** con el mismo
  mensaje. Distinguirlos le diría a un extraño qué enlaces son reales.
- **Uso único**: el guard vive en el `UPDATE` condicional (`accepted_at IS NULL AND expires_at > $now`),
  no en Go. Aceptar crea la cuenta y marca la invitación en la misma transacción de tenant: si la
  marca pierde la carrera, la cuenta se revierte. Test real: 8 aceptaciones simultáneas, exactamente
  una gana.
- **Aceptar no inicia sesión**: responde 201 con `userId`, `email` y `role`, y el invitado entra
  después con la contraseña recién elegida. Así el flujo público no emite tokens ni cookies; si el
  frontend quiere entrar de una vez, se resuelve en T37 con el login existente.
- **Revocar**: borra una invitación pendiente (204). Una aceptada no se revoca (409) y queda como
  historia de quién entró y cuándo.
- **Autor eliminado**: `invited_by` pasa a `NULL` (`ON DELETE SET NULL`) y la invitación sigue
  vigente. Por eso `ReconstituteInvitation` no exige autor.
- **Auditoría** en la misma transacción: `invitation.created` y `invitation.revoked` (con `role`),
  `invitation.accepted` (con `role` y `user_id`, el actor es la cuenta nueva).

Piezas: `0002` ya tenía la tabla `invitations` con RLS forzado, así que **no hay migración nueva**.
Se agregaron `queries/invitations.sql` (sqlc regenerado), `port.InvitationRepository`, el adaptador
`postgres.InvitationRepository`, el paquete `application/invitation`, `invitation_handlers.go`,
`authn.NewInvitationToken`/`ParseInvitationToken`, y en `problem()` los casos `ErrEmailTaken` → 409 e
`ErrInvitationUnusable` → 410.

Lo que T35 **no** hace: rate limit de las rutas públicas (T36, junto con el trial signup que comparte
la exposición), envío por email, ni pantallas (T37).

### Evidencia

- `go vet ./...` y `gofmt -l` limpios; `go test ./... -count=1` verde.
- Dominio (`invitation_test.go`): normalización del email, vigencia exacta, aceptada no reutilizable,
  matriz de `AuthorizeInvitation`, reconstitución sin autor, política de contraseña en los bordes.
- Token (`invitation_token_test.go`): ida y vuelta, unicidad, hash que cubre el tenant, 5 formas
  inválidas.
- HTTP (`invitation_routes_test.go`): ciclo completo, reglas por papel, enlace de otra práctica
  rechazado, revocación, expiración y contraseña corta.
- Postgres real (`invitation_repository_test.go`): aislamiento entre prácticas, escopo obligatorio,
  carrera de aceptaciones, historia inmutable y convite que sobrevive a la baja de su autor.

Pendiente: reiniciar la API (`go run main.go`) para cargar las rutas de invitación. T36 (trial
signup y rate limit de rutas públicas), T37 (pantallas y `schema.d.ts`), T38 (reglas de instancia y E2E).

**L37 — Decisiones de E3/T36: alta de consultorio en trial**

- **Duración del trial: 14 días.** Se fija al crear el consultorio (`trial_ends_at`, migración `0012`).
  El vencimiento no bloquea todavía; el paso a pago queda fuera de E3.
- **Rate limit en Redis**, compartido entre instancias. Aplica al signup público de T36 y también a
  las rutas públicas de invitaciones (preview y accept), que quedaron sin límite en T35.

Pendiente al decidir: confirmar el cliente Redis y definir los umbrales. Resuelto en L38.

**L38 — E3/T36: alta de consultorio en trial implementada (sin commit)**

Decisiones:

- **Alta pública**: `POST /api/v1/signup` crea el consultorio en trial y su owner en una sola
  transacción de tenant (consultorio, usuario y auditoría `tenant.registered`). Si la auditoría falla,
  no queda ni consultorio ni owner. Responde 201 con `tenant`, `owner` (con `emailVerified: false`) y
  `Location: /api/v1/tenants/{slug}`.
- **Sin sesión al registrarse**: el owner entra después con el login existente, igual que el invitado
  de T35.
- **Se retira `POST /api/v1/tenants`**: el alta anterior no creaba owner y no tenía límite. Ahora la
  ruta responde 405. `tenantapp.CreateUseCase` queda sin uso HTTP; decidir si se borra.
- **Límites** (`interfaces/http/ratelimit.go`):
  - `signup`: 5 intentos por cliente cada 1 hora.
  - `invitation-link`: 30 intentos por cliente cada 10 minutos, en preview y accept. Es por IP, no por
    token.
  - Fail closed: si Redis no responde, la ruta devuelve 503 en vez de dejar pasar.
- **Cliente = IP**: se toma de `RemoteAddr`, que chi `RealIP` reescribe desde `X-Forwarded-For` y
  `X-Real-IP`. Esto solo es seguro detrás de un proxy que sobrescriba esos headers. Es una condición
  del despliegue, no del código.
- **Trial**: `trial_ends_at` se guarda en la fila del tenant (default de 14 días para el seed). El
  vencimiento todavía no se aplica.
- **Verificación por email**: pendiente de proveedor. El alta deja `emailVerified: false`.

Piezas: migración `0012_tenant_trial.sql`, `tenant.TrialDuration`, `port.RateLimiter`,
`redisx.RateLimiter` (script Lua: INCR, y PEXPIRE solo en el primer intento), `application/signup`,
`interfaces/http/signup_handlers.go` y `ratelimit.go`.

Generación: `sqlcgen/tenant.sql.go` y `sqlcgen/models.go` se regeneraron con sqlc v1.31.1 (binario local,
`go run` se colgó descargando dependencias). El resultado coincide byte a byte con la edición previa.

Evidencia:

- `go vet ./...` limpio.
- `go test ./... -count=1` verde con Postgres y Redis reales (`TEST_DATABASE_URL`,
  `TEST_APP_DATABASE_URL`, `TEST_REDIS_ADDR`), sin pruebas saltadas.
- Redis (`redisx/ratelimit_test.go`): conteo, aislamiento por clave, ventana fija que no se extiende,
  reinicio al vencer, entradas inválidas.
- Postgres (`signup_repository_test.go`): alta atómica, nada queda si falla la auditoría, slug tomado
  responde 409.
- HTTP (`signup_routes_test.go`): alta completa, rechazos sin efecto, límite por cliente, 503 con el
  limiter caído, límite de enlaces de invitación y `POST /tenants` ya no público.

Pendiente:

- Reiniciar la API (`go run main.go`) para cargar las rutas nuevas.
- Verificación por email y vencimiento del trial: sin proveedor y sin enforcement todavía.
- T37 (frontend) y T38 (reglas de instancia y E2E).

**L39 — E3/T37: pantallas de usuarios, invitación, aceptación y registro (sin commit)**

Decisiones:

- **`/usuarios`** es para owner y admin. Los demás roles ven un aviso, no la lista. La UI oculta lo que
  la matriz prohíbe (`canManageAccounts`, `mayGrant` en `entities/iam/model.ts`), pero el API decide:
  nadie cambia su propio acceso y solo el titular toca el rol titular.
- **Enlace de invitación** (`/invitacion?token=…&consultorio=slug`): se muestra una sola vez en la
  pantalla del owner. El slug viaja en el enlace porque la aceptación no dice a qué consultorio entrar;
  la sesión trae el `tenantId`, así que el slug se resuelve desde `GET /api/v1/tenants`.
- **Aceptación pública**: primero una vista previa (email, rol, vencimiento), después nombre y
  contraseña con la misma regla del API (12 a 256 caracteres). Cualquier enlace inutilizable muestra
  un solo mensaje, igual que el 410 del API. Aceptar no inicia sesión: el éxito enlaza a
  `/login?consultorio=slug` y el login precarga el consultorio.
- **Registro público** (`/registro`): el slug se sugiere desde el nombre hasta que la persona lo edita a
  mano. La pantalla dice que el email todavía no está verificado.
- **Dashboard**: el enlace "Usuarios" aparece solo para owner y admin.
- **Contrato**: `schema.d.ts` regenerado desde el API en vivo (`pnpm api:types`).

Evidencia:

- `pnpm typecheck` y `pnpm build` limpios. Las rutas nuevas compilan: `/usuarios`, `/registro`
  estáticas; `/invitacion` y `/login` dinámicas por `searchParams`.
- Navegador contra el dev server y el API real, flujo A–K: login con consultorio precargado; cuentas
  con "(vos)" y controles deshabilitados; invitación con enlace; aceptación; segundo uso del enlace
  responde "Enlace no válido"; rol profesional sin acceso a `/usuarios`; cambio de rol, baja y
  reactivación; registro con slug sugerido; validación de slug; enlace a `/registro` desde el login.
- `pnpm e2e` (Chromium instalado con `pnpm e2e:install`): 2 de 3 pasan. El journey de paciente falla al
  reservar el turno con `That professional already has an appointment in that interval`. El spec
  reserva siempre el mismo horario y la base de desarrollo acumula turnos de corridas anteriores. No
  toca las pantallas de T37; se resuelve aislando datos en T38.

Lo que cambió en el entorno de desarrollo:

- Se aplicó `goose up` a la versión 12 (`0012_tenant_trial.sql`). Antes el API respondía 500 en
  `/api/v1/tenants`.
- Quedaron datos de prueba: la cuenta "Invitada T37" (en Recepción, activa) y el consultorio
  `consultorio-prueba-t37` (trial).

Hallazgo fuera de T37, pendiente para T38:

- `GET /api/v1/tenants` no filtra por consultorio (`ListTenants` no tiene scope y la tabla `tenants`
  no tiene RLS). Cualquier sesión ve la lista de todos los consultorios, y el dashboard la muestra. Hay
  que acotarla a la sesión o restringirla a la plataforma.

Pendiente:

- Lista de cuentas y de invitaciones con `limit=100` y sin paginación. Suficiente para un consultorio
  chico; revisar cuando haya más.
- Verificación de email y vencimiento del trial, igual que en L38.
- Aislar los datos del E2E de paciente y turno para que la suite sea repetible.

**L40 — E3/T38: decisiones de instancia (antes de codar)**

Respuestas de AskQuestion y reglas que se derivan:

- **Tratante** (patients.treating_professional_id): campo explícito, un paciente un tratante. Un
  professional que da de alta un paciente queda como su tratante. Owner y admin lo reasignan. Los
  pacientes anteriores a T38 quedan sin tratante hasta que el owner o admin los asigne.
- **Agenda**: un professional agenda solo con sus pacientes (los que tiene como tratante). Owner, admin
  y assistant agendan con cualquier paciente.
- **Concesión de HC** (S23): la da solo el tratante, a un profesional del consultorio. Da lectura de la
  ficha y de la HC de ese paciente. **No** da permiso para agendar. Decisión mía, revisable.
- **Alcance del professional**: ve sus pacientes (tratante) y los pacientes concedidos, y de los turnos
  solo los suyos. Un paciente fuera de su alcance responde 404, no 403, para no revelar que existe.
- **Tenants**: GET /api/v1/tenants se acota al consultorio de la sesión. Cierra el hallazgo de L39.

**L41 — E3/T38: pruebas E2E de aislamiento y frontend de instancia (cerrado en 82a9e79)**

Decisiones:

- **Historia clínica en solo lectura sin ficha escrita**: el grantee ve la ficha vacía con el aviso
  "Tenés acceso de lectura. Solo el profesional tratante escribe esta ficha." Un 404 con el paciente
  ya cargado significa que el tratante todavía no guardó la ficha, no que falte acceso. Un grant
  revocado sigue dando 403 y muestra el error real. Revisable.
- **Reserva en E2E**: el spec prueba horas en punto entre 8 y 19 hasta encontrar un hueco libre del
  profesional. Los turnos duran 45 minutos, así que dos horas en punto nunca se solapan.

Evidencia:

- `pnpm e2e`: 6 de 6 pasan, en dos corridas seguidas (Chromium, 1 worker). Cubre el journey del
  profesional (e2) y las tres pruebas de aislamiento (e3-care): solo ve sus pacientes, el assistant
  lee el padrón sin historia clínica, y el grantee lee, no escribe ni agenda, y pierde la lectura al
  revocar.
- `pnpm typecheck` limpio.

Hallazgos corregidos en esta corrida (todos en los tests o en la ficha, ninguno en las reglas de
dominio):

- La búsqueda por "E3 <sello>" no encontraba nada: el nombre lleva una palabra en el medio ("Propio",
  "Tratado"). Ahora se busca por el sello numérico, que sí es subcadena de ambos.
- El selector de paciente en agenda no resolvía con `getByLabel(…, { exact: true })`. Sin `exact` sí.
- Un grantee sin ficha escrita veía "No tenés acceso a esta historia clínica." (404 mal leído).
- La reserva del journey chocaba con turnos de corridas anteriores del mismo profesional.

Entorno:

- La API en 127.0.0.1:8080 ya sirve el código nuevo: el spec publica `clinical-grants`,
  `clinical-grants/{grantId}/revoke` y `treating-professional`.
- La base de desarrollo acumula pacientes y turnos de las corridas E2E (nombres con sello). Los tests
  siguen pasando porque cada corrida usa su sello y su hueco.

Cierre:

- `pnpm build` limpio: `/usuarios`, `/registro`, `/patients` y `/agenda` estáticas; `/invitacion` y
  `/login` dinámicas.
- Dead code: se borró `tenantapp.ListUseCase` (y su test) junto con `TenantRepository.List`, sus fakes,
  la implementación Postgres y la query `ListTenants`. `sqlc generate` regenerado; solo cambió
  `tenant.sql.go`. `go build`, `go vet` y `go test ./...` (incluidos los de Postgres) pasan.
- Commits separados: backend de limpieza, frontend de T38 y tablero.

Pendiente:

- Ninguno de T38. La suite E2E usa la base de desarrollo y acumula pacientes y turnos entre corridas.
  Los datos ya son repetibles, pero conviene limpiarla antes de una corrida de referencia.

**L42 — Cierre de E3 y reconciliación del tablero**

Decisiones:

- **T15 queda cubierta por T33 a T36.** La matriz de permisos (T33), los usuarios (T34), las
  invitaciones (T35) y el alta en trial (T36) son lo que L14 movió a E3. No se reabre.
- **Filas con commit, no con "pendiente".** T12 y T27 a T32 tenían cierre en su L-entry, pero la
  fila seguía sin hash. Se completaron con el commit que los entregó.

Mapeo de filas (commit que las entregó):

- T12: `a65c581` (esquema IAM, catálogo de roles y RLS).
- T15: `ab7c605`, `942812c`, `0cb1918`, `2b5430a` (cubierta por T33 a T36).
- T27: `6fc1299` (pestaña de historia clínica).
- T28 a T31: `c727eaa` (migración, dominio, HTTP y agenda). T30 suma `074dee8` (reglas de instancia).
  T31 suma `82a9e79` (gates por rol en la agenda).
- T32: `e0a48ab` (journeys E2E), ajustados en `82a9e79`.
- T36: `2b5430a` (signup en trial con rate limit). Verificación por email sigue pendiente de proveedor.
- T37: `f7954ed` (usuarios, invitación y signup en frontend).
- T38: `82a9e79`, con el cierre de tablero en `c89d02b`.

Estado: E3 cerrado. El tablero no define trabajo posterior a E3. El siguiente bloque se tiene que
definir antes de codar.

**L43 — Reglas de trabajo vigentes (indicadas por el dueño del proyecto)**

Decisiones:

- **Migraciones**: se aplican a la base de desarrollo sin pedir permiso. La API la reinicia el dueño
  cuando se le avisa.
- **Cambios que rompen**: cualquier cambio que rompa un endpoint, un contrato o datos existentes se
  pregunta antes de hacerlo.
- **Endpoints nuevos**: se pueden agregar cuando tienen sentido. Antes se analiza si el endpoint
  cubre una necesidad real y no duplica otro.
- **Decisiones de producto**: se toman, se registran en el log con la alternativa descartada y quedan
  revisables. No se bloquea el trabajo esperando respuesta si la decisión es revisable.
- **Commit y push**: solo cuando se piden.
- **Credenciales**: no se imprimen en el chat ni en el log. Van en variables de entorno.

**L44 — Credenciales de desarrollo: variables de entorno, sin rotar ni reescribir historial**

Decisiones:

- **Sin literal en el repo.** La seed toma `AVENIQ_SEED_PASSWORD` y genera el hash con argon2id al
  correr (`Backend/cmd/passhash`). El E2E toma `E2E_PASSWORD` y falla si falta. Las dos variables
  tienen que tener el mismo valor, el que ya usa la base de desarrollo.
- **Cuentas demo sin cambios.** Las cuatro filas de la base de desarrollo conservan su hash. Rotarlas
  queda como opción local si hace falta invalidar el valor viejo para este entorno.
- **Historial de Git sin reescribir.** El literal sigue en commits anteriores (`82a9e79` y previos).
  Es una credencial de desarrollo, no de producción. Un force-push a `main` rompe clones y PRs y no
  compensa el riesgo. Si aparece un secreto real (DSN, JWT, API key), se rota, se invalida y, si
  hace falta, se reescribe el historial en ese caso.

Evidencia: la seed corre sin variable (se niega) y con variable (no inserta nada porque las cuentas
ya existen). El E2E sin `E2E_PASSWORD` falla con mensaje claro. `go test ./cmd/passhash` pasa.
Verificado después del cambio: `pnpm e2e` con `E2E_PASSWORD` seteada al valor de desarrollo, leído
del historial solo para esa corrida. Seis de seis pasan (journey del profesional e isolation de
e3-care). Las dos variables se borraron de la sesión al terminar.

**L45 — Alcance del MVP: comprobantes internos dentro, facturación electrónica y envío fuera**

Decisiones:

- **Dentro del MVP**: comprobantes internos, con CRUD e histórico (S2 y S7). Son los que el consultorio
  registra para llevar su propia cuenta, sin emitir nada ante el fisco.
- **Fuera del MVP**: integración con la plataforma de envío de facturas (S2) y facturación electrónica
  (S7). S7 ya la deja para más adelante.
- **Rol `accountant`** (S22): depende de este bloque. Hoy tiene permisos vacíos hasta que exista
  el dominio de comprobantes.

**L46 — Desglose de E4 aprobado (T39 a T44)**

Decisiones:

- **El comprobante puede vivir sin paciente.** Un cargo suelto tiene concepto e importe, sin datos del
  comprobante del paciente. Si hay paciente, el snapshot del paciente es obligatorio.
- **`admin` solo lee comprobantes.** Emitir y anular quedan para `owner` y `accountant`, que ya están
  así en la matriz de `0002` y `0010`.
- **`accountant` ve sujetos de facturación, no el padrón.** El servidor estampa el nombre del consultorio
  en cada comprobante al emitirlo. El `accountant` no necesita `GET /tenants` para mostrar el encabezado.
- **Numeración sin huecos y sin reuso.** Un contador por consultorio se incrementa en la misma
  transacción que el alta. Anular no libera el número.
- **Inmutabilidad.** Un comprobante emitido no cambia salvo la anulación, y no se borra. Lo garantiza un
  trigger en la base, no solo el dominio.

Orden: T39 (esquema y aislamiento) → T40 (dominio) → T41 (HTTP) → T42 (frontend) → T43 (menú por rol) →
T44 (E2E y cierre). Ninguna fila se saltea sin decisión registrada.

Pendiente: T39 es el primer corte y se codifica ahora. Las filas quedan sin commitear hasta que se pida.
- **Alternativas descartadas**: MVP sin facturación (cierra antes, pero no cumple S2) y S2 completo con
  envío (adelanta una integración que S7 deja para después).
- **Revisable**: si el consultorio necesita enviar comprobantes desde el MVP, se revisa este alcance.

Desglose resuelto en L46 (T39 a T44).

**L47 — T39 codificado: esquema de comprobantes, aislamiento e inmutabilidad**

Cambios (sin commitear):
- `Backend/migrations/0014_create_billing.sql`: `appointments_tenant_id_id_unique`, `voucher_counters`,
  `vouchers` con FK compuestas a `patients` y `appointments`, `UNIQUE (tenant_id, number)`, trigger
  `vouchers_guard` (sin DELETE, sin cambios tras la anulación, columnas inmutables al emitir) y RLS
  forzado en las dos tablas.
- `Backend/internal/infrastructure/postgres/billing_schema_test.go`: `TestBillingSchema`, 11 subtests.
- `scripts/local-seed.ps1`: cuenta `contador@aveniq.local` con rol `accountant` (mismo hash que el resto
  de las cuentas demo, sin literal en el repo).

Evidencia:
- `goose up` aplicó `0014` en la base de desarrollo (versión 14).
- `go test ./internal/infrastructure/postgres -run TestBillingSchema -v -count=1`: 11 de 11 pasan.
- `go vet ./...` y `go test ./... -count=1`: todo verde. `gofmt -l` sin salida en el paquete.

Pendiente: correr la seed para crear `contador@aveniq.local` en la base de desarrollo. Requiere
`AVENIQ_SEED_PASSWORD` en la sesión, que hoy no está seteada. T39 se cierra al commitear.

**L48 — Reconciliation after pulling main from another machine (2026-11-14)**

The work between L28 and L47 happened on a different machine and arrived here as 26 commits
(`main` = `f8a14a0`). This entry records what was verified from this one, because three things did
not travel with the git history.

### The local database was six migrations behind

It was at `0008`; main carries `0014`. Applied `0009`–`0014` (schedule, permission matrix, user
directory, tenant trial, patient care, billing). **A pull is not enough on a second machine**: the
schema lives in the database, not in the repository, and the running app fails on the first request
that touches a table the migration has not created yet.

### The API on port 8080 was a stale binary

Its `/openapi.json` had no schedule, user, invitation or signup routes — it predated E3. The new
build was verified on `8081` and carries them. Same lesson as the schema: pulling the code does not
restart the process, and a stale API answers 404 for a route that exists in the repository.

### The five development roles were seeded and each one logs in

`local-seed.ps1` now takes the password from `AVENIQ_SEED_PASSWORD` (L44) and creates the accounts
the T38 and E4 journeys need. Seeded on this machine and verified against the new build:

| Account | Role | Login |
| --- | --- | --- |
| `demo@aveniq.local` | owner | 200 |
| `profesional@aveniq.local` | professional | 200 |
| `profesional2@aveniq.local` | professional | 200 |
| `recepcion@aveniq.local` | assistant | 200 |
| `contador@aveniq.local` | accountant | 200 |

### The permission matrix behaves as designed, and one result deserves to be written down

Probed with the seeded patient that predates E3:

| Role | `/patients` | `/patients/{id}/clinical-record` | `/users` |
| --- | --- | --- | --- |
| owner | 200 | **403** | 200 |
| professional | 200 | 404 | 403 |
| assistant | 200 | 403 | 403 |
| accountant | 403 | 403 | 403 |

`403` for the professional's clinical read is not a failure: the patient is not theirs (S18), so the
`404` is the care model working. `403` for the **owner** is the decision from L6 and S23 taken
literally: reading clinical history requires a grant from the treating professional, and being the
owner of the practice does not grant it. It is correct and it is surprising, which is exactly the
pair of qualities that deserves a line in the log: whoever tests as owner will think clinical is
broken.

`/vouchers` answers 404 for every role because those routes do not exist yet: E4 has its schema only.

### The board

`T39` was the only row whose commit was missing; now linked to `ecc6b81`. The rest of E3 and E2 rows
already carried theirs. Remaining: **T40–T44** (billing domain, HTTP, frontend, dashboard by role,
E4 end-to-end). No `domain/billing` or `application/billing` package exists yet, so T40 is the next
one, not a formality.

**L49 — T40 committed: domain billing and voucher repository**

What changed (commit `7e83c45`, rebased onto `3b0ac27`):

- `Backend/internal/domain/billing`: issue (`NewIssued`), number (`AssignNumber`), void (`Void`). A
  loose charge carries no patient and no buyer; a voucher for a patient needs the buyer name. Void
  keeps the number and the snapshot (practice name, buyer).
- `port.BillingRepository` plus `port.VoucherFilter`, for the HTTP slice (T41).
- `queries/billing.sql` and the regenerated `sqlcgen/billing.sql.go`. `sqlc generate` is idempotent.
- `BillingRepository.Issue` reserves the number in the same `WithTenant` transaction. A failed issue
  (a patient of another practice) rolls the counter back: no gap.

Evidence:

- `go test ./internal/domain/billing -count=1`: passes.
- `go test ./internal/infrastructure/postgres -run TestBillingRepository -v -count=1`: 6 of 6
  (consecutive numbers with a void that does not reuse, rolled-back issue leaves no gap, snapshot
  kept after void, isolation between practices, second void refused, no tenant scope refused).
- `go test ./... -count=1` and `go vet ./...`: green on the rebased tree.
- Pre-existing drift, not touched here: `gofmt -l` lists several committed files
  (`internal/application/clinical/clinical_test.go`, `internal/application/patient/get.go`,
  `internal/application/patient/update.go`, `internal/application/schedule/schedule_test.go`). CI does
  not run gofmt, so it does not block, but it should be fixed in its own commit.

Next: T41 (HTTP: list, detail, issue, void, billing subjects without roster; audit in the same
transaction).

**L50 — T41 committed: HTTP for internal vouchers**

What changed (commit `0941c15`):

- Routes under `/api/v1/billing`: `GET /vouchers` (filters: `from`, `to`, `patientId`, `status`,
  paging), `GET /vouchers/{id}`, `POST /vouchers` (201), `POST /vouchers/{id}/void`, and
  `GET /subjects` (billing subjects, not a roster).
- Permissions: read (`billing:read`) for owner, admin and accountant; issue and void for owner and
  accountant only. Professional and assistant get 403 on every billing route.
- Buyer and practice are stamped by the server. The request has no field for them (an extra field
  is 422), the buyer comes from the patient record and the practice name from the tenant.
- A patient of another practice and a nonexistent patient both answer 404, so the response does not
  reveal which patients exist elsewhere.
- Subject search: fragment of at least 3 characters (trimmed), at most 20 results, active patients
  of the practice only, returns identity and fiscal data (no contact or clinical fields).
- Issue and void write `billing.issue` and `billing.void` audit events in the same transaction.
- Error mapping in `problem()`: validation 422, not found 404, already voided 409, immutable 409.
- `cmd/api/main.go` wires the five use cases.

Known gaps (for later, not blocking T41):

- `appointmentId` is checked only for the same practice (composite FK), not that it belongs to the
  given patient.
- Subject search uses case-insensitive substring match over name, document and tax id; documents are
  not normalized, so a search by dotted document number may miss.

Evidence:

- `go test ./internal/interfaces/http -count=1`: passes (new `billing_routes_test.go`: role matrix,
  buyer and practice stamping, 404 for foreign and missing patients, numbering and void rules,
  subject search rules, history filters, audit trail).
- `go test ./... -count=1` and `go vet ./...`: green. `gofmt -l` clean on the new files.

Next: T42 (frontend billing screens).

**L51 — T42 committed: frontend for internal vouchers**

What changed (commit `c30e75f`):

- `Frontend/src/shared/api/schema.d.ts` regenerated: 361 lines added, none removed. The spec was
  dumped from the router in a throwaway test (the running API predates T41), then the throwaway
  test was deleted; the result is the same document `/openapi.json` serves.
- `entities/billing/model.ts`: wire types from the schema, role helpers (`canReadBilling`:
  owner, admin, accountant; `canIssueVouchers` and `canVoidVouchers`: owner and accountant),
  money formatting, and `parseAmount`.
- `parseAmount` builds minor units from the digits, never from a float, and refuses a
  thousands separator: "1.500" is ambiguous and a wrong amount on a voucher is worse than a
  refused one. Up to 10 whole digits and 2 decimals.
- Screen `/facturacion` (`RoleGate` with `canReadBilling`): history with state and date-range
  filters (the "to" bound is the start of the next day, because the API's `to` is exclusive) and
  "load more"; issue form with optional patient picker (subject search, 3 characters minimum);
  detail with the snapshot of the practice and buyer; void with a mandatory reason and a second
  confirmation click. Admin sees the history and neither the form nor the void button.
- The request never carries the buyer or the practice name: the server stamps both.
- Dashboard: a "Facturación" link for the three roles that read billing. The rest of T43 (what
  each role lands on, hiding links per role) is still open.

Decisions and limits:

- Currency is fixed to ARS for the MVP; the API accepts any ISO code, so adding one is a screen
  change.
- The detail uses the row from the history; the `GET /vouchers/{id}` endpoint is not called by
  the UI yet (it will matter for a deep link).
- `appointmentId` is not offered in the form (no appointment picker for the accountant, who holds
  no schedule permission).
- Dates are read in the viewer's zone: the accountant holds no `tenant:read`, so the practice
  zone is unknown to that role.

Evidence:

- `pnpm typecheck`: green, also with the route types regenerated; `pnpm build`: green, `/facturacion`
  is registered.
- 22 checks of `parseAmount`, `formatMoney`, `voucherNumber` and `startOfNextDay` run with node:
  all pass (including the refused ambiguous inputs).
- NOT verified in a browser against the API: the running API predates T41 and the accountant
  seed (`contador@aveniq.local`) has not been run on the dev database. That is T44.

Next: T43 (menu and dashboard by role), then T44 (E2E and close of E4).

**L52 — T43 menu and landing by role (committed `fd0fe24`)**

What changed:

- `entities/iam/model.ts`: `homePathFor(role)`. The accountant lands on `/facturacion`; every
  other role lands on `/`. Typed as the literal union `"/" | "/facturacion"` because Next's typed
  routes reject a plain `string`.
- `login-form.tsx`: after sign-in the screen goes to `homePathFor(role)` instead of always `/`.
  `login()` adopts the session before it answers, so the role is known at that point.
- The dashboard already hid per role (T37, T42); nothing there changed. The accountant sees only
  the "Facturación" link and no practice card; professional and assistant see no billing link.
- Checked the role helpers against `domain/iam/permission.go` (owner, admin, professional,
  assistant, accountant): patients, agenda, practice, users, billing read, issue and void all
  agree with the backend matrix.

Evidence:

- `pnpm typecheck` and `pnpm build`: green.
- `homePathFor` and the helper matrix run with node: accountant → `/facturacion` and sees no
  patients, agenda, users or practice; professional has no billing; admin reads billing but cannot
  issue or void.
- NOT verified in a browser: needs the restarted API (T41) and the accountant seed
  (`contador@aveniq.local`), both in T44.

Next: T44 (E2E for E4 and close).

**L53 — T44 E2E for E4 written, not run (committed `00bedc8`)**

What changed:

- `e2e/e4-billing.spec.ts` (one file, 13 listed cases; the professional and the assistant have one
  case each): the accountant lands on billing,
  issues a voucher and voids it (reason and second click); the owner reads the same history; the
  admin reads and cannot issue or void; a voucher names a patient through the billing subject
  search and the buyer is the patient's name; the accountant's dashboard shows only billing and
  the clinical screens refuse it; the professional and the assistant have no billing link and
  are refused the screen. Every negative check has a positive control in the same view.
- Gap found while writing it: the accountant lands on `/facturacion`, the only sign-out button was
  on the dashboard. `LogoutButton` is now in the billing header.
- Seed: `admin@aveniq.local` (role admin) added to `scripts/local-seed.ps1`. Before this, no admin
  account existed in the demo practice, so "admin reads only" could not be tested.
- `e2e/helpers.ts`: `ACCOUNTS.accountant` and `ACCOUNTS.admin`.

Evidence:

- `pnpm typecheck`: green. `playwright test --list`: 13 tests listed.

Next: run the seed and `pnpm e2e e4-billing` with the local API; then close E4 (T44 row and L54).

**L54 — T44 E2E for E4 green; E4 closed (committed `a8b3cd6`)**

What changed beyond L53:

- `scripts/local-seed.ps1` now updates the password hash of the demo accounts on conflict, so
  `.env` stays the source of truth. Before this, existing accounts kept the hash they were
  created with and the owner could not sign in after a password change.
- The seed and Playwright read `D:\Repos\Aveniq\.env` (git-ignored). The file is never committed.
- Spec fix: the heading is "Emitir un comprobante", not "Emitir comprobante".

Evidence:

- Seed run: practice `demo` in place.
- `pnpm exec playwright test e4-billing`: 7 passed (accountant issues and voids; owner reads;
  admin reads only; voucher names a patient; accountant dashboard is billing-only; professional
  and assistant are refused).
- E4 is ready to close on commit of T44.

E4 (internal vouchers, T39 to T44) is closed: schema, domain, HTTP, screens, menu by role and the
browser run. Not covered by E4 and still open: e-invoicing and sending (out of the MVP, L45), the
appointment/patient consistency check on `appointmentId`, document normalization in the subject
search, the `down` of migration 0014, the `gofmt` drift in older files, and the Snyk scan (needs
the user to authenticate).

**L55 — T10 and T11 hashes**

E0 shipped as one scaffold commit (`06f745a`). That commit added:

- T10: `infra/docker-compose.yml`, `infra/Caddyfile`, `infra/docker/Dockerfile.{api,web,worker}`
- T11: `.github/workflows/ci.yml`, `scripts/{bootstrap,local-up,local-down,local-status}.ps1`,
  `README.md`

There is no separate RUNBOOK file; the runbook lives in `README.md`. Later edits to those paths
belong to other tasks (T12 `a65c581`, local-stack `3b2a526`, seed `feb56f5`, E2E `e0a48ab`, E4
`a8b3cd6`), not to T10/T11.

T1–T9 are also in `06f745a`, so their Commit column now shows it too.

**L56 — Deep-link of a voucher: GET /vouchers/{id} from `/facturacion?voucher=`**

The history used to open the detail from the current page of the list, so `GET /api/v1/billing/vouchers/{id}` was unused. The URL is now the source of truth:

- `Ver` is a link to `/facturacion?voucher={id}`.
- The detail always loads that id with GET. A voucher missing from this page, or from this
  practice, is 404 (same answer as another practice).
- Reload keeps the detail. A unknown id shows "Ese comprobante no está en este consultorio".

Evidence: `pnpm typecheck` green. `pnpm exec playwright test e4-billing`: 8 passed, including
the new journey for the URL and GET.

Committed in `2153086` (frontend), as part of the backlog batch with `8608802` (backend: 0015 and
subject search) and `ae52cb8` (tests: down of 0014 and 0015).

**L57 — T36: verificación por email fuera del MVP (decisión del dueño)**

Decisión: el alta pública en trial no verifica el email en el MVP. No hay proveedor de correo
ni envío de email en el backend, y un flujo de verificación sin envío no llega a nadie.

Qué queda como está:

- El alta crea el consultorio y el owner con `emailVerified: false`. El login no lo exige.
- La protección del alta pública es el rate limit (5 intentos por hora por cliente, con 503 si
  Redis no responde).
- Las invitaciones siguen sin email automático (S20).

Qué hay que reabrir antes de abrir el registro al público general:

- Elegir proveedor (Resend, SES, Postmark o SMTP), con su clave en `.env`, nunca en el chat.
- Token de verificación con vencimiento y endpoint de confirmación.
- Decidir si el login exige email verificado.

Relacionado y todavía abierto: el vencimiento del trial no se aplica (`trial_ends_at` se guarda,
pero nada lo enforza). Es otro pendiente, no parte de T36. Se resuelve en E5 (L58).

**L58 — E5 abre con T45: al vencer el trial, solo lectura (decisión del dueño, opción A)**

Decisión: un consultorio cuyo trial venció sigue pudiendo leer todo, pero no escribe. Ningún dato
se borra ni se bloquea el acceso.

- **Qué bloquea:** cualquier método que escribe (POST, PUT, PATCH, DELETE) de un usuario autenticado
  cuyo consultorio está en `trial` con `trial_ends_at` vencido. Responde 403 con `code: trial_expired`.
- **Qué sigue igual:** lectura (GET), login, refresh y logout, para que el owner entre y vea el estado.
- **Vencido** significa `status = trial` y `now >= trial_ends_at`. Un consultorio `active` no vence.
  `suspended` no cambia en E5.
- **Qué no se decide aquí:** pago, conversión a suscripción y borrado. Quedan fuera del MVP.

Riesgos registrados:

- **Seed de desarrollo.** El consultorio demo nace con 14 días. Si vence, las pruebas E2E que
  escriben fallan. T46 fija un vencimiento lejano para el seed de desarrollo.
- **Invitaciones aceptadas sin token.** Aceptar una invitación no lleva token de sesión, así que el
  middleware no la ve. Queda como hueco conocido hasta decidirlo en T46.
- **Retención de historia clínica.** Confirmar plazos legales antes de cualquier borrado futuro.

Orden: T45 (esta entrada) → T46 (API) → T47 (frontend) → T48 (E2E).

**L60 — T48: E2E del trial (cierra E5 salvo la aceptación de invitaciones, L58)**

- `scripts/local-seed.ps1` crea `demo-vencido` (owner `vencido@aveniq.local`) con el trial
  vencido ayer. La práctica nace hace 30 días porque el esquema exige `trial_ends_at > created_at`.
- `Frontend/e2e/e5-trial.spec.ts` (5 casos): la práctica demo sigue dentro del trial; dentro del
  trial se crea un paciente; con trial vencido se lee la lista y "Nuevo paciente" queda
  deshabilitado; la API responde 403 `trial_expired` al alta y 200 a la lectura; facturación
  muestra el historial sin "Emitir".
- Suite completa de Playwright en verde: 19 casos (E2, E3, E4 y E5).
- Pendiente de decisión: commit y push de T48 y del seed (solo cuando se pida).

**L59 — T47: el frontend lee GET /tenants y bloquea las escrituras en pantalla**

La pantalla no es la autoridad: la API sigue respondiendo 403 `trial_expired`. El frontend
solo deja de ofrecer lo que el servidor va a rechazar.

- **Fuente.** `PracticeProvider` (dentro de `SessionGate`) pide GET `/api/v1/tenants` y aplica
  la misma regla que el dominio: `status = trial` y `now >= trialEndsAt`.
- **Banner.** Aviso con la fecha de `trialEndsAt` (es-AR) en cada pantalla autenticada.
- **Formularios.** Alta, edición, anulación, invitaciones, agenda y HC se deshabilitan cuando
  el trial está vencido. Login, refresh y logout no pasan por este provider.
- **Contador.** No tiene `tenant:read`, así que no ve el banner con fecha. Un write suyo sigue
  cayendo en 403. Cerrar el hueco implica publicar `status` y `trialEndsAt` en una ruta que el
  contador pueda leer (por ejemplo `/auth/me`); no se hizo aquí para no cambiar el contrato.

**L61 — E6 y E7: tarifas, cobertura, modalidad, liquidación a mutuales e informes (plan aprobado)**

Plan discutido y confirmado el 2026-11-20. Antes de codificar no había nada construido; este
registro fija el alcance para T50 en adelante.

Decisiones de modelo:

- **Mutuales.** Cada consultorio arma su catálogo. Cada mutual tiene su propio valor.
- **Cobertura del paciente.** Particular, o una mutual del catálogo con número de afiliado.
- **Moneda del paciente.** Se elige a mano (ARS, EUR o USD). No hay valor por defecto según el país.
  Cualquier cobertura y cualquier modalidad admiten cualquier moneda.
- **Modalidad.** Online o presencial, en el turno y en la serie.
- **Tarifario.** Por profesional × cobertura × modalidad × moneda, con fecha de vigencia.
  Particular tiene un valor. Mutual tiene dos partes: lo que paga la mutual y el copago del paciente.
  Sin valor cargado para una combinación, no se propone nada y el importe se escribe a mano.
- **Cobro a mutuales.** Liquidación mensual por mutual, que agrupa las sesiones atendidas del
  período. Una sesión no se liquida dos veces. Anular la liquidación libera sus sesiones.
- **Emisión.** El valor propuesto por el tarifario se puede editar al emitir. El comprobante guarda
  una foto de cobertura, modalidad y profesional. El profesional de un comprobante suelto es opcional.
- **Quién edita el tarifario.** Solo owner y admin. El accountant lee.

Decisiones de reportes:

- **Facturado** = comprobantes emitidos y no anulados.
- **Atendido sin facturar** = turnos atendidos sin comprobante, valuados con el tarifario vigente a la
  fecha del turno. Para mutual, incluye lo pendiente de liquidar.
- **Totales por moneda**, sin conversión. Sin tipo de cambio en el MVP.
- **Cortes:** profesional, cobertura, mutual, modalidad y período (semana, mes, año o rango libre).
- **Quién ve:** owner, admin y accountant, todo el consultorio. El profesional ve solo sus totales y
  cortes, sin lista de comprobantes (permiso nuevo `reports:read:own`).
- **Informes:** en pantalla con filtros, guardables y compartidos dentro del consultorio, y exportación
  CSV. Sin PDF. Sin librería de gráficos: SVG o CSS.

Confirmaciones del dueño (2026-11-20):

- Cambio de contrato: la moneda del paciente es obligatoria en la API. Los pacientes existentes se
  migran a ARS, que es la moneda de todos los consultorios actuales.
- Avanzar sin dependencias nuevas.
- Informes guardados compartidos dentro del consultorio.
- Pendientes de E5.1 (banner del contador, L59; aceptación de invitaciones, L58): después de E7.

Orden: T50 → T51 (contrato) → T52 → T53 → T54 → T55 → T56 (cierre E6) → T57 → T58 → T59 → T60 → T61
(cierre E7) → E5.1.

**L62 — T50: migración 0016 de cobertura, mutuales y moneda del paciente**

- **Migración `0016_patient_coverage_and_currency.sql`** (aplicada en la base de desarrollo, sin commit):
  - Tabla `insurers` (mutuales del consultorio): `name` no vacío, único por consultorio sin
    distinguir mayúsculas ni espacios; `tax_id` opcional (11 dígitos) hasta la liquidación (T55);
    `is_active`; RLS forzado con la misma política que el resto.
  - `patients` suma `coverage_kind` (`private` | `insurer`), `insurer_id`, `member_number` y
    `billing_currency` (`ARS` | `EUR` | `USD`).
  - Reglas en el esquema: particular sin mutual ni afiliado; con mutual, mutual y afiliado
    obligatorios; la mutual debe ser del mismo consultorio (FK compuesta `(tenant_id, insurer_id)`).
- **Desvío respecto de T50, a propósito.** `billing_currency` queda con `DEFAULT 'ARS'` y sin
  `SET NOT NULL` sin default. Motivo: el código actual (sqlc y `POST /patients`) no envía la moneda,
  y sin default fallaría el alta de pacientes. El default se quita en T51, junto con el cambio de
  contrato. Hasta T51 la base nunca queda con moneda nula.
- **Pruebas.** `TestPatientCoverageMigrationRollsBack` (nueva): backfill de pacientes existentes a
  ARS, cobertura incoherente rechazada (23514), mutual de otro consultorio rechazada (23503), moneda
  fuera de la lista rechazada (23514), duplicado de mutual (23505), RLS de `insurers` (42501 y
  aislamiento de lectura), y Down/Up completos.
- **Helper nuevo `migrateUpTo`** en `isolation_test.go`. `TestBillingMigrationsRollBack` lo usa para
  seguir afirmando la versión 15 aunque exista 0016; sin eso la prueba de 0014/0015 fallaría por el
  número de versión y no por el comportamiento.
- **Verificación.** `go vet ./...` limpio, `gofmt` sin diferencias, `go test ./...` completo en verde
  con las bases de test.
- **Pendiente.** Commit solo cuando se pida. T51 es el siguiente: contrato de dominio, HTTP y pantallas,
  y quitar el default de la moneda.

**L63 — T51: contrato de mutuales y de cobertura del paciente (dominio, HTTP y pantallas)**

- **Backend.** Dominio `insurer` (nombre no vacío, CUIT opcional de 11 dígitos, alta y baja sin
  borrar). Dominio del paciente con `coverageKind` (`private` | `insurer`), `insurerId`,
  `memberNumber` y `billingCurrency` (`ARS` | `EUR` | `USD`). Aplicación: el paciente con mutual
  exige que esa mutual esté activa solo cuando se elige o cambia; una mutual dada de baja sigue
  cubriendo a los pacientes que ya tiene. HTTP: `GET/POST /api/v1/insurers`,
  `PATCH /api/v1/insurers/{id}`, `POST .../deactivate` y `.../activate`. Escritura del catálogo
  con `tenant:settings` (owner y admin); lectura con `patients:read`. `coverageKind` y
  `billingCurrency` son obligatorios en el alta y en la edición; la API no asume moneda.
- **Migración `0017_patient_currency_without_default.sql`.** Quita el `DEFAULT 'ARS'` de
  `patients.billing_currency`, como estaba previsto en L62. Los pacientes existentes conservan
  su ARS del backfill. Su Down restaura el default. Aplicada en la base de desarrollo (versión 17).
- **Pruebas de Postgres.** `TestInsurerRepository` (persistencia, nombre único sin distinguir
  mayúsculas ni espacios, aislamiento RLS, baja y listado activo, `ErrTenantScopeMissing`),
  `TestPatientCoverageAgainstMutuals` (paciente cubierto persiste con mutual, afiliado y moneda; una
  mutual de otro consultorio se rechaza como error de campo `insurer_id`) y
  `TestPatientCurrencyHasNoDefaultAfter0017` (sin default, rechazo con 23502, Down restaura ARS).
  Los inserts crudos de los tests se actualizaron para pasar la moneda; el helper de sembrado
  la omite solo antes de la 0016, porque esas pruebas corren a esa versión a propósito.
  `go vet ./...` limpio, `gofmt` sin diferencias y la suite de `internal/infrastructure/postgres`
  en verde contra las bases de test.
- **Contrato.** `schema.d.ts` regenerado desde una instancia de la API con el código nuevo
  (solo se agregan líneas: 320 inserciones, ninguna borrada).
- **Frontend.** Formulario de paciente: cobertura (particular o mutual), mutual del catálogo,
  número de afiliado, y moneda de facturación obligatoria sin valor preseleccionado. Una mutual dada
  de baja sigue visible en la ficha que ya la tiene. Tabla y ficha muestran cobertura y moneda.
  Pantalla `/mutuales` (owner y admin) con alta, edición y baja o reactivación, y enlace en el
  menú del consultorio. E2E: los cuatro flujos que dan de alta pacientes eligen la moneda, y
  `e6-coverage.spec.ts` cubre el alta de mutual, el paciente cubierto y el rechazo sin moneda.
- **Decisiones tomadas sin consultar.** Escritura del catálogo con `tenant:settings`; moneda y
  cobertura obligatorias en la API sin default; la moneda no se preselecciona en la UI; una mutual
  dada de baja conserva a sus pacientes; el CUIT de la mutual es opcional (11 dígitos cuando se
  carga); el catálogo no pagina; la respuesta del paciente trae `insurerId` y la UI resuelve el
  nombre contra el catálogo.
- **Verificación.** `pnpm typecheck` y `pnpm build` verdes. `pnpm e2e` 22 de 22 contra una API
  con el código nuevo (`127.0.0.1:8080`). Commit solo cuando se pida.

**L64 — T52: modalidad del turno y de la serie (online o presencial)**

- **Migración `0018_appointment_modality.sql`** (aplicada en la base de desarrollo, versión 18).
  `appointments` y `appointment_series` suman `modality` (`online` | `presencial`) con CHECK. Los
  turnos y series existentes quedan `presencial` por backfill. Después se quita el default, igual
  que la moneda en 0017: la API tiene que enviarla siempre. El Down quita columnas y constraints.
- **Dominio.** `schedule.Modality` con `Valid()`. `NewAppointment` y `NewSeries` rechazan una
  modalidad desconocida o vacía. `Reconstitute` y `ReconstituteSeries` la reciben. La serie pasa su
  modalidad a cada turno que genera.
- **Aplicación.** `CreateAppointmentInput`, `SeriesInput` y `UpdateSeriesInput` llevan `Modality`;
  `AppointmentView` y `SeriesView` la exponen. Al editar una serie, la nueva modalidad alcanza las
  ocurrencias futuras; las atendidas no se reescriben.
- **Postgres.** Los inserts y el update de series escriben `modality`. `sqlcgen` regenerado con
  sqlc v1.31.1 (el diff solo agrega la columna). `TestScheduleSchema` suma el caso: sin modalidad
  falla con 23502, con un valor desconocido con 23514, y con `online` entra. Los inserts crudos de
  los tests pasan la modalidad; los de la prueba de migraciones anteriores a 0018 no cambian.
- **HTTP.** `modality` es obligatorio, con enum, en el cuerpo de turno y de serie (`POST`,
  `PATCH`). El spec lo marca como requerido y el schema regenerado solo agrega esas dos líneas.
- **Agenda.** Selector "Modalidad" en el formulario de reserva, compartido por "Nuevo turno" y
  "Crear serie" (como paciente, inicio y duración). Sin preselección: el botón avisa si falta. Cada
  turno muestra su modalidad en la grilla y en la ficha. `e2e/e2.spec.ts` elige "Presencial" y
  verifica que el turno lo muestre.
- **Decisiones tomadas sin consultar.** Modalidad obligatoria, sin default, en la API y en la UI; sin
  preselección en la agenda (igual que la moneda, cambiable); la serie aplica su modalidad a todas
  sus ocurrencias; los turnos existentes quedan presenciales.
- **Verificación.** `go vet ./...` limpio, `gofmt` sin diferencias, `go test ./...` completo en verde
  con las bases de test. `pnpm typecheck` y `pnpm build` verdes. `pnpm e2e` 22 de 22 contra la API
  nueva (`127.0.0.1:8080`, reiniciada con este build).
- **Commit.** `5cad1d8`. El registro del hash va en un commit aparte, como en T51.
- **Pendiente.** T53 es el siguiente.

**L65 — T53: tarifario (valor por profesional × cobertura × modalidad × moneda, con vigencia)**

- **Migración `0019_tariffs.sql`** (aplicada en la base de desarrollo, versión 19). Tabla `tariffs` con
  RLS forzado. Una fila es un valor que rige desde `valid_from` para un profesional, cobertura, mutual,
  modalidad y moneda. Índice único con `NULLS NOT DISTINCT` sobre esa clave más el día: dos valores
  particulares del mismo día chocan. Un valor particular guarda `insurer_minor = 0` y el valor completo
  en `patient_minor`; un valor de mutual guarda sus dos partes. CHECK: particular sin mutual, mutual con
  mutual, total mayor que cero, modalidad y moneda conocidas. FK compuestas `(tenant_id, professional_user_id)`
  y `(tenant_id, insurer_id)`: no se puede apuntar a un profesional o a una mutual de otro consultorio.
  El Down quita la tabla.
- **Dominio `pricing`.** `Tariff` con `New`, `Reconstitute` y `ChangeAmounts`. La clave no cambia al editar:
  solo se cambian los importes; para mover un valor, se quita y se carga de nuevo. Errores: `ValidationError`
  por campo, `ErrNotFound`, `ErrValidityTaken`, `ErrTenantScopeMissing`.
- **Aplicación.** `ListUseCase`, `CreateUseCase` (refiere una mutual desconocida o dada de baja con
  `insurer_id`), `UpdateUseCase` y `DeleteUseCase`. La lista trae el nombre del profesional y de la mutual
  por JOIN en SQL, porque el accountant no puede leer `/users` ni `/insurers`.
- **Postgres.** `sqlcgen` regenerado con sqlc v1.31.1. `TestTariffRepository` y `TestTariffSchemaRefusesBrokenRows`
  cubren RLS entre consultorios, FK cruzadas traducidas a error de campo, unicidad del mismo día, nuevas
  versiones por vigencia y los CHECK con SQL crudo.
- **HTTP.** `GET /api/v1/tariffs` con `billing:read` (owner, admin, accountant). `POST`, `PATCH` y
  `DELETE /api/v1/tariffs/{id}` con `tenant:settings` (owner, admin). Sin permisos nuevos. Los importes son
  obligatorios en la API (`insurerMinor`, `patientMinor`, enteros no negativos). El alta responde sin
  nombres; la pantalla recarga la lista. Errores: 422 por campo, 404, 409 para el mismo día.
- **Frontend.** Pantalla `/tarifario`, con enlace en el panel para quien tiene `billing:read`. Tabla con
  profesional, cobertura, modalidad, moneda, vigencia, lo que paga la mutual, lo que paga el paciente y el
  total. Owner y admin cargan un valor, cambian sus importes o lo quitan. Sin preselección: cobertura,
  modalidad y moneda empiezan vacías. El copago puede ser 0; lo que paga la mutual no. Los importes se leen
  con `parseAmount` de billing.
- **Decisiones tomadas sin consultar.** (1) Particular: `insurer_minor = 0` y el valor en `patient_minor`;
  la API usa `patientMinor` también para particular, y la pantalla lo muestra como "Paga el paciente".
  (2) Baja definitiva, no lógica: los comprobantes emitidos guardan su importe (T54 lo congela al emitir).
  (3) Permisos: lectura con `billing:read`, escritura con `tenant:settings`. (4) Copago en 0 permitido.
  (5) `valid_from` es un día civil; un segundo valor para la misma combinación y día responde 409.
- **Verificación.** `gofmt` y `go vet ./...` limpios; `go test ./...` completo en verde con las bases de test.
  Migración 0019 aplicada en la base de desarrollo; API reiniciada en 8080 con este build; `schema.d.ts`
  regenerado (solo agrega). `pnpm typecheck` y `pnpm build` verdes. `pnpm e2e` 29 de 29: los 22 previos y
  7 nuevos en `e2e/e7-tariff.spec.ts`.
- **Ajustes de e2e fuera de T53.** E4, E5 y E6 buscaban al paciente recién creado en la lista, que muestra 50
  por nombre; la base de desarrollo ya tiene más de 50 pacientes de corridas previas. Ahora lo buscan por su
  nombre exacto con el buscador de la pantalla. E2 tiene `test.setTimeout(120_000)`: su recorrido de horarios
  del día siguiente se alarga con los turnos de corridas previas. Limpiar los datos de prueba de la base de
  desarrollo lo resuelve de raíz; no se hizo.
- **Commit.** `02bf98a`. El registro del hash va en un commit aparte, como en T51 y T52.
- **Pendiente.** T54 (emisión con el valor propuesto) es el siguiente.

**L66 — T54: emisión desde el turno con el valor propuesto, comprobante con foto y profesional opcional**

- **Migración `0020_voucher_photo.sql`** (aplicada en la base de desarrollo, versión 20). Agrega a `vouchers`
  la foto del momento de emitir: cobertura (`coverage_kind`: particular o mutual, con `insurer_id` e
  `insurer_name`), modalidad y profesional (`professional_user_id`, `professional_name`). CHECK: cobertura
  conocida, paciente con cobertura, mutual solo con cobertura de mutual, modalidad conocida, profesional
  completo. FK compuestas `(tenant_id, insurer_id)` y `(tenant_id, professional_user_id)`. Los CHECK de
  paciente y de turno son `NOT VALID`: los comprobantes anteriores no tienen foto y no se reescriben.
  `vouchers_guard()` protege las columnas nuevas igual que las previas: un comprobante emitido no cambia la
  foto. El Down restaura el guard de 0014.
- **Un comprobante emitido por turno.** Índice único parcial sobre `(tenant_id, appointment_id)` con
  `status = 'issued'`. Un segundo cobro del mismo turno responde 409 ("Ya facturado"); anular el primero lo libera.
- **Dominio.** `billing.Photo` (cobertura, mutual, modalidad, profesional) validada en `NewIssued`: el
  paciente exige cobertura, la mutual exige su nombre, el comprobante suelto no exige profesional.
  `billing.Appointment` con `CheckBillable(patientID)`: paciente distinto, turno cancelado o ya facturado.
  `Professional` y `PatientBilling` como vistas de lectura para la aplicación.
- **Aplicación.** `IssueUseCase` toma paciente, modalidad y profesional del turno cuando se emite desde
  uno; si es suelto, el profesional es opcional y se valida contra los profesionales activos. Si hay
  paciente, la moneda del comprobante debe ser la de facturación del paciente. `PatientSessionsUseCase` lista
  los turnos del paciente con el valor propuesto: el tarifario vigente el día civil del turno (zona horaria
  del consultorio), con `InForce` (el `valid_from` más reciente que no supera el día). Sin tarifa, la
  propuesta es nula. `ProfessionalsUseCase` lista los profesionales activos.
- **Postgres.** Consultas `GetPatientBilling`, `GetBillingAppointment`, `ListPatientAppointments` (con el
  comprobante que lo factura), `GetBillingProfessional`, `ListBillingProfessionals`, `TariffInForce`.
  `CreateVoucher` guarda la foto. El 23505 del índice y la FK de profesional se traducen a error de dominio.
  `billing_schema_test` prueba: dos comprobantes emitidos del mismo turno (23505), anular libera, paciente
  sin cobertura (23514).
- **HTTP.** `GET /api/v1/billing/subjects/{patientId}/sessions` y `GET /api/v1/billing/professionals`, con
  `billing:issue`. `POST /api/v1/billing/vouchers` acepta `appointmentId` o `professionalUserId`. El sujeto
  de facturación trae `billingCurrency`. Errores: 409 para turno ya facturado, 422 para profesional que no
  es de la práctica.
- **Frontend.** `issue-form.tsx` reescrito: al elegir paciente carga sus turnos; al elegir un turno precarga
  concepto (`Sesión del dd/mm/yyyy`) e importe propuesto, editable, con la pista "Propuesto por el
  tarifario". Los turnos cancelados o ya facturados aparecen deshabilitados con el motivo. El profesional
  queda fijo al turno. `voucher-detail.tsx` muestra "Al emitir" con cobertura, modalidad y profesional.
- **Reglas que inventé (a revisar).** (1) Turno cancelado: no se factura. (2) La moneda del comprobante es la
  de facturación del paciente. (3) La propuesta es el total del tarifario (`insurerMinor + patientMinor`):
  particular, el valor completo; mutual, lo que paga la mutual más el copago. (4) El profesional de un
  comprobante suelto debe tener rol `professional` y estar activo. (5) La lista de turnos del paciente y la de
  profesionales piden `billing:issue`.
- **Decisiones del dueño del producto.** (a) Un turno programado se factura (no hace falta que esté atendido).
  (b) Un turno se factura una sola vez: un segundo cobro responde 409 "Ya facturado". (c) El contador ve la
  lista completa de turnos del paciente (fecha, profesional, modalidad e importe), como está hoy. (d) La
  propuesta de mutual es el total del tarifario.
- **Preguntas abiertas.** Ninguna.
- **Verificación.** `gofmt` y `go vet ./...` limpios; `go test ./...` completo en verde con las bases de
  test. Migración 0020 aplicada en desarrollo; API reconstruida y corriendo en 8080 con este build. OpenAPI
  regenerado. `pnpm typecheck` y `pnpm build` verdes. `pnpm e2e`: 29 de 29 previos en verde, y 4 nuevos en
  `e2e/e8-emission.spec.ts` (tarifario del día, paciente y turno de la profesional, emisión del contador con el
  importe propuesto y "Ya facturado", y el detalle del comprobante con su foto).
- **Commit.** `3ae6518`. El registro del hash va en un commit aparte, como en T51 y T52.

**L67 — T55: liquidación mensual a la mutual**

- **Migración `0021_settlements.sql`** (aplicada en la base de desarrollo, versión 21). Tabla `settlements`: una liquidación por mutual y mes, con el snapshot de la mutual (nombre y CUIT), del consultorio, el período y el estado (`issued` o `voided`). Tabla `settlement_items`: una fila por sesión, con el importe de la mutual y el snapshot de paciente, afiliado, profesional, modalidad y hora. Índice único parcial `settlement_items_one_active_per_appointment` sobre `(tenant_id, appointment_id) WHERE released_at IS NULL`: una sesión se liquida una sola vez. Triggers: `settlements_guard` (solo emitida a anulada, nunca se borra, la anulada es final) y `settlement_items_guard` (inmutable salvo la liberación, y solo cuando la liquidación está anulada). CHECK: período de mes completo, CUIT de 11 dígitos, anulación con motivo. RLS por `app.tenant_id`.
- **Dominio.** `billing.Settlement`, `SettlementItem`, `SettlementInsurer`, `SettlableSession` y `CurrencyTotal`. `ParsePeriod` (YYYY-MM), `MonthBounds`, `NewSettlement` (exige CUIT, al menos una sesión y ninguna repetida), `Void` (libera las sesiones) y `Totals` (por moneda, sin conversión). Errores nuevos: `ErrAppointmentAlreadySettled` (409) e `ErrInsurerNotVisible` (422).
- **Aplicación.** `SettlementPreviewUseCase` (no escribe), `IssueSettlementUseCase`, `VoidSettlementUseCase`, `GetSettlementUseCase`, `ListSettlementsUseCase` y `SettlementInsurersUseCase`. La valuación es la misma para la vista previa y para la emisión: sesiones atendidas del mes (en la zona horaria del consultorio) de pacientes con cobertura de esa mutual, valuadas con `InsurerMinor` del tarifario vigente el día civil de la sesión. Sin tarifa, la sesión queda sin valor y no entra. El servidor recalcula al emitir: el pedido solo trae mutual y mes. Auditoría: `settlement.issue` y `settlement.void`.
- **Postgres.** `queries/settlements.sql` (sqlc). `ListSettlableSessions` excluye las sesiones con liquidación activa. `translateSettlementError` traduce la unicidad por sesión a `ErrAppointmentAlreadySettled` y la FK de mutual a `ErrInsurerNotVisible`.
- **HTTP.** `GET /api/v1/billing/settlement-insurers`, `GET /api/v1/billing/settlements/preview?insurerId&period`, `GET /api/v1/billing/settlements` (con filtro opcional por mutual), `GET /api/v1/billing/settlements/{id}`, `POST /api/v1/billing/settlements` y `POST /api/v1/billing/settlements/{id}/void`. Lectura con `billing:read` (owner, admin, accountant); emitir con `billing:issue` y anular con `billing:void` (owner, accountant). Los errores de liquidación dicen "liquidación", no "comprobante" (`settlementProblem`).
- **Frontend.** Pantalla `/liquidaciones`, con enlace en el consultorio para los roles de facturación. Elegir mutual (las que no tienen CUIT aparecen deshabilitadas) y mes; "Ver sesiones" muestra la vista previa; "Emitir liquidación" la emite. Historial filtrable por mutual, con detalle y anulación (motivo y confirmación). Totales por moneda.
- **Reglas que inventé (a revisar).** (1) La liquidación es mensual por mutual. Puede haber más de una del mismo mes: la segunda solo toma las sesiones que la primera no tomó. (2) La cobertura que cuenta es la del paciente al emitir, no la de la fecha del turno. (3) El total de la liquidación es `insurerMinor`, la parte de la mutual. El copago de cada sesión (`copagoMinor`) se muestra en el detalle y en la vista previa, pero no se suma al total. (4) Una sesión sin tarifa para esa mutual no se liquida: se lista como sin valor. (5) Un mes sin sesiones pendientes responde 422. (6) Una mutual sin CUIT o dada de baja no se liquida. (7) La liquidación no depende de los comprobantes: una sesión puede tener comprobante y liquidación.
- **Decisiones del dueño (2026-11-20).** (a) Sí se liquida el copago. El importe a liquidar a la mutual es solo su parte (`insurerMinor`): el copago aparece en el detalle de cada sesión, pero no se suma al total. (b) Es lo esperado: si cambia la cobertura de un paciente después de emitir, la liquidación emitida no cambia.
- **Verificación.** `gofmt` y `go vet ./...` limpios. `go test ./...` en verde con las bases de test, incluidos `TestSettlementSchema` y `TestSettlementRepository` (13 subtests) y los 8 tests HTTP de liquidación. `pnpm typecheck` y `pnpm build` verdes. `pnpm e2e`: 33 de 33 en verde (la E2E de liquidación es T56). API reconstruida y corriendo en 8080 con este build; OpenAPI regenerado y `schema.d.ts` actualizado.
- **Migración `0022_settlement_copago.sql`.** Agrega `settlement_items.copago_minor` (bigint, por defecto 0, CHECK no negativo). El copago de la sesión se congela al emitir, junto con el importe de la mutual. El guard de inmutabilidad lo incluye: no cambia salvo la liberación. Aplicada en la base de desarrollo (versión 22).
- **Desarrollo.** Migración 0021 aplicada con `goose up` (versión 21). La API de 8080 corre este build y sirve los endpoints nuevos. La pantalla no se recorrió a mano contra datos reales: la cobertura es la E2E de T56.
- **Commit.** `391f69d` (`feat: add monthly settlement to mutuals, one session settled once (E6 T55)`), con las migraciones 0021 y 0022 y el frontend de `/liquidaciones`.

**L68 — E8: layout, UX y cliente pagador (plan aprobado)**

- **Pedido.** Una landing del consultorio como primera pantalla, resuelta por el dominio; popups con blur para crear, ver y editar; filtros visibles; y separar al cliente (quien paga) del paciente (quien se atiende). Cita completa en S24, S25 y S26.
- **Lo que mostró el código antes de planear.** El login pide el slug a mano y ningún host se resuelve, aunque `tenants.slug` ya se documenta como subdominio. `GET /tenants` exige sesión, así que no hay endpoint público, y el consultorio solo tiene nombre, slug, estado y zona horaria: no hay contenido para una landing. La agenda solo crea, atiende y cancela: **no se puede reprogramar** (T67). Ya existe `ConfirmDialog` sobre `<dialog>` nativo, base para el `Modal`. En Facturación el filtro de fechas vive en el panel lateral y, bajo `md`, en un `<details>` a mitad de página. En el shell, bajo `md` solo se ven 4 secciones y no hay "Más". El paciente carga datos fiscales, cobertura y moneda; el comprobante toma al comprador del paciente, y el tarifario y la liquidación usan la cobertura y la moneda del paciente. Hay 33 E2E en 9 specs atados al layout actual.
- **Etapa E8, tareas T62 a T77.** Base de UI (T62) y shell (T63). Landing: backend (T64), landing y login por host (T65) y "Mi consultorio" (T66). Pantallas: reprogramar en el backend (T67), agenda (T68), mutuales (T69) y usuarios (T70). Cliente pagador: backend (T71), contrato del paciente (T72), comprobantes (T73) y pantalla de clientes (T74). Pacientes (T75), facturación (T76) y E2E de cierre (T77).
- **Orden.** Primero T56 y E7 (T57 a T61), por decisión del dueño (S27). Dentro de E8: T62, T63, T64 a T66, T67 y T68, T69, T70, T71 a T74, T75, T76, T77. Facturación y la ficha del paciente van al final porque cambian con el cliente.
- **Consecuencia de la prioridad.** Los E2E de T56 y de E7 se reescriben en T77. Para abaratarlo se escriben con localizadores por rol y etiqueta, sin depender de la posición. El dashboard de E7 nace con el shell actual y pasa al nuevo en T63.
- **Modelo del cliente.** Agregado `Client`: nombre o razón social, documento, CUIT, condición fiscal, dirección fiscal, email, teléfono y moneda de facturación. `patients.client_id` obligatorio: un paciente tiene un solo cliente y un cliente puede tener varios pacientes. Al crear un paciente adulto, el cliente es el propio paciente y se crea en la misma operación; para un menor se elige o se crea el cliente. Los datos fiscales y la moneda salen del paciente. La mutual y el n.º de afiliado se quedan en el paciente, porque el afiliado es quien recibe la atención. Los comprobantes ya emitidos conservan su snapshot.
- **Reglas que inventé (a revisar).** (1) El profesional ve solo el nombre del cliente de sus propios pacientes; owner, admin, assistant y accountant ven y editan el cliente. (2) En la agenda, editar una serie cambia solo esa ocurrencia. (3) Un host sin consultorio responde un 404 genérico y la landing muestra la página de Aveniq con el alta. (4) Un consultorio suspendido no publica su landing. (5) La interfaz dice "Cliente" para quien paga.
- **Riesgos.** Resolver el consultorio por host: el host solo precarga el login, que sigue autenticando por credenciales; el endpoint público expone solo lo publicado y el caché del SSR varía por host. Los datos del cliente son personales (padres de menores). El contrato del paciente, de los comprobantes y de "sin facturar" cambia, como en T51; solo lo consume nuestro frontend.
- **Commit.** Ninguno todavía: este registro es el plan.

**L69 — T56: E2E de E6 y cierre de E6**

- **Spec nuevo `e2e/e10-settlement.spec.ts`** (9 tests, en serie). Cuenta la historia completa de E6: (1) el dueño da de alta una mutual con CUIT y carga el valor de la profesional para esa mutual (la mutual paga 12.000,00 y el copago es 3.000,00; el tarifario lista los dos y el total de 15.000,00); (2) la profesional registra un paciente de esa mutual con su número de afiliado, reserva el turno y lo marca atendido; (3) el contador emite el comprobante con el importe propuesto, que es el total (15.000,00); (4) el contador liquida el mes a la mutual: la línea muestra afiliado, profesional, importe de la mutual y copago, y el total a liquidar es 12.000,00, nunca 15.000,00; (5) esa sesión no se puede liquidar dos veces (la vista previa dice que no hay sesiones y "Emitir liquidación" queda deshabilitado); (6) el administrador lee la liquidación y no puede emitir ni anular; (7) la asistente y la profesional no ven el enlace "Liquidaciones"; (8) el contador anula la liquidación con motivo, la sesión queda "Liberada" y vuelve a poder liquidarse, y la anulada sigue en el historial.
- **Qué cubre de E6 y qué ya cubrían los otros specs.** `e6-coverage` (mutual y paciente con cobertura), `e7-tariff` (tarifario) y `e8-emission` (emisión de una sesión particular) siguen igual. El spec nuevo agrega el recorrido con mutual de punta a punta y la liquidación, que no tenía cobertura de navegador.
- **Reglas que quedaron probadas en el navegador.** La propuesta de una sesión de mutual es el total del tarifario (L66, decisión d). El total de la liquidación es solo la parte de la mutual y el copago se muestra sin sumarse (L67, regla 3). Una sesión se liquida una sola vez y anular libera. Emitir una liquidación no depende de que la sesión tenga comprobante (L67, regla 7).
- **Detalle de la prueba.** El mes de la liquidación se calcula en la zona horaria del consultorio a partir del turno reservado, porque "mañana" puede caer en el mes siguiente. Los nombres de mutual y paciente llevan una marca de tiempo, así que se puede correr más de una vez sin pisar datos.
- **Entorno.** `pnpm exec playwright test` falló al principio porque la caché de navegadores de este entorno no tenía el Chromium que pide la versión de Playwright del repo. Se instaló con `playwright install chromium`; no hubo cambios en el repositorio por eso.
- **Verificación.** `pnpm e2e`: 46 de 46 en verde (37 anteriores y 9 nuevos), con la API de 8080 y `pnpm dev` corriendo. No hubo cambios de código de producto: T56 solo agrega el spec. Con esto E6 queda cerrado.
- **Commit.** `6f08cb5` (`test: add E6 closing e2e for mutual billing and settlement (E6 T56)`), junto con el registro del plan de E8 (L68). El registro del hash va en un commit aparte.

**L70 — T57: permiso `reports:read:own` para el profesional**

- **Migración `0023_reports_read_own.sql`** (aplicada en la base de desarrollo, versión 23). Inserta `reports:read:own` en el catálogo, se lo da al dueño por definición (el patrón de `0010`) y a `professional`. La bajada borra el permiso y sus asignaciones caen por `ON DELETE CASCADE`.
- **Dominio.** `iam.PermReportsReadOwn` entra en `Catalog()` y en los permisos del profesional (`Grants`). El comentario del catálogo cita ahora las migraciones 0002, 0010 y 0023.
- **Tests.** La tabla `TestAllowsReplacesTheCoarseRoleGuard` suma cinco casos (profesional lee lo propio y no lo del consultorio, la asistente no tiene ninguno, el dueño tiene ambos). `TestReportScopes` fija el alcance: dueño, administrador y contador leen el consultorio entero con `reports:read`; el profesional solo lo propio; nadie más recibe el permiso angosto por la matriz; y una guarda que acepta los dos alcances deja pasar al profesional y no a la asistente. `TestPermissionMatrixDrift` y `TestRoleCatalogDrift` pasan con la base de test, y prueban que el catálogo de Go y las tablas no se separan en ninguno de los dos sentidos.
- **Reglas que inventé (a revisar).** (1) `reports:read:own` es un permiso más angosto, no una copia chica de `reports:read`: el administrador y el contador no lo tienen, porque su alcance ya lo contiene. (2) Un endpoint de informes acepta cualquiera de los dos y el handler reduce la respuesta al profesional que pregunta (T58). (3) El profesional no recibe `reports:read`: nunca ve el consultorio entero ni la lista de comprobantes.
- **Preguntas abiertas.** Ninguna.
- **Verificación.** `gofmt` y `go vet ./...` limpios. `go test ./...` completo en verde con las bases de test. En esta shell las variables `TEST_DATABASE_URL` y `TEST_APP_DATABASE_URL` no estaban definidas y los tests de drift se saltaban; se corrieron con las conexiones que documenta el README (Postgres portable en el puerto 5433). Ningún handler usa todavía el permiso nuevo, así que la API no necesita reiniciarse para T57.
- **Commit.** `d4b0e15` (`feat: add reports:read:own permission for the professional (E7 T57)`). El registro del hash va en un commit aparte.

**L71 — T58: API de reportes (facturado, atendido sin facturar)**

- **Ruta.** `GET /api/v1/reports/billing` con `from`, `to` (días civiles `YYYY-MM-DD`, ambos incluidos, en la zona horaria del consultorio), `groupBy` (`none`, `professional`, `coverage`, `insurer`, `modality`, `week`, `month`, `year`) y los filtros `professionalId`, `coverage`, `insurerId`, `modality`. Devuelve el marco (`from`, `to`, `timezone`, `groupBy`, `scope`), los `totals` y una fila por grupo. Cada cifra es una lista con una entrada por moneda: `billed` (cantidad e importe), `pending` y `unvaluedSessions`. Nunca se suman monedas ni se convierte.
- **Qué cuenta.** *Facturado*: comprobantes emitidos en el rango; el anulado no cuenta. *Atendido sin facturar*: turnos atendidos del rango sin comprobante emitido, valuados con el tarifario vigente el día del turno (total = parte de la mutual + copago, igual que la propuesta de la pantalla de facturación). El turno sin tarifa (o con tarifa en cero) se cuenta aparte en `unvaluedSessions`, nunca como cero. Anular un comprobante devuelve su turno a "sin facturar".
- **Cortes.** Facturado se corta por la foto del comprobante (profesional, cobertura, mutual, modalidad al emitir); atendido sin facturar, por el turno y por la cobertura, la mutual y la moneda actuales del paciente (lo que llevaría un comprobante emitido hoy). Semana = lunes a domingo; semana, mes y año se leen en el calendario del consultorio, así que un comprobante del 31/10 a las 23:30 en Buenos Aires es de octubre aunque en UTC ya sea noviembre. Lo que no trae el dato del corte (comprobante suelto, comprobante anterior a la foto) cae en el grupo de clave vacía: nunca se descarta, y las filas siempre suman los totales.
- **Alcance.** La guarda acepta `reports:read` o `reports:read:own`. El caso de uso decide el alcance por el rol: dueño, administrador y contador ven el consultorio (`scope: practice`); el profesional ve solo lo suyo (`scope: own`) y el filtro `professionalId` se fuerza a su propio usuario aunque el pedido nombre a un colega. Un comprobante suelto no es de ningún profesional, así que no entra en lo suyo. La asistente recibe 403 y no hay lista de comprobantes en ningún alcance.
- **Piezas.** Paquete de dominio `report` (puro: rango, filtro, cortes, `Build`), puerto `ReportRepository`, dos consultas `sqlc` (`ReportBilledVouchers`, `ReportPendingSessions`), adaptador Postgres, `billingapp.ReportUseCase` (valúa con una memoria por consulta de tarifa, así que se pregunta una vez por combinación y no una por turno), handler y mapeo de errores (422 para filtro o rango inválido, 403 para un rol sin lectura). Cableado en `Deps` y `cmd/api/main.go`. No hay migración.
- **Reglas que inventé (a revisar).** (1) El rango máximo es de 1830 días (cinco años): los turnos se valúan uno a uno y el rango no puede ser abierto. (2) `coverage=private` junto con `insurerId` es 422, porque un particular no tiene mutual. (3) Las cifras se leen en vivo de comprobantes y turnos; no hay tabla de resumen. Si un consultorio crece mucho, es lo primero a revisar.
- **Preguntas abiertas.** Ninguna.
- **Tests.** Dominio `report`: cortes, suma por moneda, turno sin tarifa aparte, filas que suman los totales, orden, periodos en la zona del consultorio (domingo 23:30 y 31/12 de noche), rango y filtros inválidos. HTTP (9): totales con anulado y fuera de rango, de pendiente a facturado y de vuelta con la anulación, rango en zona del consultorio, filas = totales, corte por mutual con copago, alcance propio, quién puede leer, aislamiento entre consultorios, pedidos inválidos. Postgres contra el esquema real: foto del comprobante, filtros, turnos pendientes con comprobante anulado, aislamiento por RLS y lectura sin transacción de consultorio.
- **Verificación.** `gofmt` y `go vet ./...` limpios. `go test ./...` completo en verde con las bases de test (conexiones del README, puerto 5433). `schema.d.ts` regenerado desde una API temporal en el puerto 8099 (solo suma la ruta nueva, 122 líneas) y esa API se detuvo. La API de 8080 que corre es la anterior: hay que reiniciarla para que sirva la ruta nueva (T59 la va a necesitar).
- **Commit.** `28f2e68` (`feat: add billing report API with billed and attended-unbilled figures (E7 T58)`). El registro del hash va en un commit aparte.

**L72 — T59: cifras en el inicio, con gráficos propios**

- **Dónde.** El inicio (`/`) suma el bloque "Cifras del consultorio" debajo de lo que ya tenía (las próximas 24 horas, o el acceso a facturación del contador). No hay ruta nueva: T63 ya mueve el inicio a `/panel` y el bloque va con él. Las pantallas de informes con filtros guardados son T60.
- **Qué muestra.** Tres cifras del período elegido: facturado (con la cantidad de comprobantes), atendido sin facturar (con la cantidad de sesiones valuadas) y sesiones sin tarifa, que se cuentan aparte y llevan al tarifario si el rol puede abrirlo. Un gráfico de barras por corte (cobertura, mutual, profesional, modalidad) del mismo período, con lo facturado y lo pendiente apilados. Un gráfico de columnas con los últimos 6 meses, que no depende del período: una evolución de un solo mes sería un punto.
- **Períodos.** Este mes, mes anterior, últimos 3 meses, este año. Se calculan en días civiles en la zona del consultorio (la del consultorio si se puede leer, y si no la de Buenos Aires), nunca con la zona del navegador. Lo que incluye el período en curso termina hoy.
- **Monedas.** Nunca se suman. Se muestra una moneda por vez y aparece un selector solo si los datos traen más de una.
- **Gráficos sin librería.** SVG para las columnas y CSS para las barras (`shared/ui/charts.tsx`). Ningún color es la única señal: la leyenda nombra las dos series, cada barra dice su valor en texto o en el título, y un lector de pantalla recibe una tabla con los mismos números. La escala arranca en cero y termina en un número redondo. Funciona en tema claro y oscuro con los tokens existentes.
- **Menú por rol.** `canReadReports`: dueño, administración, contador y profesional ven el bloque; la recepción no lo ve ni lo pide. El profesional lo ve como "Tus cifras", sin el corte por profesional (sería una sola fila), y la API ya le devuelve solo lo suyo. El contador sigue aterrizando en facturación y ve las cifras en el inicio. La sección propia "Informes" del menú llega con T60.
- **Piezas.** `entities/report/model.ts` (tipos del esquema, días civiles, períodos, rótulos), `features/reports/use-billing-report.ts`, `features/reports/components/figures-panel.tsx`, `shared/ui/charts.tsx` y `shared/ui/segmented.tsx` (el selector que T60 reutiliza). Tres lecturas del mismo informe: las cifras (sin corte, para que cambiar de corte no las redibuje), el corte y los meses.
- **Reglas que inventé (a revisar).** (1) El corte por defecto es cobertura. (2) Los comprobantes sin cobertura registrada (cargos sueltos y comprobantes anteriores a la foto) se rotulan "Sin cobertura registrada" y los de mutual sin nombre "Particular o sin mutual", en vez de una fila en blanco. (3) Un grupo sin importe en la moneda mostrada no se dibuja.
- **Preguntas abiertas.** Ninguna.
- **Verificación.** `tsc --noEmit` sin errores en `src/` (en el repo hay errores viejos en `.next/types`, un caché de rutas anteriores a `(private)`, que no vienen de este cambio). Capturas con datos reales para dueño, profesional (120.000 propios contra 136.502,50 del consultorio), contador y recepción (sin bloque). Capturas con respuestas simuladas solo en el navegador para dos monedas, pendiente, sesiones sin tarifa, cambio de corte, ancho de celular y tema oscuro. `pnpm e2e`: 46 de 46 en verde, con la API de 8080 reiniciada (sirve la ruta de T58). No se agregó un e2e propio: lo escribe T61 junto con los datos que necesita. No corrí `next build`, porque comparte la carpeta `.next` con el `pnpm dev` que está corriendo.
- **Commit.** `74f751a` (`feat: add billing figures and charts to the dashboard (E7 T59)`). El registro del hash va en un commit aparte.

**L73 — T60: informes guardados compartidos y exportación CSV**

- **Dónde.** Pantalla nueva `/informes` (entrada "Informes" en el menú, para dueño, administración, contador y profesional; la recepción ni la ve ni entra) y un enlace "Informes y exportación" desde las cifras del inicio. Es la misma lectura de T58 con el período, el corte y los filtros que elige la persona.
- **Qué se arma.** Período (este mes, mes anterior, últimos 3 meses, este año o personalizado con dos días), corte (sin corte, mes, semana, año, profesional, cobertura, mutual, modalidad) y filtros por profesional, cobertura, mutual y modalidad. El resultado es una tabla con facturado, comprobantes, atendido sin facturar, sesiones valuadas y sesiones sin tarifa, más la fila de total, una moneda por vez (nunca se suman). Un período personalizado que no se puede leer (día inexistente, invertido o de más de 5 años) lo dice y no pide nada.
- **Informes guardados.** Se guarda la pregunta, no las cifras: período, corte y filtros bajo un nombre. Un período relativo se guarda como relativo, así que "este mes" abierto el mes que viene responde por ese mes. Los ve todo el consultorio y cada uno los calcula con su rol: un profesional que abre el informe de otro sigue viendo solo lo suyo. Migración `0024_saved_reports.sql` (tabla con RLS, nombre único por consultorio sin distinguir mayúsculas ni espacios, claves compuestas del mismo consultorio para autor, profesional y mutual, y checks que repiten las reglas del dominio).
- **Quién cambia qué.** Guardan y abren: dueño, administración, contador y profesional (los que leen informes). Cambia o quita un informe su autor, el dueño y la administración (`canManage` lo calcula la API y la pantalla lo respeta). Quitar pide confirmación. Los demás pueden abrirlo y guardar una copia con otro nombre.
- **API.** `GET` y `POST /api/v1/reports/saved`, `PUT` y `DELETE /api/v1/reports/saved/{id}`. Nombre repetido: 409. Definición que el informe no podría responder (días con período relativo, personalizado sin días o invertido, mutual con cobertura particular, referencias de otro consultorio): 422. Informe de otro consultorio: 404. Informe ajeno a quien no puede cambiarlo: 403.
- **CSV.** Se arma en el navegador con lo que está en pantalla, sin pedir nada de nuevo (a un profesional le sale solo lo suyo). Pensado para una planilla en español: `;` entre celdas, coma decimal sin separador de miles, marca de orden de bytes para que Excel lea los acentos y fin de línea CRLF. Una fila por grupo y moneda; las sesiones sin tarifa se cuentan una vez por grupo, en su primera fila. La última línea, "Total", repite las sumas del período. Un nombre que empieza con `=`, `+`, `-`, `@` o tabulación se escribe con un apóstrofo delante para que la planilla no lo lea como fórmula. Nombre del archivo: `informe-por-modalidad-2026-11-01_2026-11-22.csv`. Sin PDF y sin librería de gráficos, como se decidió en L61.
- **Listas de los filtros.** Dueño, administración y contador leen profesionales y mutuales de facturación (`/billing/professionals` y `/billing/settlement-insurers`), que el contador puede abrir. El profesional no tiene filtro de profesional y lee las mutuales del catálogo. Una mutual o un profesional que ya no figuran en la lista pero están en un informe guardado se siguen mostrando con su nombre.
- **Reglas que inventé (a revisar).** (1) Cualquiera que lee informes puede guardar uno compartido; si se prefiere que lo guarde solo quien administra, es un cambio en un guard. (2) Un informe guardado por alguien que luego pierde el rol queda en el consultorio; solo el dueño y la administración lo pueden quitar. (3) El corte por defecto de la pantalla es mes. (4) El CSV incluye todas las monedas aunque la tabla muestre una; sin filtro de moneda en el archivo. (5) Los informes guardados no tienen "dueño exclusivo" ni carpetas: un nombre, una pregunta.
- **Preguntas abiertas.** Ninguna.
- **Tests.** Dominio `report`: alta, revisión y validación de la definición. HTTP (7): compartido entre lectores con `canManage` por rol, solo autor/dueño/administración cambian o quitan, el autor quita lo suyo, nombre único sin distinguir mayúsculas, definiciones inválidas, aislamiento entre consultorios, roles sin informes. Postgres contra el esquema real: lectura con los nombres, nombre único, referencias de otro consultorio, aislamiento por RLS, escritura sin alcance y los checks de la tabla frente a un escritor que salta el dominio. E2E `e7-reports.spec.ts` (7): lectura y descarga del CSV con su cabecera y su marca, período inválido, el dueño guarda y comparte (y el nombre repetido se rechaza), el contador abre sin poder quitar y guarda el suyo, el profesional ve solo lo suyo, la recepción no tiene informes, el dueño quita cualquiera con confirmación.
- **Verificación.** `gofmt` y `go vet ./...` limpios; `go test ./...` completo en verde con las bases de test. Migración 0024 aplicada a la base de desarrollo con goose. `schema.d.ts` regenerado desde una API temporal en 8099 (+256 líneas). `tsc --noEmit` sin errores en `src/`. `pnpm e2e`: 50 de 53 en verde y 1 caída, ajena a este cambio: `e8-emission` ("reserva una sesión para mañana") agotó las horas libres de mañana del profesional demo, porque cada corrida completa agenda una y hoy ya hubo varias; sus dos tests dependientes quedaron sin correr. Se resuelve solo con otro día o limpiando los turnos demo. Capturas con datos reales de dueño, contador (abre el informe compartido), profesional (solo lo suyo), rango inválido y ancho de celular. Detalle visual corregido tras las capturas: los importes de la tabla ya no se parten en dos líneas. No corrí `next build`.
- **Commit.** `86816d8` (`feat: add shared saved reports and CSV export (E7 T60)`). El registro del hash va en un commit aparte.

**L74 — T61: E2E de E7 y cierre de E7**

- **Spec nuevo `e2e/e7-figures.spec.ts`** (5 tests, en serie). Cuenta lo que E7 promete con las cifras: (1) el contador emite dos comprobantes sueltos (1.500,00 y 800,50) y el facturado del informe sube exactamente los 2.300,50 y 2 comprobantes; anula el de 1.500,00 y el informe queda 800,50 y 1 comprobante por encima de la lectura inicial (lo anulado no cuenta); (2) el dueño descarga el CSV y su línea "Total;ARS;…" dice el mismo importe y la misma cantidad que la tabla, y el inicio muestra el mismo facturado con la misma cantidad de comprobantes (inicio, pantalla de informes y CSV leen lo mismo); (3) contador y administración ven "Cifras del consultorio" en el inicio y el enlace "Informes"; (4) el profesional ve "Tus cifras", la pantalla le dice "Solo tus turnos y comprobantes", su facturado es menor que el del consultorio (los comprobantes sueltos de la prueba anterior no son suyos) y, pidiendo a la API el consultorio entero cortado por profesional con su propio token, recibe `scope=own` y a lo sumo una fila; (5) la recepción no ve cifras ni "Informes" y la API le responde 403.
- **Cómo se evita depender de los datos del consultorio.** Cada comprobación es una diferencia contra una cifra leída justo antes o una comparación entre dos vistas de la misma cifra. Para hablar con la API con el rol de la persona, el test toma el token de los pedidos que la propia aplicación ya hizo (el token vive en memoria), en vez de iniciar sesión dos veces.
- **Qué cubre E7 en total.** `e7-reports` (T60: lectura y CSV, período inválido, informes guardados y compartidos, quién los quita, el profesional solo ve lo suyo, la recepción no entra), `e7-figures` (T61: las cifras se mueven con lo que se emite y se anula, y coinciden entre inicio, informe y CSV; alcance por rol) y `e9-responsive`, que ahora incluye `/informes` en las pantallas que no desbordan a 390 px. Lo "atendido sin facturar" (valuado con el tarifario vigente, sin tarifa aparte) no tiene prueba de navegador propia: lo cubren las pruebas HTTP y de Postgres de T58, y armarlo en el navegador exige el recorrido de 40 segundos de reservar y atender un turno, que `e10-settlement` ya hace para otra cosa. Queda dicho aquí para que T77 lo reescriba junto con el resto.
- **Verificación.** `tsc --noEmit` sin errores en `src/` ni en `e2e/`. Los 5 tests nuevos en verde, `e9-responsive` en verde (4 de 4) y `e7-reports` en verde (7 de 7). En la corrida completa de `pnpm e2e` quedaron 46 en verde y 3 caídos más 9 sin correr, todos por el mismo motivo ajeno al código: `e2`, `e10-settlement` y `e8-emission` buscan una hora libre del profesional demo y hoy es domingo, cuando esos specs reservan solo las horas que quedan del día (la semana de la agenda termina hoy), y las corridas completas de hoy ya las agotaron. No se tocó ningún spec para forzarlo. Se resuelve solo mañana, con la agenda de otra semana. Antes, en la corrida completa de la tarde, esos mismos specs habían pasado salvo `e8-emission`.
- **Cierre de E7.** T57 (permiso), T58 (API), T59 (cifras en el inicio), T60 (informes guardados y CSV) y T61 (E2E) están hechos. Pendiente heredado para E8: el menú de celular muestra solo 4 secciones y "Informes" no entra ahí; lo resuelve T63 (barra con "Más").
- **Siguiente.** E5.1 (L58 aceptación de invitaciones, L59 aviso del contador) según el orden de L61, y luego E8.
- **Commit.** `796e6c2` (`test: add E7 closing e2e for report figures and role scope (E7 T61)`). El registro del hash va en un commit aparte.

**L75 — T78: el estado del trial llega a todo usuario autenticado (E5.1, aviso del contador)**

- **El hueco.** El frontend de T47 leía `GET /tenants` para saber si el trial había vencido, y ese permiso (`tenant:read`) no lo tiene el contador: ni el contador ni ningún rol sin él veía el banner ni los formularios deshabilitados, y solo se enteraba por un 403 después de escribir.
- **Decisión (del dueño).** Mostrarlo a todo usuario autenticado, también recepción y contador. El estado del trial no es un dato del consultorio sino una condición de uso que cualquiera que trabaje ahí necesita para no perder lo que escribió.
- **Ruta nueva `GET /api/v1/practice/status`.** Solo exige estar autenticado (sin permiso). Devuelve `status`, `timezone`, `trialEndsAt` y `expired`, calculado en el servidor con su reloj y la misma regla de dominio que el guard (`TrialExpired`). No lleva id, slug, nombre ni fecha de alta: eso sigue siendo de `tenant:read`. Caso de uso `PracticeStatusUseCase` en `application/tenant`.
- **Frontend.** `PracticeProvider` lee el estado para todos y `GET /tenants` solo para quien puede (lo que ya mostraba el nombre del consultorio). `expired` sale del estado del servidor; el shell, el inicio y la pantalla de informes toman de ahí la zona horaria y el aviso. `schema.d.ts` regenerado.
- **Seed.** El consultorio vencido tiene ahora un contador, `contador-vencido@aveniq.local`, con la misma contraseña de desarrollo que las demás cuentas, para poder probarlo.
- **Tests.** HTTP `TestEveryRoleCanReadTheStateOfItsPractice`: los 5 roles, con consultorio vencido y con consultorio vigente, comprobando que no se filtran campos de `tenant:read` y que sin token responde 401. E2E (`e5-trial`): el contador del consultorio vencido llega a facturación, ve el banner y tiene "Concepto" y "Emitir comprobante" deshabilitados. El contador del consultorio demo (dentro del trial) sigue emitiendo en `e4-billing`, sin banner.
- **Commit.** `fafceab` (`feat: publish the trial state to every role (E5.1 T78)`). El registro del hash va en un commit aparte.

**L76 — T79: una invitación no abre cuentas en un consultorio con trial vencido (E5.1, aceptación de invitaciones)**

- **El hueco.** `trialGuard` rechaza toda escritura de quien trae un token, pero deja pasar `/invitations/preview` y `/invitations/accept` porque quien abre un enlace no tiene sesión. Resultado: un enlace emitido antes del vencimiento seguía creando cuentas en un consultorio de solo lectura.
- **Decisión (del dueño).** Rechazarla con 403 `trial_expired` y un mensaje claro en `/invitacion`.
- **Dónde vive.** En los casos de uso, no en el guard: el guard no sabe quién es el invitado. `AcceptUseCase` y `PreviewUseCase` reciben un `TrialExpiry` (el mismo `TrialExpiredUseCase` del guard). El error de dominio es `tenant.ErrTrialExpired`, que `problem()` traduce al mismo cuerpo que el guard (`code: trial_expired`, tipo `trialExpiredError`, con las constantes compartidas).
- **Orden de las respuestas.** Primero se comprueba que el enlace abre una cuenta y recién después el trial. Un enlace malformado, desconocido, usado o vencido sigue respondiendo 410 igual que antes: el estado del trial no sirve para adivinar enlaces. Con el trial vencido y el enlace vigente se responde 403 antes de calcular el hash de la contraseña. El rechazo no gasta el enlace.
- **Previsualización.** También responde 403, para que el invitado lo sepa al abrir el enlace y no después de escribir su contraseña. Solo lo ve quien tiene un enlace real.
- **Frontend.** `/invitacion` muestra "El consultorio no puede sumar cuentas ahora" con un texto que explica que el período de prueba terminó, que el enlace no se gastó y que avise al titular. Lo hace tanto al abrir el enlace como si el rechazo llega al enviar. Nueva ayuda `apiErrorCode` en `shared/api/client.ts`.
- **Seed.** Un consultorio vencido no puede emitir invitaciones (sus escrituras están rechazadas), así que el seed deja una invitación permanente en `demo-vencido` (`invitada@aveniq.local`, rol recepción, sin vencimiento práctico). Su secreto se deriva de la contraseña de desarrollo (SHA-256 de un prefijo fijo más la contraseña, en base64url) en vez de escribirse en el repositorio, y el E2E deriva el mismo valor de `E2E_PASSWORD`. No se imprime.
- **Tests.** HTTP `TestAnExpiredTrialTakesNoAccountFromAnInvitationLink`: la vista previa y la aceptación de un enlace vigente de un consultorio vencido dan 403 `trial_expired`; un enlace que no abre nada sigue dando 410 en ambas; y, al volver a estar vigente el consultorio, el mismo enlace crea la cuenta (no se gastó). E2E (`e5-trial`): contra el consultorio vencido la API responde 403 `trial_expired` en vista previa y aceptación y la página muestra el aviso sin el botón "Crear cuenta"; con un enlace del consultorio demo, la misma página muestra el formulario (control positivo). No hay tests de caso de uso aparte: el paquete `invitation` no tenía y las pruebas HTTP ejercen los casos de uso reales con repositorios falsos.
- **Verificación.** `gofmt` y `go vet ./...` limpios; `go test ./...` completo en verde con las bases de test. API reiniciada con el cambio, `schema.d.ts` regenerado, `tsc --noEmit` sin errores en `src/` ni `e2e/`. `pnpm e2e`: 49 en verde, 3 caídos y 9 sin correr, otra vez `e2`, `e10-settlement` y `e8-emission` por la agenda del profesional demo (domingo, sin horas libres), igual que en L74; los 8 tests de `e5-trial` pasan.
- **Commit.** `e99e824` (`feat: refuse invitations into a practice with an expired trial (E5.1 T79)`). El registro del hash va en un commit aparte.

**L77 — T62: base de UI de E8 (`Modal`, `FormModal`, `FilterBar`, `PageHeader`; `ConfirmDialog` migrado)**

- **Qué hay.** `shared/ui/modal.tsx`: popup nativo `<dialog>` abierto con `showModal`, fondo con blur, Esc, clic en el fondo y botón "Cerrar" pasan todos por el mismo pedido de cierre, y el foco vuelve al control que lo abrió. Bajo `md` es una hoja a pantalla completa, con "Cerrar" al alcance del pulgar. Con `dirty` pregunta antes de descartar ("¿Descartar los cambios?"); con `busy` no cierra mientras se guarda.
- `form-modal.tsx`: popup con formulario. Detecta la primera edición con los eventos del propio formulario, así que ninguna pantalla lleva su bandera de cambios; el botón de envío vive en el pie y apunta al formulario por id; el error se muestra dentro del formulario con `role="alert"`.
- `filter-bar.tsx` (barra de filtros con `role="search"`, pegajosa solo si se pide) y `page-header.tsx` (título, descripción y acción primaria, a la derecha desde `sm`).
- `ConfirmDialog` se reescribió sobre `Modal` con la misma API, así que sus consumidores no cambian.
- **Esc.** Se toma del teclado a nivel documento y se previene, en vez de depender del evento `cancel` del diálogo. Chrome envía `cancel` solo si hubo una activación del usuario desde el último cierre cancelado: con la pregunta de descarte visible, un segundo Esc sin clic cerraba el popup sin preguntar y saltaba la guarda. Se reprodujo con un script y quedó corregido; el evento `cancel` se conserva para el resto de los pedidos de cierre de la plataforma.
- **Verificación.** `tsc --noEmit` sin errores en `src/` ni `e2e/`. `e8-base-ui` (2 tests nuevos: Esc y clic en el fondo cierran sin borrar nada y sin pedido DELETE, el fondo tiene blur y el foco vuelve al botón; en celular la hoja ocupa la pantalla y "Cerrar" queda visible) más `e3-care`, `e7-reports`, `e7-tariff` y `e9-responsive`: 23 de 23 en verde. `FormModal` todavía no tiene consumidor de producción: su guarda de cambios, el bloqueo durante el guardado, el error dentro del popup, el retorno del foco y la hoja en celular se verificaron con una página temporal de prueba (9 pasos, todos en verde), que se borró antes de cerrar. Queda para T68/T69 cubrirlo con E2E propio. `pnpm e2e` completo: 51 en verde, 3 caídos y 9 sin correr; los caídos son los de siempre (`e2`, `e10-settlement`, `e8-emission`) por la agenda demo del domingo, y los 9 sin correr son los pasos siguientes dentro de esos mismos `describe` seriales.
- **Commit.** `292269e` (`feat: add the base popup, filter bar and page header (E8 T62)`). El registro del hash va en un commit aparte.
- **Siguiente.** T63 (shell con sidebar, "Más" en celular, `/` público y el inicio en `/panel`).

**L78 — T63: shell con rótulos desde `lg`, "Más" en celular, `/` público y el inicio en `/panel`**

- **Qué cambia.** `/` es ahora una portada pública (`app/page.tsx`) con el nombre y "Entrar". El inicio pasa a `/panel` (`(private)/panel/page.tsx`, movido con `git mv`). `homePathFor` lleva a `/panel` a todos salvo al contador, que sigue en `/facturacion`. El enlace "Inicio", el logo del rail y la redirección del login apuntan a `/panel`.
- **Rail.** Desde `lg` muestra el nombre de cada sección junto al ícono (ancho de 14 rem). En `md` sigue solo con íconos. El contador de "sin facturar" pasa a la misma fila.
- **Celular.** La barra inferior muestra 4 secciones y un "Más" que abre una popup con las demás, usando el `Modal` de T62. Antes, desde la quinta sección no había forma de llegar en celular. La barra ahora queda fija al pie: antes iba al final del documento y había que scrollear hasta el fondo para usarla. El `pb-20` de `ScreenFrame` ya suponía una barra fija. "Más" se marca como activo cuando la pantalla actual está entre las plegadas.
- **Decisión a revisar.** Lo que pedía "`/` público" en T63 se resolvió con una portada mínima que no mira la sesión, con "Entrar" y el alta. T65 la reemplaza por la landing del consultorio según el host. Mientras tanto, quien tiene sesión y abre `/` ve la portada y no el panel: llega al panel desde "Inicio" o el logo.
- **Referencias movidas.** Los E2E que entraban con `goto("/")` pasan a `/panel`: `e2`, `e4-billing`, `e7-figures`, `e7-tariff`, y la lista de pantallas de `e9-responsive`. No había otra dependencia de `/` en el código.
- **E2E nuevo `e8-shell`** (6 tests): la portada es pública y lleva al login; el dueño aterriza en `/panel` con "Inicio" marcado; el contador sigue aterrizando en `/facturacion`; a 1280 px los rótulos se ven; en celular "Más" abre las cinco secciones plegadas, "Usuarios" lleva a su pantalla y la popup se cierra; Esc la cierra sin cambiar de pantalla; y la barra sigue al pie después de scrollear.
- **Verificación.** `next typegen` y `tsc --noEmit` sin errores en `src/` ni `e2e/`. Focalizados (`e8-shell`, `e8-base-ui`, `e9-responsive`, `e2`): 14 de 15; el caído es `e2` por la agenda del domingo. `pnpm e2e` completo: 57 en verde, 3 caídos y 9 sin correr. Los caídos son `e2`, `e10-settlement` y `e8-emission` por la agenda demo del domingo, igual que en L74 a L77. Las capturas a 1280, 800 y 390 px se revisaron a mano: el celular muestra la barra fija con "Más", y la popup abierta ocupa la pantalla.
- **Commit.** `07bcc2d` (`feat: move the dashboard to /panel and add the shell labels and phone menu (E8 T63)`). El registro del hash va en un commit aparte.

**L79 — T64: backend de la landing (`tenant_profiles`, `tenant_domains`, lectura pública por host y edición)**

- **Qué cambia.** Migración `0025_landing.sql`: `tenant_profiles` (una fila por consultorio, con RLS como el resto de las tablas de negocio; límites en `CHECK`) y `tenant_domains` (host → consultorio, único por host, sin RLS a propósito porque el host es lo que identifica al consultorio antes de que exista contexto de tenant). Dominio nuevo `internal/domain/landing` (perfil, validación, normalización de host y resolución de subdominio). Puertos `LandingRepository` y `TenantDomainRepository`, adaptadores Postgres, casos de uso `landingapp` y tres rutas: `GET /api/v1/public/landing?host=` (sin sesión), `GET` y `PUT /api/v1/practice/landing` (`tenant:settings`). Auditoría `landing.updated` en la misma transacción del guardado. `schema.d.ts` regenerado desde el router: 184 líneas agregadas, ninguna borrada.
- **Decisiones a revisar.**
  1. El subdominio es `<slug>.<BASE_DOMAIN>` y se resuelve por el slug. Un dominio propio se resuelve por `tenant_domains`; esa tabla se carga a mano (S24), todavía no hay endpoint para cargarla.
  2. Lo público es el slug más los textos de la landing. No salen ids, tenant, fechas de auditoría ni nada clínico.
  3. Host desconocido, dominio ajeno y consultorio suspendido responden el mismo 404, con el mismo cuerpo. Así el público no puede saber qué consultorios existen ni cuáles están suspendidos.
  4. Con el trial vencido la lectura pública sigue respondiendo: la landing es lo que el consultorio le dice al mundo, no un servicio de la suscripción. La edición la frena el guard existente con 403 `trial_expired`.
  5. Rate limit público de 60 lecturas por minuto y cliente, y falla cerrado: si el contador no responde, 503.
  6. Un consultorio que todavía no guardó su landing responde solo su nombre. Nunca es un error para el público.
  7. El `PUT` reemplaza el texto completo, no lo parchea: un campo que no viaja se guarda vacío.
  8. Los límites se cuentan en caracteres, no en bytes (`ñ` cuenta uno). Se validan en el dominio y se repiten como `CHECK` en la base.
- **Verificación.** `go build ./...`, `go vet ./...` y `gofmt` sin observaciones. `go test ./...` con las bases de test en verde (el paquete de Postgres tarda unos 90 s). Los nuevos cubren: el dominio (límites, email, teléfono, host, subdominio), el round-trip y el upsert contra la base real, RLS entre consultorios, el mapa de hosts, los `CHECK` y el `UNIQUE` por host, y las rutas (solo campos publicados, host ambiguo igual a inexistente, rate limit y fail closed, permisos, auditoría, trial vencido, aislamiento). `tsc --noEmit` en el frontend sin errores.
- **Base de desarrollo.** Migración `0025` aplicada con goose (versión 25). La API de 8080 la reinició el usuario con este build.
- **Commit.** `8b8813d` (`feat: add the public landing backend with tenant profiles and domains (E8 T64)`). El registro del hash va en un commit aparte.

**L80 — T65: landing SSR y login resuelto por el host (`demo.localhost`)**

- **Qué cambia.** `/` deja de ser siempre la portada genérica de Aveniq (T63): en el servidor lee el host (`x-forwarded-host` o `Host`), llama a `GET /api/v1/public/landing?host=` y, si responde 200, muestra la landing del consultorio; si no, la pantalla de plataforma con alta. `/login` usa el mismo fetch: cuando el host resuelve, el slug viene de la landing, el campo Consultorio queda oculto y el encabezado muestra el nombre del consultorio; en un host genérico sigue el campo y `?consultorio=` como respaldo para invitaciones y registro. En desarrollo, `demo.localhost:3000` apunta al consultorio demo del seed (misma regla que el backend con `BASE_DOMAIN=localhost`).
- **Piezas.** `shared/request-host.ts`, `entities/landing/` (modelo y `fetch-public`), `features/landing/components/` (`PracticeLanding`, `PlatformHome` extraído de la portada vieja), `LoginForm` con `hideTenantField`, E2E en `e8-shell` (localhost vs `demo.localhost`) y `signInAs` que solo rellena Consultorio si el campo está visible.
- **Decisiones que siguen.** (L68.3) Host sin consultorio o suspendido → API 404 → pantalla Aveniq. La ruta no mira la sesión: quien ya inició sesión y abre `/` ve la landing o la plataforma, no el panel (igual que T63). `API_ORIGIN` en el servidor para el cliente `serverApi`.
- **Verificación.** `tsc --noEmit` sin errores en `src/` y `e2e/`. `e8-shell`: 7 de 7 en verde (incluye landing en `demo.localhost` y Consultorio oculto en login). README: nota en la tabla de puertos.
- **Commit.** `814f380` (`feat: add host-resolved practice landing and sign-in (E8 T65)`). El registro del hash va en un commit aparte.
- **Siguiente.** T66 (pantalla "Mi consultorio" para editar la landing).

**L81 — T66: pantalla "Mi consultorio" (edición de la landing)**

- **Qué cambia.** Ruta nueva `/mi-consultorio` en el menú (owner y admin, `tenant:settings`): lee `GET /api/v1/practice/landing`, formulario con los siete campos de S24 y `PUT` de reemplazo completo. Límites alineados al dominio Go. Con trial vencido el botón queda deshabilitado (`useWritesLocked`). En la cabecera, enlace a `demo.localhost:3000` y vista previa en `/` en otra pestaña.
- **Piezas.** `entities/landing/model.ts` (`canManageLanding`, límites), `use-practice-landing`, `landing-editor-form`, `practice-settings-screen`, ícono y entrada en el shell, `e8-landing-editor` (guardar y ver en `demo.localhost`), `e8-shell` suma "Mi consultorio" en "Más", `e9-responsive` incluye la ruta.
- **Verificación.** `next typegen` + `tsc --noEmit` en verde. `e8-landing-editor` y `e8-shell` (8 tests de shell) en verde.
- **Commit.** `349fe4f` (`feat: add practice landing editor screen (E8 T66)`). El registro del hash va en un commit aparte.
- **Siguiente.** T67 (reprogramar turno en el backend).

**L82 — T67: reprogramar turno (backend)**

- **Qué cambia.** `POST /api/v1/appointments/{id}/reschedule` con `startsAt`, `endsAt` y opcionalmente `modality` y `notes`. Solo turnos `scheduled`; atendido o cancelado responde transición inválida. El solapamiento sigue en `appointments_no_overlap` (23P01 → 409). Auditoría `appointment.rescheduled` en la misma transacción que el `UPDATE`.
- **Piezas.** Dominio `Reschedule` + `validateInterval`, query `RescheduleAppointment`, puerto y repositorio, `RescheduleAppointmentUseCase`, handler y cableado en `main`/`Deps`.
- **Verificación.** `go build ./...` y tests de dominio/aplicación de `schedule` en verde; test de esquema Postgres para reprogramar en intervalo ocupado (con `TEST_DATABASE_URL`).
- **Commit.** `cbcade6` (`feat: add appointment reschedule endpoint with overlap and audit (E8 T67)`). El registro del hash va en un commit aparte.
- **Siguiente.** T68 (agenda en frontend con popups y reprogramar).

**L83 — T68: agenda con filtros, popups y reprogramar**

- **Qué cambia.** La agenda usa `PageHeader`, `FilterBar` pegajosa (semana anterior / hoy / siguiente + profesional + "Nuevo turno"), tablero semanal sin formularios inline. Reservar (turno o serie) abre `FormModal`; día vacío con "Sin turnos — agendar" precarga la mañana; detalle en `Modal` con atender, cancelar y "Cambiar fecha" (`FormModal` → `POST …/reschedule`, T67). `canManageAppointment` alinea el alcance del profesional.
- **Piezas.** `appointment-fields`, `appointment-booking-modal`, `appointment-detail-modal`, `week-calendar` reescrito; `e8-agenda`.
- **Verificación.** `tsc --noEmit` en verde; `e8-agenda` (popup nuevo turno y celda vacía).
- **Commit.** `708bfba` (`feat: rework agenda with filter bar, popups and reschedule (E8 T68)`). El registro del hash va en un commit aparte.
- **Siguiente.** T69 (mutuales en popup).

**L84 — T69: mutuales en popup (crear y editar)**

- **Qué cambia.** `/mutuales` deja el formulario inline: `PageHeader` con "Nueva mutual", alta y edición en `InsurerFormModal` (`FormModal`). Dar de baja sigue con `ConfirmDialog`. Trial vencido deshabilita acciones como antes.
- **Piezas.** `insurer-form.tsx` (`InsurerFormModal`), `insurers-screen.tsx`, `e8-insurers` (alta en popup).
- **Verificación.** `tsc --noEmit` en verde. `e8-insurers` y `e7-tariff` (7) en verde.
- **Commit.** `56f135d` (`feat: open insurer create and edit in popup modals (E8 T69)`). El registro del hash va en un commit aparte.
- **Siguiente.** T70 (usuarios: búsqueda, invitaciones y popups).

**L85 — T70: usuarios con búsqueda, filtros e invitación en popup**

- **Qué cambia.** `/usuarios` usa `PageHeader` y `FilterBar` (buscar, rol, estado + "Invitar"). El formulario inline de invitación pasa a `InviteFormModal`; tras generar el enlace, el mismo flujo abre un segundo popup con copiar. El rol se edita con `UserEditModal`; dar de baja sigue en la tabla con `ConfirmDialog`.
- **Piezas.** `users-screen.tsx`, `invite-form.tsx` (`InviteFormModal`), `user-edit-modal.tsx`, `user-table.tsx`, `e8-users`.
- **Verificación.** `tsc --noEmit` en verde. `e8-users` (2) y `e8-base-ui` (2) en verde.
- **Commit.** `e2aa818` (`feat: add user search, filters and invite or edit popups (E8 T70)`). El registro del hash va en un commit aparte.
- **Siguiente.** T71 (cliente pagador — backend).

**L86 — T71: backend del cliente pagador (`clients`)**

- **Qué cambia.** Migración `0026_billing_clients.sql`: tabla `clients` (fiscal + moneda), `patients.client_id` obligatorio con backfill uno-a-uno, permisos `client:read` / `client:write`. Dominio `client`, repositorio, rutas `GET/POST/PATCH /api/v1/clients` y activate/deactivate. Alta de paciente crea el cliente propio en la misma transacción de tenant. El contrato HTTP del paciente sigue igual hasta T72.
- **Piezas.** `domain/client`, `application/client`, `client_repository`, `client_handlers`, drift en `permission.go` + test de matriz.
- **Verificación.** `go build ./...`, `go test ./...` en verde (incluye `TestClientRoutesRespectTheMatrix` y drift de permisos con bases de test). Aplicar goose `0026` en la base de desarrollo antes de reiniciar la API.
- **Commit.** `55669e8` (`feat: add billing clients with patient client_id backfill (E8 T71)`). El registro del hash va en un commit aparte.
- **CI (tests postgres).** Tras `client_id` obligatorio, los tests de repositorio crean cliente con `persistPatient` (misma forma que la app). Commits `2a3b2b8` (seeds/schema), `a498706` (sqlc v1.31.1), `071f1d2` (repos).
- **Siguiente.** T73 (comprobantes leen comprador del cliente).

**L87 — T72: contrato HTTP del paciente (fiscal y moneda en el cliente)**

- **Qué cambia.** `POST /patients` exige `client` (o `clientId` existente) con `billingCurrency` y datos fiscales; `GET/PATCH /patients` ya no devuelven ni aceptan `taxId`, condición fiscal, dirección fiscal ni `billingCurrency`. La respuesta incluye `clientId` y `clientDisplayName`. Cobertura (`coverageKind`, `insurerId`, `memberNumber`) sigue en el paciente. La fila del paciente sigue espejando fiscal/moneda hacia el cliente para tarifas y comprobantes hasta T73.
- **Piezas.** `patient_handlers`, `patientapp` (`ProfileInput`, `CreateInput.ClientProfile`, `PatientView`), `Get`/`List` cargan el nombre del cliente.
- **Verificación.** `go test ./...` (Backend). Regenerar OpenAPI/`schema.d.ts` en Frontend antes de T75.
- **Commit.** `99f8d41` (`feat: move patient fiscal fields to billing client on create (E8 T72)`). El registro del hash va en un commit aparte.
- **Siguiente.** T73 (comprobantes leen comprador del cliente).
- **L88 — CI en rojo por el contrato de T72, y la rama local vieja.** El clon local estaba **45 commits atrás** de `origin/main` (`60f4741`, 20/11) mientras el remoto ya tenía T62–T72 del 22/11; todo el diagnóstico anterior de esa sesión se hizo sobre ese árbol viejo. `git pull --ff-only` puso el árbol en `2e40393`. El run `45062350849` fallaba en dos jobs y el Frontend tenía causa clara: `99f8d41` movió los datos fiscales y la moneda al cliente y el commit `2e40393` regeneró `schema.d.ts` **sin actualizar las tres pantallas que los leían** (`patient-table`, `patient-detail`, `patient-form`), 16 errores de tipos. El job de Backend fallaba en `TestScheduleSchema/rescheduling_into_an_occupied_interval_is_refused` con `error = <nil>, want SQLSTATE 23P01`, y **el árbol de Go era idéntico entre el run verde de las 19:24 y el rojo de las 19:43**: era un test no determinista, no un defecto del constraint. `firstID` elegía el turno con `LIMIT 1` sin `ORDER BY`; si Postgres devolvía el turno de las 21:00, moverlo a las 21:15 no solapa nada. Se cambió por `earliestSlotID` con `ORDER BY starts_at, id` (`ac4aa51`) — verificado por rerun del mismo run: Backend verde, Frontend seguía rojo con los 16 errores. `docker` no está disponible en esta máquina y no hay Postgres en 5432, así que ese test sólo corre en CI o levantando el entorno con `scripts/local-up.ps1`.
- **L89 — T74 y T75 adelantados a T73 (decisión de alcance).** El orden del plan era T73 → T74 → T75, pero T73 (comprobantes por cliente) no destraba CI mientras las pantallas de paciente sí. Se hizo la mitad que corresponde al contrato nuevo. T74 (`2b3cace`): entidad `client` con los permisos de la migración 0026 (el contador lee y no escribe), hook `useClients`/`useClient`, popup de alta y edición, pantalla `/clientes` con filtros de búsqueda y estado, entrada en el shell, y el formulario de paciente creando un cliente a nombre del paciente (por defecto) o vinculando uno existente. La ficha y la tabla de pacientes dejaron de leer campos que el paciente ya no tiene: la tabla nombra al cliente que paga y la ficha lee sus datos fiscales del cliente mismo. T75 (`740941b`): crear y editar en el `FormModal` compartido con toda la validación intacta, ficha en `/patients/[id]` con las mismas pestañas y paneles, y el listado con `PageHeader` + `FilterBar` siempre visible, navegando a la ficha al seleccionar. Verificado con `rm -rf .next && pnpm typecheck && pnpm build`: 17 rutas, `/patients/[id]` dinámica. **Los e2e no se corrieron**: codifican el flujo inline que T75 cambió a propósito, y su reescritura es T77 (afectados: `e2.spec.ts:53-64`, `e3-care.spec.ts:47-71,111-118,129-153`, `e4-billing.spec.ts:122-131`, `e5-trial.spec.ts:52-65,90-91`, `e6-coverage.spec.ts:34-46,60-65`, `e8-emission.spec.ts:51-60`, `e10-settlement.spec.ts:96-103`). T73 sigue sin empezar y es lo siguiente.

- **L90 — T73: el comprador es el cliente (`13f93b0`).** Migración `0027_voucher_buyer_client.sql`: `vouchers.client_id` con backfill desde `patients.client_id`, FK compuesta a `clients (tenant_id, id)` (la 0026 ya tiene el índice único), dos CHECK simétricos —el vínculo existe exactamente cuando existe `patient_id`, igual que la regla del comprador de 0014— índice `vouchers_client_idx` y el guard de 0020 reescrito para congelar también `client_id`. El backfill **sólo** escribe el vínculo: los comprobantes viejos conservan nombre, documento y condición fiscal con los que se emitieron. En el alta, `IssueUseCase` resuelve el cliente del paciente por `ClientRepository.ByID` y el dominio estampa el comprador desde ahí; la regla de moneda pasó del paciente al cliente. La worklist de "sin facturar" devuelve `clientId`/`clientName` por fila y acepta el filtro `clientId`; sigue agrupando por turno y "falta comprobante" no cambió de definición. Decisiones donde el enunciado admitía dos lecturas: el nombre del comprador es `clients.display_name` (no `legal_name`); el cuerpo del comprobante **no** ganó `clientId` —sólo la worklist— para no ampliar el contrato sin necesidad; el paciente sin cliente es imposible en el esquema desde la 0026, así que la negativa vive en el dominio y no como un 404 inalcanzable. **No se corrieron** los tests de `internal/infrastructure/postgres` ni la migración: necesitan `TEST_DATABASE_URL`/`TEST_APP_DATABASE_URL` y esta máquina no tiene base levantada (no hay Docker en el PATH ni nada escuchando en 5432); `voucher_client_migration_test.go` los prueba en CI. Verificado sin base: `go build`, `go vet`, `go test ./internal/domain/... ./internal/application/... ./internal/interfaces/http/` y `sqlc generate` determinista.
- **L91 — Dos cosas que quedan abiertas después de T73.** (1) El Frontend conserva el `schema.d.ts` anterior: el backend sólo **agregó** campos, así que compila, pero la worklist todavía no muestra el cliente hasta regenerar los tipos, y eso exige un API corriendo con base (`pnpm api:types` pega en `127.0.0.1:8080`). (2) La búsqueda de comprobantes (`/billing/subjects`) y los informes siguen leyendo el espejo fiscal y la moneda que quedan en la fila del paciente: el paciente los copia del cliente al crearse (T72), pero **editar el cliente después ya no los propaga**, así que un informe puede valuar con una moneda vieja. Es una tarea propia —o se lee el cliente en esos dos lugares o se deja de espejar en `patients`— y no se tocó acá.

- **L92 — T73 verificado en CI, y el defecto que encontró su propio test.** `main` volvió a verde en `4e2d7c3` (PR #21). La migración `0027` se aplica de punta a punta en la base scratch de CI (`goose: successfully migrated database to version: 27`, con el backfill corriendo) y `TestVoucherClientMigrationRollsBack` queda verde: backfill completo, los dos CHECK, `23503` para cliente de otro consultorio, `23001` para cambiar el vínculo y el down que devuelve la forma de 0020. El test hizo su trabajo antes de salir de acá: la primera versión de la 0027 **fallaba en cualquier base con un comprobante anulado** (`ERROR: a voided voucher is final`, 23001) porque el guard de 0020 rechaza todo update de un anulado y el backfill es un update. Se corrigió deshabilitando el trigger para esa única sentencia y habilitándolo de nuevo antes de recrear la forma congelada; en producción habría reventado el despliegue. Tres fixtures del test nuevo también estaban mal y CI los marcó: el cargo suelto se leía con comprador no nulo cuando su snapshot es NULL, `payerOf` se llamaba anidado dentro de otro scope de tenant (perdía el setting, 42501 en `vouchers`) y el segundo cliente se insertaba fuera de todo scope (42501 en `clients`, que tiene RLS forzado).

- **L93 — T76: facturación en popups (`73c7ffc`).** "Emitir comprobante" abre en el `FormModal` compartido y el detalle en el `Modal`, sin tocar nada de lo que había detrás: el selector de paciente o turno, la propuesta de importe desde el tarifario con el monto editable, la regla de moneda (la del cliente que paga, desde T73), los campos de foto según cobertura, la anulación con su motivo y los permisos de emitir y anular. Cerrar el detalle conserva los filtros activos por el estado en la URL, que no cambió. **Decisión de ubicación**: el panel contextual de vistas que dejó T4 se reemplaza por un control segmentado dentro de la barra de filtros `sticky`; son las mismas vistas, en el lugar que pide S25 ("filtros siempre visibles"), y no se perdió ninguna. Se suma la tarjeta "Sin facturar", que usa los mismos helpers que el badge del rail para que no puedan contar cosas distintas. Detalle menor aceptado: mientras emite, el botón del pie dice "Guardando…" porque es el `FormModal` compartido; antes decía "Emitiendo…". Verificado con `rm -rf .next && pnpm typecheck && pnpm build` en verde y `/facturacion` prerenderizada; los e2e siguen sin correr y T77 reescribe los que codificaban el flujo inline (lista en el reporte del worker: `e4-billing`, `e5-trial`, `e7-figures`, `e8-emission`, `e10-settlement`).

- **L94 — Estado de E8 al cerrar esta sesión.** `main` está en verde (`4e2d7c3`) con T62–T76 y T78/T79 cerradas; T76 vive en la rama `feat/e8-t76-facturacion` (`73c7ffc` + este commit de docs) esperando push y PR. Quedan **dos cosas, y las dos están trabadas por el entorno, no por el código**: (1) la mitad frontend de T73 —regenerar `schema.d.ts` y mostrar el cliente en la worklist— porque `pnpm api:types` necesita un API corriendo contra Postgres en `127.0.0.1:8080`; (2) T77 —reescribir los e2e por fatía y cerrar E8— porque necesita backend, base y navegadores de Playwright. En esta máquina no hay Docker ni PostgreSQL instalados y nada escucha en 5432, así que ninguna de las dos se puede verificar acá. Sigue abierto además el defecto de L91: la búsqueda de comprobantes y los informes leen el espejo fiscal que queda en la fila del paciente, que deja de actualizarse cuando se edita el cliente, así que un informe puede valuar con una moneda vieja. Para retomar: levantar el entorno, correr `rm -rf .next && pnpm typecheck && pnpm build`, regenerar tipos y hacer T77.

- **L95 — T73 frontend y la suite de postgres corrida en esta máquina.** El entorno está levantado: Postgres en `127.0.0.1:5433`, Redis en `6380`, el dev server en `3000` y un API en `8080`. Con esa base se corrió por fin `go test ./internal/infrastructure/postgres/ -count=1` con `TEST_DATABASE_URL`/`TEST_APP_DATABASE_URL`: **verde en 127 s**, así que T73 deja de estar verificado sólo por CI y la migración 0027 se prueba acá también. Para regenerar los tipos se levantó un API desde `main` en el **8081** (`go run ./cmd/api` con `HTTP_ADDR=127.0.0.1:8081`), porque el de 8080 es un binario viejo: su OpenAPI no tiene `/api/v1/clients` ni `clientId`, y sirve todo el frontend nuevo contra un contrato anterior. `schema.d.ts` quedó regenerado desde el 8081 (`0845f56`): aparece `/api/v1/clients`, `clientId`/`clientName` en las filas de "sin facturar" y `client`/`clientId` en el alta de paciente. **No se agregó pantalla**: hoy nadie renderiza las filas de la worklist (sólo el contador de la tarjeta y del rail), así que inventar una lista de sesiones impagas con su cliente es una decisión de producto, no una consecuencia de T73. Verificado: `rm -rf .next && pnpm typecheck && pnpm build` en verde. **T77 queda trabado** en que el API de 8080 es viejo: los e2e corren contra el dev server, que proxea a 8080, y ahí no existen `/api/v1/clients` ni el contrato nuevo; hay que reconstruir el contenedor (`docker compose up -d --build api`) antes de correr Playwright.

- **L96 — T77 cerrado y E8 cerrada, con un defecto real encontrado en el camino (`fb0fc9e`, `b2c4788`).** La corrida base dio **29 de 75** contra el entorno del día: 13 rojas. El `error-context.md` de Playwright mostró la causa antes de tocar un spec — adentro del diálogo decía `alert: Unexpected error` y debajo `No pudimos leer los pacientes · La API respondió 500`. `goose status` lo confirmó: la base de desarrollo estaba en **0022** con 0023–0027 pendientes, o sea cinco migraciones atrás del API reconstruido. Aplicadas, la suite pasó a **38/13**. De esas 13, casi todas eran cascada de los 500 (informes guardados, landing por host, tablas). Quedaron tres clases reales: (1) el rail del celular, donde **Clientes** como cuarta sección empujó **Facturación** a "Más" — decisión del usuario: Facturación se queda visible y los catálogos van juntos en "Más"; (2) la celda del pagador repetía el nombre del paciente (el cliente por defecto se llama igual), lo que volvía ambiguo cualquier `getByRole('cell', {name})` — ahora dice **"Propio"** cuando el cliente es el paciente; (3) el botón que abre el popup de emisión y el que lo confirma compartían etiqueta, y ahora el submit dice **"Emitir el comprobante"**. Reescrita la suite para los popups (T68/T75/T76) con helpers compartidos, sin debilitar ninguna aserción: nada de `.first()`, `force: true` ni timeouts estirados. En el camino aparecieron dos defectos de la suite misma: `e8-users` dejaba a `profesional2` degradado a "Recepción" para siempre y contaminaba a `e3-care` en corridas posteriores (ahora restaura el rol en un `finally`), y el loop de reservas caminaba sólo las horas de mañana, que después de varias corridas queda lleno — `bookFirstFreeHour` sigue a los días siguientes, hasta una semana, y falla diciendo qué buscó si se llena. Y el hallazgo de fondo, **T80**: el popup de turno cargaba `GET /patients?activeOnly&limit=50` **sin buscador**, así que con **124 pacientes activos** en la base demo no se podía reservar para el 51; el listado tenía el mismo tope pero con búsqueda, la agenda no. Se agregó "Buscar paciente" (300 ms, `limit=20`, respuestas viejas descartadas) aplicando la misma regla `canBookWith` a los resultados, y el paciente elegido se guarda en el componente para que borrar la búsqueda no muestre un select vacío que igual reserva para alguien invisible. **Estado final: 75 de 75, dos corridas seguidas, la segunda sobre los datos que dejó la primera** (verificado por el padre), `pnpm typecheck` y `pnpm build` en verde.

- **L97 — T81: el espejo fiscal deja de ser fuente (`db76810`).** La deuda anotada en L91 quedó cerrada. Desde T72 los datos fiscales y la moneda son del cliente, pero al crear el paciente se copiaban a su fila y **nadie volvía a actualizarlos**; cinco lecturas respondían con lo congelado en el alta: `SearchBillingSubjects` (el buscador del popup de emisión mostraba la condición fiscal vieja y matcheaba el CUIT retirado), `GetPatientBilling` (el importe propuesto en la emisión), `ReportPendingSessions` (valuaba cada sesión atendida sin comprobante en la moneda del día del alta), `ListSettlableSessions` —que **no estaba en la lista original y apareció en la revisión**— y `GetBillingSubject`, que además seleccionaba cinco columnas que nadie lee desde que T73 estampa el comprador desde el cliente. Las cinco joinean `clients` por `patients.client_id` y **sin fallback** al espejo: el fallback silencioso es cómo el valor viejo sobrevivía. Los joins son internos y la 0026 garantiza `client_id NOT NULL` con FK compuesta, así que no se pierde ninguna fila. Sin cambio visible en el contrato: el paciente y el cliente guardan `tax_id` y su tipo por separado, así que el string único que expone el API se mapea igual, pero con valores vivos. Test nuevo `TestBillingReadsFollowTheClient`: edita condición fiscal, CUIT y moneda del cliente y verifica que el buscador, las condiciones de facturación y el informe respondan con los nuevos, y que el CUIT retirado ya no matchee; corrido contra un árbol extraído del commit anterior, **falla** (RED observado). Verificado: `go build`, `go vet`, `sqlc generate` dos veces determinista, suites de dominio/aplicación/http y la suite de postgres contra la base local (76 s). Queda como deuda menor el espejo en sí: las columnas siguen en `patients` y se siguen escribiendo en el alta, pero ya nada las lee por facturación; borrarlas es una migración aparte.

- **L98 — T82: la suite entra al pipeline (`18579d0`).** Hasta acá los e2e sólo corrían a mano, y esta misma sesión lo mostró: arrancó con 13 rojos, casi todos por una base cinco migraciones atrás. El job `e2e` levanta lo que la suite necesita y nada más: Postgres y Redis como servicios, el rol de aplicación creado **antes** de las migraciones que le otorgan privilegios (0003), el esquema migrado como dueño, las prácticas sembradas con el **mismo script** que corren los desarrolladores, `demo.localhost` en `/etc/hosts`, el API compilado del árbol y la web en modo dev —el servidor contra el que la suite corrió siempre, para no introducir una segunda forma de servirla sin probar—. La contraseña del seed se **mintea por corrida** con `openssl rand` en vez de ser un secreto configurado: protege una base que muere con el job, y Playwright lee el mismo valor como `E2E_PASSWORD`. Para eso `scripts/local-seed.ps1` pasó a ser portable: conexión y cliente `psql` son parámetros, el binario incluido sigue siendo el default en Windows cuando existe, y la redirección de `TEMP` —que sólo Windows necesita— se saltea fuera de él; el flujo local no cambia. Se agregó `workflow_dispatch` para poder repetir el job tras arreglar el entorno sin inventar un commit. **Sin verificar todavía**: un job de GitHub Actions no se puede correr localmente, así que la primera corrida real es la que valida el YAML; lo verificado acá es que el seed sigue parseando y que sus parámetros nuevos no tocan el camino por defecto.

- **L99 — T82 verificado en CI.** El job entró a `main` en `789143d` (PR #25) y corrió **verde en el primer intento**, dos veces antes del merge: el run de `pull_request` (`45882240879`) y el de `workflow_dispatch` (`45882276342`), los dos sobre `e6cabc7`. El job `E2E (Playwright)` tardó **3 m 45 s** con todos sus pasos en verde, incluidos los tres que estaban en duda: `Install goose` con `@latest`, `Seed the practices` con el script portable sobre Linux y `Start the API` con la espera activa. La suite completa corre en el pipeline, así que desde ahora un rojo se ve en el PR y no tres sesiones después. Queda pendiente de decisión fijar la versión de `goose` en el workflow: hoy va con `@latest`, igual que `bootstrap.ps1`, y eso es una dependencia sin pinear en un job que ya demostró ser la red de seguridad de la suite.

- **L100 — T83 y T84: el pipeline se pinea y el listado pagina (`f13e509`, `6241a4c`).** `goose` pasó de `@latest` a `v3.30.0` y `sqlc` a `v1.31.1`, en el workflow **y** en `bootstrap.ps1`: eran dos formas de que CI y la máquina del desarrollador generaran con versiones distintas, que es justo la deriva que el chequeo de "generated queries are stale" existe para atrapar. Y el listado de pacientes pagina: el API no devuelve total, así que **una página llena es la única señal honesta** de que puede haber otra — el paginador dice el rango que muestra ("Mostrando del 1 al 50"), avanza sólo con la página llena y retrocede sólo si no está en la primera; cambiar la búsqueda o el filtro de estado vuelve a la primera, porque otro filtro describe otra lista. El pie de la tabla decía "N pacientes", que con paginación se leía como el total del consultorio: ahora dice "en esta página". Verificado con la suite completa: **75/75**.
- **L101 — T85: el espejo fiscal se borra (`a796819`, con OK explícito del dueño).** La migración `0028` elimina `tax_id`, `tax_id_kind`, `fiscal_condition`, `fiscal_address` y `billing_currency` de `patients` junto con los constraints que les pertenecían (`patients_tax_id_complete`, `patients_fiscal_condition_country`, `patients_tax_id_kind_fk`, `patients_fiscal_condition_fk`, `patients_billing_currency_known`). El Down repone la forma y **dice sin vueltas que los datos no se recuperan**: se elimina una copia que nadie leía. Se va también el camino de escritura: `applyBillingFromClient` y su llamada, las cinco columnas en `CreatePatient`/`UpdatePatient`, los mapeos del repositorio y los campos de dominio que sólo existían para espejar —arrastrando la validación doble que imponían—; crear un paciente sigue creando su cliente y los datos fiscales siguen cayendo ahí. `SelfDraftFromPatient`, muerto desde T72 y último lector del espejo, también se fue. El barrido sobre `Backend/` no encontró ninguna lectura restante sobre `patients`: cada hit era la fila del cliente (correcto desde T81), una consulta de catálogo, historia de migraciones o un fixture que dejó de escribir las columnas. **El contrato HTTP no cambia** y el Frontend no se tocó: `PatientBody` dejó de exponer esos campos en T72. `TestPatientFiscalMirrorMigration` pinea la migración y **falla contra el árbol anterior** (`goose version = 27, want 28`, RED observado). Verificado: `go build`, `go vet`, `sqlc generate` dos veces determinista, suites de dominio/aplicación/http y la suite de postgres contra la base local (102 s, aplicando 0028 en bases scratch). **La base de desarrollo queda en 27 a propósito** hasta que esto se mergee: aplicar 0028 con el API todavía compilado del árbol anterior rompería el alta de pacientes, que sigue escribiendo las columnas borradas.

- **L102 — T86: los cabos sueltos, cerrados (`7dffacb`).** Tres cosas chicas que quedaron anotadas y no merecían sesión propia. (1) `FormModal` acepta `busyLabel`: emitir un comprobante decía "Guardando…" mientras trabajaba, que describe otra operación; el popup de emisión dice **"Emitiendo…"** y el default sigue siendo "Guardando…" para los formularios que guardan. (2) `PatientLoadError` pasó a un módulo propio: vivía en `patient-detail.tsx` porque cuando se escribió el detalle era la única pantalla que podía fallar, pero desde T75 el listado y la ficha son páginas separadas y las dos lo importan; `patient-detail` ya no arrastra un componente que no le pertenece ni el `Notice` que sólo usaba para él. (3) El README documenta el pipeline: qué prueba cada uno de los tres jobs, qué levanta el job `e2e`, por qué la contraseña del seed se mintea por corrida en vez de configurarse como secreto, y `gh workflow run CI` para repetirlo sin pushear. Verificado con `pnpm typecheck`, `pnpm build` (19 rutas) y la **suite completa: 75/75**, contra un API compilado de este árbol y una base en la migración 28.

- **L103 — Arranca v1 por observabilidad, y las decisiones fiscales de ARCA quedan tomadas (`0f2ab28`).** El dueño eligió el orden y los dos puntos de producto que ARCA necesitaba: **observabilidad primero** y, para cuando llegue la facturación electrónica, **Factura C (monotributo) primero** y **los comprobantes internos ya emitidos quedan internos para siempre** — conservan número y snapshot, y sólo lo que se emita desde v1 sale electrónico. Esas dos definiciones quedan acá para no volver a preguntarlas. La primera fatia de observabilidad destapó que el servicio ya correlacionaba requests (`middleware.RequestID` + `requestLogger` con `request_id`, estado y duración, JSON fuera de desarrollo, `/healthz` y `/readyz` separados): lo que faltaba era **medir**. Se agregó `internal/platform/metrics`, una exposición Prometheus escrita a mano y sin dependencias nuevas —requests por método, patrón de ruta y estado, suma y cuenta de duración por ruta, gauge de in-flight— y un middleware que etiqueta por el **patrón del router**, nunca por el path crudo: cuatro ids de paciente colapsan en una serie, que es también lo que evita que la exposición crezca con los consultorios. `/metrics` vive en un listener propio según `METRICS_ADDR`, y **vacío —el default— significa que no hay listener**: un SaaS multi-tenant no sirve sus interiores en el puerto público, y el README lo documenta junto al resto de las variables. El worker expone gauges de cola (pending, active, retry, failed por cola) leídos del inspector de asynq en el scrape con timeout corto; una cola que todavía no existe se lee como vacía y una falla real **omite la muestra** y suma un contador de errores, porque un gauge omitido no se puede confundir con una cola ociosa mientras que un cero sí. Verificado: `go build`, `go vet`, suites de dominio/aplicación/http y los tests del paquete nuevo; en vivo, seis requests producen tres series (los cuatro paths de paciente en una), `/metrics` responde 404 en el puerto público y el worker renderiza sus colas.

- **L104 — T88: el log dice de quién era la request (`6073cb8`).** La línea de cierre del request respondía *qué* pasó pero no *a quién*: investigar un incidente obligaba a correlacionar un `request_id` con otro log que mencionara un consultorio, y una request rechazada antes de llegar a un handler quedaba anónima del todo. El obstáculo es el límite de contexto: las middlewares de auth derivan un contexto nuevo para los handlers, así que el logger externo no puede leer lo que dejan ahí cuando vuelve. La solución es un **holder por request** creado por el logger y llevado en el contexto: el embudo de auth y el guard de trial escriben la identidad que establecen, y el logger lee la misma estructura al terminar. Ahora la línea lleva `tenant_id` y `user_id` junto a `request_id`, método, path, estado, bytes y duración; el resto de la forma no cambió. Una request pública **no registra identidad: las claves están ausentes y no vacías**, para que un consultorio faltante no se pueda leer como uno llamado "". El guard de trial registra **antes** de sus ramas 403 y 503, que es exactamente el caso donde empieza un incidente: una escritura rechazada cuyo dueño hoy no podemos nombrar. Sólo identificadores: ni token, ni email, ni body. Verificado: `go build`, `go vet`, suites de dominio/aplicación/http/platform y los tests nuevos (una request autenticada nombra su consultorio y su usuario, una ruta pública no nombra ninguno, y dos consultorios no ven los valores del otro); en vivo con `APP_ENV=production`, la línea JSON conserva los seis campos de siempre y no agrega identidad en `/healthz`.

- **L105 — Estado al cerrar la sesión del 26/11.** Todo el plan E0–E8 está cerrado (T1–T86) y v1 arrancó por observabilidad con dos fatias: **T87** (`0f2ab28`, medición con `/metrics` en listener propio y gauges de cola) y **T88** (`6073cb8`, `tenant_id`/`user_id` en el log de request). La rama `feat/v1-observabilidad` lleva esos dos commits más la documentación, y **queda sin pushear**: el guard de entrega de RDD sigue sin poder correr su preflight nativo en esta máquina, así que el push y el PR los hace el dueño desde su terminal. Decisiones de producto tomadas para cuando llegue ARCA, y anotadas acá para no volver a preguntarlas: **Factura C (monotributo) primero** y **los comprobantes internos ya emitidos quedan internos para siempre**. Lo que sigue, en orden: el **documento de diseño de ARCA** (no necesita infraestructura y es lo único que bloquea la fase grande) y, cuando exista un entorno donde alertar, las **alertas y el panel** sobre las métricas que ya se exponen. Para retomar: `git log --oneline origin/main..HEAD` en la rama, `mem_search` con `aveniq v1 observabilidad`, y la base de desarrollo en la migración **28** con el stack nativo de `.local/` (puertos 5433, 6380, 8080) — no hay Docker en esta máquina.

- **L106 — v1: documento de diseño de ARCA (`odd/tasks/v1-facturacion-electronica.md`).** Antes de escribir código se escribió el diseño, con las dos decisiones que el dueño ya había tomado (Factura C primero; los internos existentes quedan internos) como S1 y S2. El hallazgo que ordena todo lo demás: **`tenants` no tiene ninguna columna fiscal** — ni CUIT, ni punto de venta, ni condición frente al IVA —, así que el emisor no existe y sin él no hay certificado, y sin certificado no hay cliente de ARCA. El documento separa lo que el código ya tiene (snapshot del comprador inmutable, numeración sin huecos, datos fiscales en `clients`, auditoría append-only, RLS) de lo que falta, y deja **seis decisiones abiertas** que no son técnicas: tipo de comprobante por consultorio, qué pasa con EUR/USD, contingencia (bloquear o emitir y regularizar), si las anulaciones se convierten en notas de crédito, quién maneja los certificados, y si la numeración interna sobrevive a la del punto de venta. Los detalles del protocolo de ARCA quedan explícitamente como "a verificar contra la documentación oficial antes de escribir el cliente": no se transcriben de memoria.

- **L107 — Tres decisiones fiscales cerradas y las ramas ordenadas (27/11).** El dueño cerró tres de las seis decisiones abiertas en L106: tipo de comprobante `No lo sé todavía` — se modela como **configuración por consultorio** con `C` inicial y A/B no se construye hasta que alguien confirme que hace falta —, moneda `Restringir la emisión electrónica a ARS` (S7: un cliente en EUR/USD no recibe comprobante electrónico, el interno sigue aceptando cualquier moneda) y contingencia `Emitir en contingencia` (S6: el comprobante distingue autorizado de emitido en contingencia, y la regularización es trabajo pendiente con reintento, con numeración reclamable después contra el punto de venta). Siguen abiertas cuatro: si algún consultorio es responsable inscripto (confirmación con quien factura), las notas de crédito de las anulaciones, quién maneja los certificados y si la numeración interna sobrevive a la del punto de venta. Orden que pidió el dueño antes de escribir código: `Ordenar las ramas antes que nada` — el documento de diseño y estas decisiones viajan en `docs/v1-arca`, la rama `chore/engram-binding` se rehace sobre `main` para que su único commit no arrastre el documento, y `main` local se sincroniza. **Siguiente: T1** (datos fiscales del emisor), que no depende de ninguna de las cuatro decisiones abiertas.

- **L108 — v1 T1: el consultorio ya puede decir quién factura (`ec4ca45`, `c8dae6e`, `34e17f1`, `01f843b`).** Sin datos fiscales del emisor no hay comprobante electrónico posible, y `tenants` no tenía ni una columna: el emisor no existía. La migración `0029` agrega `cuit`, `punto_venta`, `fiscal_condition` e `inicio_actividades` con las restricciones que el organismo ya impone —once dígitos con dígito verificador, punto de venta en rango, condición contra el catálogo— más una que no es del organismo y es la que evita el estado peor: **todo o nada**, porque un consultorio con dos datos de cuatro no puede emitir y sí puede creer que sí. Sin valores el consultorio queda exactamente como estaba, sólo comprobantes internos; no hay backfill que inventar. El dominio `tenant.Fiscal` normaliza (espacios, separadores) y decide qué es una identidad completa; el almacenamiento guarda el bloque con su rastro en `audit_log`; el HTTP expone `GET` y `PUT /api/v1/practice/fiscal` detrás de `tenant:settings` y del guard de trial, y un consultorio no ve los datos de otro. La pantalla suma la sección al lado de la landing en la misma pantalla de configuración: las dos son datos del consultorio y piden el mismo permiso. Un bloque vacío es un **estado y no un error** (el formulario se muestra vacío, no detrás de una falla), y borrar el bloque pide confirmación explícita para que un formulario en blanco no saque al consultorio de la emisión electrónica por accidente. La especificación de Playwright encontró un defecto real que la revisión a ojo no: al guardar, los campos conservaban el borrador enviado, así que **borrar la identidad decía "sólo comprobantes internos" mientras el CUIT viejo seguía en pantalla**; ahora los campos toman la respuesta del servidor, que es lo que el consultorio tiene. De paso `b71b615` arregla el test de la migración `0028`, que corría todas las migraciones disponibles y se ponía rojo la próxima vez que alguien agregara una columna en cualquier tabla: ahora se congela en la versión que prueba. Verificado: `go build`, `go vet`, suites de dominio/postgres/http, `pnpm typecheck`, y las dos especificaciones de e2e que tocan la pantalla (fiscal y editor de landing) contra una API compilada de este árbol sobre una base en la migración 29 sembrada; la suite completa corre en CI con el PR. La rama `feat/v1-t1-emisor-fiscal` lleva los cuatro commits más la documentación y **queda sin pushear**: el push y el PR los hace el dueño. La base de desarrollo quedó en la migración **29**. **Siguiente: T2** (certificado y clave por consultorio, cifrado en reposo y sin servirse por HTTP), que es lo primero que necesita un secreto de verdad; las cuatro decisiones de L107 siguen abiertas y no lo bloquean.
