# Switch between SQLite and PostgreSQL

The starter compiles in both database drivers. `bootstrap/app.go` lists them:

```go
Drivers: []db.Driver{sqlite.Driver, postgres.Driver},
```

Laravel picks the driver from the scheme of `DATABASE_URL`: `sqlite:` or `postgres://`. So a switch is a change in `.env` only. You do not change Go code.

The data does not move with the switch. Each database starts empty. Run the migrations after each switch.

## SQLite to PostgreSQL

1. Start PostgreSQL. For a local test, you can use Docker:

   ```bash
   docker run -d --name app-postgres -p 5432:5432 \
     -e POSTGRES_PASSWORD=secret postgres:17-alpine
   ```

2. Make the database:

   ```bash
   docker exec app-postgres psql -U postgres -c "create database laravel"
   ```

3. In `.env`, comment the SQLite line and set the PostgreSQL URL:

   ```env
   # DATABASE_URL=sqlite:storage/database.sqlite
   DATABASE_URL=postgres://postgres:secret@127.0.0.1:5432/laravel?sslmode=disable
   ```

   For a server with TLS, use `sslmode=require`.

4. Run the migrations and the seeders:

   ```bash
   go run . migrate --seed
   ```

5. Run the tests. They make `laravel_test_1`, `laravel_test_2` and more on the same server, so the database user must have permission to create databases:

   ```bash
   go test ./...
   ```

6. Restart the app (`npm run dev`, or the binary).

## PostgreSQL to SQLite

1. In `.env`, set the SQLite URL again:

   ```env
   DATABASE_URL=sqlite:storage/database.sqlite
   # DATABASE_URL=postgres://postgres:secret@127.0.0.1:5432/laravel?sslmode=disable
   ```

2. Run the migrations and the seeders:

   ```bash
   go run . migrate --seed
   ```

3. Restart the app.

The path in a `sqlite:` URL is relative to the app folder. For an absolute path, use three slashes: `sqlite:///var/data/app.sqlite`. SQLite makes the file, but its folder must exist. The app makes `storage/` on start, so a path in `storage/` always works.

## Other settings that use the database

These settings in `.env` use the default database. They work on both drivers, so you do not change them:

- `SESSION_DRIVER=database`
- `CACHE_STORE=database`
- `QUEUE_CONNECTION=database`

## Make the binary smaller (optional)

If you use only one database, you can remove the other driver from `bootstrap/app.go`. This makes the binary smaller.

- SQLite only: `Drivers: []db.Driver{sqlite.Driver}`, and remove the `go.laravel.com/db/postgres` import.
- PostgreSQL only: `Drivers: []db.Driver{postgres.Driver}`, and remove the `go.laravel.com/db/sqlite` import.

Then run `go mod tidy`. After this change, the switch is no longer a `.env` change only.

## MySQL and MariaDB

The framework also has `go.laravel.com/db/mysql`. To use it, add `mysql.Driver` to `Drivers` and set `DATABASE_URL=mysql://...` or `mariadb://...`. This starter does not test MySQL or MariaDB.
