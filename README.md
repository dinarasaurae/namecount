# namecount

Консольная утилита на Go для подсчета имен в текстовом файле с тремя режимами обработки: in-memory, через временные файлы на диске и через key-value хранилище Pebble.


Формат вывода:

```text
Имя:количество
```

### Быстрый запуск

Создать пример файла:

```bash
cat > names.txt <<'EOF'
Алёна
Миша
Алёна
Дима
Алёна
EOF
```
Запустить без сборки бинаря:

```bash
go run ./cmd/namecount names.txt
```

По умолчанию сначала идут самые частые имена, а при одинаковой частоте имена сортируются по алфавиту.

## Сборка

```bash
go build ./cmd/namecount
```

Запуск собранного бинарника:

```bash
./namecount names.txt
```

Посмотреть справку:

```bash
./namecount -help
```

## Основные команды

Сортировка по частоте:

```bash
./namecount -sort=freq names.txt
```

Сортировка по имени:

```bash
./namecount -sort=name names.txt
```

Без гарантированного порядка вывода:

```bash
./namecount -sort=none names.txt
```

Результат можно записать в файл обычным redirect:

```bash
./namecount names.txt > result.txt
```

## Backends

Утилита поддерживает три режима.

`memory`:

```bash
./namecount -backend=memory names.txt
```

Это режим по умолчанию. Он читает файл потоком, считает имена в мапу и затем сортирует результат. Подходит для обычного случая, когда количество уникальных имен помещается в оперативку.

Дополнительные параметры:

```bash
./namecount -backend=memory -workers=4 -batch-size=8192 names.txt
```

`external`:

```bash
./namecount -backend=external -chunk-unique=100000 -temp-dir=/tmp names.txt
```

Этот режим нужен для очень большого количества уникальных имен. Он считает данные кусками, записывает отсортированные временные чанки на диск и затем сливает их. RAM ограничивается размером чанков, но нужен свободный диск.

`pebble`:

```bash
./namecount -backend=pebble -chunk-unique=100000 names.txt
```

Этот режим использует embedded KV-store Pebble. Полезен, если нужна disk-backed обработка или сохранение состояния в отдельной директории, как раз для гигантских файлов

Сохранить Pebble DB после завершения:

```bash
./namecount -backend=pebble -db-path=counts.pebble names.txt
```

Если `-db-path` не указан, временная Pebble DB удаляется после завершения.

## Флаги

```text
-sort=freq|name|none
    Порядок вывода. По умолчанию freq.

-backend=memory|external|pebble
    Способ подсчета. По умолчанию memory.

-workers=N
    Количество worker goroutines для memory backend. По умолчанию 1.

-batch-size=N
    Размер batch строк для memory backend. По умолчанию 8192.

-chunk-unique=N
    Максимальное количество уникальных имен в одном external chunk или Pebble flush.

-sort-chunk-size=N
    Максимальное количество entries в одном временном chunk при сортировке вывода.

-temp-dir=PATH
    Директория для временных файлов external backend, сортировки вывода и временной Pebble DB.

-db-path=PATH
    Директория Pebble DB для pebble backend.
```
## Проверка корректности

```bash
go test ./...
```
Для проверки корректности лучше использовать небольшой файл и маленькие значения chunk. Так мы проверяем chunk/merge-логику, но не создаем миллионы временных файлов.

```bash
awk 'BEGIN {
  names[0]="Александр"; names[1]="Мария"; names[2]="Анна"; names[3]="Дмитрий"; names[4]="Сергей";
  names[5]="Ольга"; names[6]="Елена"; names[7]="Алексей"; names[8]="Ирина"; names[9]="Михаил";
  for (i = 0; i < 1000; i++) print names[i % 10]
}' > sample.txt
```

Сравнить результат memory и external:

```bash
./namecount -backend=memory sample.txt > /tmp/namecount-memory.txt
./namecount -backend=external -chunk-unique=3 -sort-chunk-size=3 sample.txt > /tmp/namecount-external.txt
diff -u /tmp/namecount-memory.txt /tmp/namecount-external.txt
```

Сравнить результат memory и pebble:

```bash
./namecount -backend=pebble -chunk-unique=3 sample.txt > /tmp/namecount-pebble.txt
diff -u /tmp/namecount-memory.txt /tmp/namecount-pebble.txt
```

Если `diff` ничего не вывел, результаты совпадают.

## Проверка скорости

Сначала собрать бинарник:

```bash
go build -trimpath -o namecount ./cmd/namecount
```

Сгенерировать файл побольше:

```bash
awk 'BEGIN {
  names[0]="Александр"; names[1]="Мария"; names[2]="Анна"; names[3]="Дмитрий"; names[4]="Сергей";
  names[5]="Ольга"; names[6]="Елена"; names[7]="Алексей"; names[8]="Ирина"; names[9]="Михаил";
  for (i = 0; i < 5000000; i++) print names[i % 10]
}' > repeated.txt
```

