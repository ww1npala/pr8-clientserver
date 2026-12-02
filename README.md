# Практична робота № 8

## Асинхронна обробка черг та роздача потокового медіа HLS

**Виконав:** Тарновський Артур  
**Група:** КН-41

### 1. Мета роботи

Опанувати принципи побудови асинхронних клієнт-серверних архітектур на основі брокера повідомлень RabbitMQ за протоколом AMQP 0-9-1. Навчитися реалізовувати Producer та Worker, організовувати пул горутин, використовувати ручне підтвердження повідомлень (`Ack`/`Nack`) і механізм QoS Prefetch. Ознайомитися з генерацією потокового відео у форматі HLS за допомогою FFmpeg та його роздачею через HTTP-сервер.

### 2. Використані технології

- **Go** — реалізація Producer, Worker та HTTP-сервера.
- **RabbitMQ** — брокер повідомлень.
- **AMQP 0-9-1** — протокол обміну повідомленнями (`github.com/rabbitmq/amqp091-go`).
- **Docker Compose** — розгортання RabbitMQ.
- **FFmpeg** — генерація HLS-потоку.
- **HLS** — формат потокового відео (`.m3u8`, `.ts`).
- **HTTP** — роздача плейлиста та відеосегментів.

### 3. Структура проєкту

```text
pr8-go-rabbitmq-hls-media-pipeline/
├── cmd/
│   ├── producer/
│   │   └── main.go
│   ├── worker/
│   │   └── main.go
│   └── server/
│       └── main.go
├── model/
│   └── video_task.go
├── hls/
│   ├── playlist.m3u8
│   ├── segment_000.ts
│   └── ...
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

### 4. Реалізація роботи

**Producer**

Producer підключається до RabbitMQ, оголошує стійку чергу `video_tasks` та формує завдання `VideoTask` на обробку відео. Кожне завдання містить унікальний UUID, назву файлу, роздільну здатність і час створення. Дані серіалізуються у JSON та надсилаються до черги з постійним режимом доставки (`amqp.Persistent`).

**Worker**

Worker отримує повідомлення з RabbitMQ (`autoAck = false`) та обробляє їх за допомогою пулу з трьох горутин. Для контролю навантаження використовується QoS Prefetch зі значенням `3`. Підтвердження успішної обробки виконується вручну через `Ack`, а для некоректних повідомлень використовується `Nack`. Також реалізовано коректне завершення роботи Worker Pool (`Graceful Shutdown`) через `sync.WaitGroup` після отримання сигналу зупинки.

**HLS-генерація**

За допомогою FFmpeg у Docker створено тестове відео тривалістю 15 секунд (кодек відео H.264, аудіо AAC), розбите на транспортні сегменти `.ts` і плейлист `playlist.m3u8`.

**HTTP-сервер**

Реалізовано HTTP-сервер на порту `8080` для роздачі HLS-файлів із каталогу `hls/`. Налаштовано коректні MIME-типи (`application/vnd.apple.mpegurl` для `.m3u8` із `Cache-Control: no-cache` та `video/MP2T` для `.ts` із `Cache-Control: max-age=3600`), підтримку CORS і методів `GET`, `HEAD` та `OPTIONS`.

### 5. Запуск проєкту

Запуск RabbitMQ:

```powershell
docker compose up -d
```

Встановлення залежностей:

```powershell
go mod tidy
```

Запуск Producer:

```powershell
go run ./cmd/producer
```

Запуск Worker:

```powershell
go run ./cmd/worker
```

Генерація HLS через Docker:

```powershell
docker run --rm -v "${PWD}/hls:/out" jrottenberg/ffmpeg -f lavfi -i "testsrc=duration=15:size=640x360:rate=25" -f lavfi -i "sine=frequency=1000:duration=15" -c:v libx264 -pix_fmt yuv420p -c:a aac -f hls -hls_time 3 -hls_list_size 0 -hls_segment_filename "/out/segment_%03d.ts" "/out/playlist.m3u8"
```

Запуск HTTP-сервера:

```powershell
go run ./cmd/server
```

Перевірка доступності плейлиста та відеосегмента:

```powershell
curl.exe -I http://localhost:8080/hls/playlist.m3u8
curl.exe -I http://localhost:8080/hls/segment_000.ts
```

### 6. Результати виконання та скриншоти

У ході виконання практичної роботи було реалізовано асинхронну обробку завдань через RabbitMQ та HTTP-роздачу потокового відео HLS.

Запущений RabbitMQ у Docker та вебпанель керування (`http://localhost:15672`).

![alt text](image-6.png)

Успішне надсилання завдань компонентом Producer.

![alt text](image-1.png)

Отримання та обробка завдань пулом горутин Worker.

![alt text](image-2.png)

Вміст каталогу `hls` із плейлистом та сегментами.

![alt text](image-3.png)

Перевірка HTTP-відповіді для `playlist.m3u8`.

![alt text](image-4.png)

Перевірка HTTP-відповіді для `segment_000.ts`.

![alt text](image-5.png)

### Висновок:

Під час виконання практичної роботи було реалізовано асинхронну систему обробки завдань на основі RabbitMQ та мови Go з пулом воркерів, QoS Prefetch і ручним підтвердженням `Ack`/`Nack`, а також налаштовано генерацію та HTTP-роздачу потокового медіа у форматі HLS з коректними MIME-типами та заголовками кешування й CORS.