# ДЗ 4: Инфраструктурные паттерны

## API

| Метод    | Путь          | Описание             |
|----------|---------------|----------------------|
| `GET`    | `/health`     | Healthcheck          |
| `POST`   | `/user`       | Создать пользователя |
| `GET`    | `/user/{id}`  | Получить по ID       |
| `PUT`    | `/user/{id}`  | Обновить по ID       |
| `DELETE` | `/user/{id}`  | Удалить по ID        |

### Пример тела запроса (POST / PUT)

```json
{
  "username":  "johndoe",
  "firstName": "John",
  "lastName":  "Doe",
  "email":     "john.doe@example.com",
  "phone":     "+71234567890"
}
```

---

## Предварительные требования

```bash
# Установить ingress-nginx (если ещё не установлен)
helm upgrade --install ingress-nginx ingress-nginx \
  --repo https://kubernetes.github.io/ingress-nginx \
  --namespace ingress-nginx --create-namespace

# Добавить arch.homework в /etc/hosts (minikube)
echo "$(minikube ip) arch.homework" | sudo tee -a /etc/hosts
```

---

### 1. Установка PostgreSQL через Helm

```bash
helm repo add bitnami https://charts.bitnami.com/bitnami
helm repo update

helm install postgresql bitnami/postgresql \
  --namespace otus --create-namespace \
  -f helm/postgres-values.yaml
```

### 2. Ждём готовности PostgreSQL

```bash
# Ждём пока pod с postgres перейдёт в состояние Ready
kubectl wait --for=condition=ready pod \
  -l app.kubernetes.io/name=postgresql \
  -n otus --timeout=120s
```

### 3. Применение манифестов

```bash
# Сначала — инфраструктурные ресурсы (нет зависимостей)
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml

# Запускаем Job миграции и ЯВНО ЖДЁМ её завершения
# (без этого Deployment может стартовать до создания таблицы)
kubectl apply -f k8s/migration-job.yaml
kubectl wait --for=condition=complete job/user-service-migration \
  -n otus --timeout=120s

# Только после успешной миграции поднимаем приложение
kubectl apply -f k8s/dp.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/ingres.yaml
```

### 4. Проверка деплоя

```bash
kubectl get pods -n otus
kubectl get ingress -n otus
```

### 5. Запуск newman теста

```bash
newman run test/k8s_hw4_test.json
```

Ожидаемый вывод

```bash
User Service CRUD — OTUS Kubernetes HW

→ Health check
  GET http://arch.homework/health [200 OK, 148B, 108ms]
  ✓  Status code is 200
  ✓  Response contains status OK

→ Create user
  POST http://arch.homework/user [201 Created, 258B, 11ms]
  ✓  Status code is 201
  ✓  Response contains user id
  ✓  Username matches

→ Get user by id
  GET http://arch.homework/user/1 [200 OK, 253B, 7ms]
  ✓  Status code is 200
  ✓  User id matches
  ✓  Username is johndoe

→ Update user
  PUT http://arch.homework/user/1 [200 OK, 263B, 10ms]
  ✓  Status code is 200
  ✓  First name was updated
  ✓  Email was updated

→ Delete user
  DELETE http://arch.homework/user/1 [200 OK, 159B, 9ms]
  ✓  Status code is 200
  ✓  Response contains deleted message

→ Get deleted user — expect 404
  GET http://arch.homework/user/1 [404 Not Found, 166B, 6ms]
  ✓  Status code is 404
  ✓  Response contains error field

┌─────────────────────────┬───────────────────┬──────────────────┐
│                         │          executed │           failed │
├─────────────────────────┼───────────────────┼──────────────────┤
│              iterations │                 1 │                0 │
├─────────────────────────┼───────────────────┼──────────────────┤
│                requests │                 6 │                0 │
├─────────────────────────┼───────────────────┼──────────────────┤
│            test-scripts │                 6 │                0 │
├─────────────────────────┼───────────────────┼──────────────────┤
│      prerequest-scripts │                 0 │                0 │
├─────────────────────────┼───────────────────┼──────────────────┤
│              assertions │                15 │                0 │
├─────────────────────────┴───────────────────┴──────────────────┤
│ total run duration: 230ms                                      │
├────────────────────────────────────────────────────────────────┤
│ total data received: 440B (approx)                             │
├────────────────────────────────────────────────────────────────┤
│ average response time: 25ms [min: 6ms, max: 108ms, s.d.: 37ms] │
└────────────────────────────────────────────────────────────────┘
```

---

## Вариант 2 — Helm chart

PostgreSQL подключён как **subchart-зависимость** (`dependencies` в `Chart.yaml`).
Одна команда устанавливает и БД, и приложение. Helm сам запускает Job миграции
(`pre-install,pre-upgrade` hook) и ждёт её завершения перед созданием Deployment.

### Установка одной командой

```bash
# При первом запуске убедитесь, что зависимости загружены
helm dependency build ./helm/user-service

# Установить всё (PostgreSQL + миграция + user-service)
helm install user-service ./helm/user-service \
  --namespace otus --create-namespace
```

### Обновление

```bash
helm upgrade user-service ./helm/user-service --namespace otus
```

### Удаление

```bash
helm uninstall user-service --namespace otus
# PVC PostgreSQL не удаляются автоматически — удалить вручную при необходимости
kubectl delete pvc -l app.kubernetes.io/name=postgresql -n otus
```
