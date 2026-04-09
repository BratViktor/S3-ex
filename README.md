# S3-ex
🚀 S3 Image Processor — итог выполнения задания

📌 Задача

Разработать сервис на Go для работы с S3-совместимым хранилищем (MinIO), который:

запускает HTTP‑сервер,
сжимает изображения из локальной папки,
загружает их в S3,
позволяет перемещать объекты внутри бакета,
предоставляет UI для проверки.

⚙️ Функционал


Метод	Описание
POST /api/upload	Читает все .jpg/.jpeg/.png из папки ./images, сжимает до 1024px (качество 85), загружает в MinIO в папку uploads/
GET /api/list	Возвращает список ключей объектов с префиксом uploads/
POST /api/move	Перемещает все объекты из uploads/ в processed/ (копирование + удаление)
GET /	HTML‑интерфейс с тремя кнопками
🐳 Запуск

Локально:

bash
minio server ~/minio-data --console-address ":9001"
go run ./cmd
Через Docker Compose:

bash
docker-compose up --build
# UI: http://localhost:8080 (или 8081)
# MinIO console: http://localhost:9001 (minioadmin/minioadmin)
🛠 Технологии

Go 1.21 (без экспериментальных toolchain)
aws-sdk-go v1 (совместим с MinIO)
imaging (сжатие и ресайз)
gorilla/mux (роутинг)
zap (структурированное логирование)
MinIO (S3‑совместимое хранилище)
Docker Compose (опционально)