Через стандартный `time` на macOS:

```bash
/usr/bin/time -l ./namecount -backend=memory -sort=none repeated.txt > /tmp/out.txt
/usr/bin/time -l ./namecount -backend=external -chunk-unique=100000 -sort=none repeated.txt > /tmp/out.txt
/usr/bin/time -l ./namecount -backend=pebble -chunk-unique=100000 -sort=none repeated.txt > /tmp/out.txt
```

На Linux:

```bash
/usr/bin/time -v ./namecount -backend=memory -sort=none repeated.txt > /tmp/out.txt
```
Более красиво через hyperfine:

```bash
hyperfine --warmup 1 \
  './namecount -backend=memory -sort=none repeated.txt > /tmp/out.txt' \
  './namecount -backend=external -chunk-unique=100000 -sort=none repeated.txt > /tmp/out.txt' \
  './namecount -backend=pebble -chunk-unique=100000 -sort=none repeated.txt > /tmp/out.txt'
```

Для файла с небольшим количеством уникальных имен: `memory`, потому что map в RAM дешевле, чем временные файлы или KV-store офк

## Проверка на больших данных
Тут 2 кейса:

1) Если строк очень много, но уникальных имен мало, `memory` backend обычно справится: в памяти лежат только уникальные имена и счетчики.

2) Если уникальных имен очень много, `memory` backend может упереться в RAM, потому что map должен хранить все уникальные ключи. Для этого нужен `external` backend: он ограничивает количество уникальных имен в памяти через `-chunk-unique` и переносит промежуточные данные на диск.

Сгенерировать файл с большим количеством строк и большим количеством уникальных имен, но не полностью уникальный.

В этом примере будет 10 млн строк и примерно 2 млн уникальных имен:

```text
100 000 hot-имен повторяются часто
1 900 000 cold-имен встречаются редко
```

```bash
awk 'BEGIN {
  rows = 10000000
  hot_unique = 100000
  cold_unique = 1900000
  hot = 0
  cold = 0

  for (i = 0; i < rows; i++) {
    if (i % 10 < 8) {
      id = (hot * 1009 + 17) % hot_unique
      hot++
    } else {
      id = hot_unique + ((cold * 1000003 + 97) % cold_unique)
      cold++
    }

    printf "name-%07d\n", id
  }
}' > huge-10m-mixed.txt
```

Размер файла около 130-150 MB, но память для `map[string]uint64` будет заметно больше размера файла из-за строк и оверхедов.

Проверка без искусственного ограничения памяти:

```bash
/usr/bin/time -l ./namecount -backend=memory -sort=none huge-10m-mixed.txt > /tmp/out-memory.txt
/usr/bin/time -l ./namecount -backend=external -chunk-unique=100000 -sort=none -temp-dir=/tmp huge-10m-mixed.txt > /tmp/out-external.txt
```

На моем Macbook Pro M4 Pro 24 + 512 GB все варианты завершились успешно, но это не доказывает, что in-memory подходит для всех больших файлов, и чтобы честно показать сценарий, где первый подход не справляется, а external aggregation работает, лучше запускать под лимитом памяти в том же докере


```bash
docker run --rm -v "$PWD":/app -w /app golang:1.26 sh -lc 'go build -trimpath -o namecount-linux ./cmd/namecount'
```

Запустить memory backend с лимитом 512 MB:

```bash
docker run --rm -m 512m -v "$PWD":/app -w /app debian:stable-slim sh -lc './namecount-linux -backend=memory -sort=none huge-10m-mixed.txt > /tmp/out.txt'
```

Ожидаемый результат: процесс завершиается с OOM, `signal: killed` или exit code 137, что как раз показывает ограничение RAM-based подхода: все уникальные имена должны поместиться в мапу

Запустить external backend с тем же лимитом памяти:

```bash
docker run --rm -m 512m -v "$PWD":/app -w /app debian:stable-slim sh -lc 'mkdir -p /tmp/namecount && ./namecount-linux -backend=external -chunk-unique=100000 -sort=none -temp-dir=/tmp/namecount huge-10m-mixed.txt > /tmp/out.txt'
```

результат: external backend должен завершиться, если хватает диска под временные чанки и output. Он работает, потому что держит в RAM только чанк до `-chunk-unique`, а остальное переносит на диск.

```bash
-chunk-unique=50000
```

## TL;DR
1) `memory` покрывает RAM-based подходы:

```text
stream + map
stream + worker pool + local maps
```

Они быстрые (хоть и не blazingly, потому что не на Rust), но требуют, чтобы все уникальные имена поместились в RAM.

2) `external` backend грубо говоря:

```text
read chunk -> count in map -> write sorted chunk -> merge chunks
```

Он нужен, когда уникальных имен слишком много для оперативки

3) `pebble` - embedded KV. По сути disk-backed storage, даст надежность и возможность развивать инкрементальный режим как паз для больших данных

Сгенеренные файлы и бинарники уже перечислены в `.gitignore`
