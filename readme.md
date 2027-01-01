# Дополнительные проверки Doctor

В репозитории есть 14 готовых WASM, исходники и тесты. Новые источники данных доступны в [Doctor](https://github.com/Hecatoncheir/doctor) с поддержкой `workstation-v1`. Doctor v0.2.0 может загрузить набор и запустить проверку резерва. Остальные модули этой версии сообщат, что нужно обновить Doctor.

```sh
doctor install https://github.com/Hecatoncheir/doctor-checks.git
doctor check @development
doctor check @gaming
doctor check @ai
```

Doctor показывает список модулей до установки. Для одной проверки скопируйте нужный файл из `checks/` в одноимённый пользовательский каталог Doctor. Не дублируйте уже установленные ID. В меню настроек можно выбрать профиль. Для CLI используйте точный ID, для MCP передайте его в `doctor_check.target`.

## Проверки

| ID | Данные |
| --- | --- |
| dev.build-reserve | Для демонстрационного проекта требуется 20 ГиБ на системном томе и 4 ГиБ доступной памяти. Linux, macOS и Windows |
| dev.toolchains | Git, Git LFS, Go и его каталоги, Node.js, npm, pnpm, yarn, Python, pip, активная venv, pyenv, uv, Rust, Cargo, GCC, Clang, CMake и Ninja |
| dev.git-lfs | Готовность Git и расширения Git LFS. Манифест содержит обе зависимости |
| dev.mobile | Android SDK, NDK, образы, ADB, AVD, Flutter, Java, Gradle и Maven |
| dev.containers | Docker и Podman через локальные Unix-сокеты, числа контейнеров, образов, томов и кеш сборки. Недоступный сокет не означает пустое хранилище |
| dev.caches | Объём стандартных кешей Go, pip, npm, Gradle, Cargo и Maven |
| gaming.steam | Библиотеки Steam, игры, Proton, префиксы Wine. Версия без явной привязки в конфигурации может использоваться по умолчанию |
| gaming.runtime | GameMode, MangoHud, Gamescope, Lutris, Heroic, контроллеры js, DXVK, VKD3D и загрузчики Vulkan |
| gaming.vulkan | Устройства Vulkan и загрузчики 32/64 бит. Для запроса устройств нужен vulkaninfo из vulkan-tools |
| gaming.shaders | Размер кешей шейдеров Steam, Mesa и NVIDIA |
| ai.compute | Версия CUDA Toolkit, минимальное семейство драйвера NVIDIA, VRAM, GPU из rocminfo. Соответствие минимуму не гарантирует работу конкретной модели |
| ai.ollama | Установленные и активные модели, VRAM и доступность локальных серверов. Нужен сетевой доступ в настройках |
| ai.models | Суммарный размер файлов Hugging Face, PyTorch, Ollama и llama.cpp в стандартных пользовательских каталогах |
| ai.duplicates | Повторяющиеся файлы моделей размером от 1 МиБ. Повторные жёсткие ссылки считаются один раз |

Кроме dev.build-reserve, модули предназначены для Linux. Сводные проверки перечисляют обнаруженные и отсутствующие компоненты. Необязательные программы не блокируют весь профиль. Для обязательных зависимостей доступны рекомендации установки.

Долгие проверки запускаются только по точному ID. Для поиска копий хост сравнивает SHA-256 файлов одного размера, ограничивает объём чтения 64 ГиБ и не удаляет файлы. Неполные данные помечаются явно.

```sh
doctor check dev.caches
doctor check gaming.shaders
doctor check ai.models
doctor check ai.duplicates
doctor clean dev go pip --dry-run
doctor clean shaders steam mesa --dry-run
```

Очистка выполняется самим Doctor после отдельного подтверждения. Допускаются только выбранные типы кеша старше 30 дней. Сохранения, префиксы, игры, проекты и модели в план не входят.

Минимумы драйверов взяты из [таблицы NVIDIA](https://docs.nvidia.com/deploy/cuda-compatibility/minor-version-compatibility.html). Для Ollama проверяются только [список моделей](https://docs.ollama.com/api/tags) и [активные модели](https://docs.ollama.com/api/ps) на 127.0.0.1:11434. Для совместимых серверов доступен запрос /v1/models на портах 8080 и 1234. Имена моделей и содержимое файлов в WASM не передаются.

## Разработка

Нужны Make и Go с поддержкой WASI. Проверки используют [Go SDK v0.2.0](https://github.com/Hecatoncheir/doctor/tree/sdk/v0.2.0/sdk) и протокол WASI v1. Каждая цель Makefile задаёт ID одной проверки. Общий код и словарь входят в её WASM.

```sh
make test build
DOCTOR_CHECKS="$PWD/checks" doctor check dev.build-reserve --json
```

При изменении проверки обновите её версию, тесты и соответствующий WASM.
