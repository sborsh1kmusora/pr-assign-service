# PR Assign Service Avito Test Task

Сервис, который назначает ревьюеров на PR из команды автора, позволяет выполнять переназначение ревьюверов и получать список PR’ов, назначенных конкретному пользователю, а также управлять командами и активностью пользователей.

## Stack
- **Language**: Go 1.25.3
- **Web framework**: Gin
- **Logging**: log/slog
- **Testing**: testify
- **Database**: PostgreSQL
- **Migrations**: golang-migrate
- **Containerization**: Docker

## Quick Start

### Применить линтеры
```bash
task lint
```
### Запустить приложение вместе с зависимостями
```bash
task up-service
```
### Завершить работу сервиса
```bash
task down-service
```