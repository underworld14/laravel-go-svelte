# Installation guide

This guide installs the starter on your computer, runs it in development, and builds the single binary.

## 1. Prerequisites

Install these tools first:

| Tool | Version | Check |
| :--- | :--- | :--- |
| Go | 1.27 or later | `go version` |
| Node.js | 22.18+ or 24.11+ | `node --version` |
| npm | comes with Node.js | `npm --version` |
| Git | any | `git --version` |

You do not need a C compiler. The SQLite driver is pure Go.

The `laravel` CLI is optional. This guide uses `go run . <command>`, which does the same thing.

## 2. Clone the repository

```bash
git clone https://github.com/underworld14/laravel-go-svelte.git my-app
cd my-app
```

## 3. Install the dependencies

```bash
go mod download
npm install
```

## 4. Make the environment file

```bash
cp .env.example .env
```

The default database is SQLite, in `storage/database.sqlite`:

```env
DATABASE_URL=sqlite:storage/database.sqlite
```

To use PostgreSQL, read the [database guide](database.md) before step 6.

## 5. Generate the application key

```bash
go run . key:generate
```

This command writes `APP_KEY` into `.env`. Laravel uses the key to encrypt sessions and cookies.

## 6. Migrate and seed the database

```bash
go run . migrate --seed
```

The seeders make the access levels, the sidebar menus and one user:

- Email: `test@example.com`
- Password: `password`

Change this password after the first login in production.

## 7. Start the development servers

```bash
npm run dev
```

This command starts three processes:

- the Go server on http://localhost:8000, which restarts when a Go file changes
- the queue worker
- the Vite dev server, which updates the page when a Svelte or CSS file changes

Open http://localhost:8000 and log in.

## 8. Build the binary

1. Build the frontend:

   ```bash
   npm run build
   ```

2. Build the binary. It embeds `public/build`, so always build the frontend first:

   ```bash
   CGO_ENABLED=0 go build -ldflags="-s -w" -o app .
   ```

3. For a Linux server:

   ```bash
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o app .
   ```

4. Test the binary in an empty folder:

   ```bash
   mkdir /tmp/app-test
   cp app .env /tmp/app-test/
   cd /tmp/app-test
   ./app migrate --seed
   ./app
   ```

The binary creates `storage/` and the SQLite file on first start. When a file is on disk in `public/`, the app serves the disk copy. Otherwise it serves the embedded copy.

## 9. Check your work

```bash
go test ./...
npm run check
```

## Troubleshooting

| Problem | Fix |
| :--- | :--- |
| The page has no styles, or the log says "Vite manifest not found" | Run `npm run build`, or start `npm run dev`. |
| `vite: ... isn't in the manifest` | Your `public/build` is old. Run `npm run build` again. |
| `400 Bad Request` in production | Set `APP_URL` to the URL that users open. |
| `unable to open database file` | The folder of the SQLite file does not exist and is not `storage/`. Make the folder, or use a path in `storage/`. |

## Install with a coding agent

Copy this block into your coding agent (for example Claude Code or Codex). It installs the starter and, if you ask for it, switches the database to PostgreSQL. Replace the values in angle brackets first.

```text
Install the Laravel Go Svelte Starter in this folder and make it run.

Facts:
- Stack: Laravel for Go (go.laravel.com), Inertia v3, Svelte 5, shadcn-svelte, Tailwind CSS v4, Vite.
- Read AGENTS.md and .agents/skills/ before you change code. Read the framework docs from the path that
  .agents/skills/writing-laravel-go-apps/scripts/docs-path.sh prints. Do not guess the Go API from Laravel PHP.

Steps:
1. Check the tools: go version (1.27+), node --version (22.18+ or 24.11+), npm --version. Stop and tell me if one is missing.
2. Clone https://github.com/underworld14/laravel-go-svelte.git into ./<app-name> and cd into it. Skip this step if the repository is already here.
3. Run: go mod download, then npm install.
4. Run: cp .env.example .env. Set APP_NAME="<app name>" in .env.
5. Database: use <sqlite|postgres>.
   - sqlite: keep DATABASE_URL=sqlite:storage/database.sqlite.
   - postgres: set DATABASE_URL=postgres://<user>:<password>@<host>:5432/<database>?sslmode=disable.
     Make sure the database exists. Do not change Go code: both drivers are already in bootstrap/app.go.
     Follow docs/database.md.
6. Run: go run . key:generate, then go run . migrate --seed.
7. Verify: go test ./... must pass. npm run check must pass. npm run build must pass.
8. Build the binary: CGO_ENABLED=0 go build -o app . Start it with SERVER_PORT=8000 ./app in the background,
   check that http://localhost:8000/login returns 200, then stop it.
9. Report: the commands you ran, the test and build results, the login URL, and the seeded login
   (test@example.com / password). Do not commit or push unless I ask.
```
