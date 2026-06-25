# Груминг-салон — HTTP API

## Запуск

```bash
docker compose up --build
```

Сервер: http://localhost:8080

## Тестовые пользователи

| Логин | Пароль | Роль |
|-------|--------|------|
| admin | password | admin |
| user | password | user |

## Эндпоинты

### Публичные
- `POST /api/auth/login` — вход, возвращает JWT
- `POST /api/auth/register` — регистрация

### Требуют JWT (user/admin)
- `GET /api/clients` — список клиентов
- `GET /api/clients/{id}` — клиент по ID
- `GET /api/pets` — список питомцев
- `GET /api/pets/{id}` — питомец по ID
- `GET /api/groomers` — список сотрудников
- `GET /api/groomers/{id}` — сотрудник по ID
- `GET /api/services` — список услуг
- `GET /api/services/{id}` — услуга по ID
- `GET /api/appointments` — список записей
- `GET /api/appointments/{id}` — запись по ID
- `GET /api/supplies` — список расходников
- `GET /api/supplies/{id}` — расходник по ID

### Требуют роль admin
- `POST/PUT/DELETE /api/clients[/{id}]`
- `POST/PUT/DELETE /api/pets[/{id}]`
- `POST/PUT/DELETE /api/groomers[/{id}]`
- `POST/PUT/DELETE /api/services[/{id}]`
- `POST/PUT/DELETE /api/appointments[/{id}]`
- `POST/PUT/DELETE /api/supplies[/{id}]`

## Пример

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"password"}'

curl http://localhost:8080/api/clients \
  -H "Authorization: Bearer <token>"
```
