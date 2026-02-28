# How to Use Koun

## Prerequisites

- Go 1.24+
- PostgreSQL 16
- Local `tailwindcss` binary (already in project root)

## Setup

```bash
# 1. Copy and edit environment config
cp .env.example .env
# Edit .env with your PostgreSQL credentials

# 2. Create database and run migrations
createdb koun
make migrate

# 3. Seed default wallets, categories, and assets
make seed

# 4. Build and run
make run
```

App runs at `http://localhost:8080`.

## First Run

1. Open `http://localhost:8080/setup` — you'll be redirected to `/setup`
2. Set your password (this is the only account, single-user app)
3. You'll be redirected to `/login` — enter your password
4. You're in!

## Daily Usage

### Add a Transaction

1. Tap the **+** button in the bottom nav
2. Pick type: **Expense**, **Income**, or **Transfer**
3. Fill amount, category, wallet, date, description
4. Tap **Save**

### View Transactions

- Tap **Home** — see recent transactions and monthly summary
- Go to `/transactions` — full list with filters (wallet, month, type)

### Monthly Summary

- Tap **Summary** in the bottom nav
- Use ← → arrows to navigate months
- See income/expense breakdown by category

### Wallets

- Tap **Wallets** — see all wallets with current balances
- Balances are computed (initial + income - expenses)

### Assets & Net Worth

- Tap **Assets** — see cash (wallets) + fixed assets = net worth
- Manage assets via the API (`POST /api/assets`)

### Settings

- Go to `/settings` to change password or logout

## Development

```bash
# Watch mode (rebuild CSS on file changes)
make tailwind-watch

# Regenerate templ + sqlc + tailwind
make generate

# Build binary only
make build
```

## API

All API endpoints are under `/api/*` and require session cookie auth.
See `internal/routes/routes.go` for the full list.
