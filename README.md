# 🔐 SecurePaste

**SecurePaste** — это безопасный Pastebin-сервис на Go с шифрованием, TTL и одноразовыми ссылками.  
Создан как учебно-практический проект для изучения Go, PostgreSQL и Docker.

---

## 🚀 Функционал
- Создание зашифрованных заметок (`POST /api/pastes`)
- Просмотр заметки по ID (`GET /api/pastes/{id}`)
- Одноразовые заметки (`one_time = true`)
- Срок жизни (`TTL` в секундах)
- Удаление (`DELETE /api/pastes/{id}`)
- Шифрование AES-256
- In-memory + PostgreSQL
- Docker-контейнеризация

---

## 🧠 Технологии
- Go 1.25
- PostgreSQL 16
- Docker + Docker Compose
- REST API (`net/http`)
- AES-256 encryption (`crypto/aes`)
- UUID (`github.com/google/uuid`)

---

## 🛠 Запуск через Docker

```bash
docker compose build
docker compose up