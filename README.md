# ВСЛУХ — vsluh.club

Тренажёр спонтанной речи: выбираешь темы, барабан выдаёт вопрос,
30 секунд на подготовку и минута, чтобы говорить вслух.

## Структура

```
vsluh/
├── .github/              # Правила (L1/L2) + GitHub Actions
├── docs/                 # L3: архитектура, деплой, дизайн
├── variables/default/    # Переменные CI
├── infra/                # Terraform: Cloudflare, S3+CloudFront, домены API
├── manifest.yaml         # AWS SAM — API Gateway, лямбды, DynamoDB, бакет записей
├── vsluh-backend/        # Go-лямбды: API, распознавание речи, метрики, советы
└── vsluh-frontend/web/   # Nuxt 4 — лендинг и Telegram Mini App одной сборкой
```

Лендинг и мини-апп — **один проект**. Telegram определяется в рантайме,
его SDK грузится только внутри мессенджера.

## Стадия

Практика целиком рабочая: выбор тем → барабан → подготовка → речь → финиш.
Аккаунты, кредиты и разбор речи (распознавание, метрики, совет модели) работают
на `dev.vsluh.club`; на проде спрятаны флагами `NUXT_PUBLIC_FEATURE_AUTH|ANALYSIS`.

Фронт — статика в S3 за CloudFront, снаружи Cloudflare. Бэкенд — API Gateway +
Go-лямбды + DynamoDB, распознавание и советы — Alibaba Model Studio.

## Локально

```bash
nvm use                                   # Node 22
cd vsluh-frontend/web && npm ci && npm run dev
```

Секреты: `set -a && source .envrc && set +a`.

## Деплой

| Ветка  | Фронт                     | API                        |
| ------ | ------------------------- | -------------------------- |
| `dev`  | `https://dev.vsluh.club`  | `https://api-dev.vsluh.club` |
| `main` | `https://vsluh.club`      | `https://api.vsluh.club`   |

Всё сначала едет в `dev`, в `main` — только `git merge --ff-only dev`.
Фронт катит [deploy-frontend.yml](.github/workflows/deploy-frontend.yml),
бэкенд — [deploy-backend.yml](.github/workflows/deploy-backend.yml).
Подробности — [docs/deploy.md](docs/deploy.md).
