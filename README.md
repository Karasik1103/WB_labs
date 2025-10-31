# Order Demo Service

Сервис принимает JSON-заказы из NATS Streaming, сохраняет их в PostgreSQL и кэширует в памяти.

## Запуск
```
docker-compose up --build
```
Интерфейс: http://localhost:8080

## GitHub Actions + Docker Hub
1. Создайте репозиторий на GitHub
2. Добавьте секреты `DOCKER_USERNAME`, `DOCKER_PASSWORD`
3. При пуше в ветку `main` образ соберётся и опубликуется на Docker Hub
