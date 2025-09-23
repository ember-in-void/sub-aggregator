# Sub-Aggregator  

REST-сервис для агрегации данных об онлайн-подписках пользователей.  

## 📌 Возможности  

- CRUDL-операции над подписками (`/subscriptions`).  
- Подсчёт общей стоимости подписок за период с фильтрацией по `user_id` и `service_name` (`/subscriptions/summary`).  
- Хранение данных в PostgreSQL.  
- Swagger-документация.  
- Запуск через Docker Compose.  

---

## 🚀 Запуск проекта  

### 1. Клонировать репозиторий  
```bash
git clone <https://github.com/ember-in-void/sub-aggregator>
cd sub-aggregator
```

## API Endpoints

### Подписки

- `POST /subscriptions` - Создать подписку
- `GET /subscriptions` - Получить список подписок
- `GET /subscriptions/{id}` - Получить подписку по ID
- `PUT /subscriptions/{id}` - Обновить подписку
- `DELETE /subscriptions/{id}` - Удалить подписку
- `GET /subscriptions/total` - Получить сумму за период


### Примеры запроса 
Пимер тела запроса для создания 
```json
{
    "service_name": "Netflix",
    "price": 500,
    "user_id": "c0e9c542-6c3d-4b74-8bf0-9e8017e2f492",
    "start_date": "2025-09-23"
  }
```
