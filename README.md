# 📚 AIBook

A WhatsApp/Telegram/Discord bot that sends a book to readers chunk by chunk and answers questions about what they've read so far — without spoiling what's ahead. Reasoning and routing run on **Azure AI Foundry Agent Service**.

## Features

- 📖 Delivers book content progressively (chunk by chunk, per-reader progress)
- 🤖 Answers questions about what's been read — spoiler-guarded against unread chunks
- 🔌 Platform-agnostic via the adapter pattern (Telegram, Discord, WhatsApp — run any or all at once)
- 💛 Collects reader feedback (natural language, e.g. "quero deixar um feedback") into a `feedback` table
- 🚦 Per-chat rate limiting to shield the paid AI calls + database from spam/DoS
- 📥 In-process PDF ingestion: parse → store the original in Blob Storage → chunk into Postgres
- ☁️ Runs on Azure (Container Apps, PostgreSQL Flexible Server, Blob Storage) with OIDC-based CD
- 🧪 Built with TDD

## Architecture

Single Go binary (`cmd/bot`) following clean-architecture boundaries. Platform adapters translate each messaging API into a common interface, so the core logic is platform-independent.

```
cmd/bot            entrypoint: wires config, adapters, AI, ingestion, HTTP server
internal/
  adapters/        Telegram, Discord, WhatsApp (incl. webhook) adapters
  core/            query handling, intent routing, spoiler guard, upload flow
  service/         Foundry agent client, context builder, book manager, ingestion client
  ingestion/       PDF parse → blob upload → book + chunk persistence, /ingest HTTP handler
  repository/      Postgres data access (books, book_chunks, progress, messages)
  database/        connection + embedded SQL migrations (auto-run on startup)
  config/          env-driven configuration + validation
```

**AI (Azure AI Foundry Agent Service)** uses two agents:
- **Router** — function-calling agent that classifies the reader's intent and routes to the right action.
- **QA** — answers questions using only the chunks the reader has already seen.

Agents are configured via [`scripts/setup_foundry_agents.py`](scripts/setup_foundry_agents.py) (function tools must be set via SDK, not the portal). It prints the agent versions to copy into `AZURE_ROUTER_AGENT_VERSION` / `AZURE_QA_AGENT_VERSION`.

> ℹ️ Feedback is captured via the `send_feedback` router tool (natural language, e.g. "quero deixar um feedback"). After deploying this code you must re-run `setup_foundry_agents.py` and bump `AZURE_ROUTER_AGENT_VERSION` so the Router agent knows the new tool.

**HTTP server (`:8080`)** exposes:
- `GET /healthz` — liveness probe
- `GET|POST /webhook` — WhatsApp webhook (verification + inbound messages)
- `POST /ingest` — admin PDF upload, gated by `X-API-Key` (or `Authorization: ApiKey <key>`). Only mounted when storage is configured.

## Prerequisites

- Go 1.24+
- A reachable **PostgreSQL 16** database (the Azure Flexible Server, or your own)
- An **Azure AI Foundry** project with the Router and QA agents
- (Optional) An **Azure Storage** account + container to enable PDF ingestion
- At least one bot token: Telegram, Discord, or WhatsApp

## Setup

1. Clone the repository.
2. Copy `.env.example` to `.env` and fill it in (see the variables below).
3. Install dependencies: `go mod download`
4. Run: `make run`

The bot connects to real Azure services (Postgres, Foundry, Blob) using the values in `.env` — there is no local emulator stack. If you point `DATABASE_URL` at the managed Postgres, make sure your public IP is allowed in its firewall.

### Runtime environment variables

These are read by the bot at startup (`internal/config/config.go`).

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `DISCORD_BOT_TOKEN` | At least one¹ | — | Discord bot token |
| `TELEGRAM_BOT_TOKEN` | At least one¹ | — | Telegram bot token from @BotFather |
| `WHATSAPP_ACCESS_TOKEN` | At least one¹ | — | WhatsApp permanent access token |
| `WHATSAPP_PHONE_NUMBER_ID` | with WhatsApp² | — | WhatsApp Business phone number ID |
| `WHATSAPP_VERIFY_TOKEN` | with WhatsApp² | — | Webhook verification token (your choice) |
| `WHATSAPP_APP_SECRET` | with WhatsApp² | — | App secret for HMAC webhook signatures |
| `AZURE_AI_PROJECT_ENDPOINT` | Yes | — | Foundry project endpoint (`https://<res>.services.ai.azure.com/api/projects/<proj>`) |
| `AZURE_AI_KEY` | Yes | — | Foundry API key |
| `AZURE_ROUTER_AGENT_NAME` | No | `Router` | Router agent name |
| `AZURE_ROUTER_AGENT_VERSION` | No | latest | Router agent version |
| `AZURE_QA_AGENT_NAME` | No | `QA` | QA agent name |
| `AZURE_QA_AGENT_VERSION` | No | latest | QA agent version |
| `DATABASE_URL` | Yes | — | Postgres connection string (`sslmode=require` for Azure) |
| `AZURE_STORAGE_CONNECTION_STRING` | No³ | — | Enables ingestion (WhatsApp uploads + `/ingest`) |
| `AZURE_STORAGE_CONTAINER` | No | `books` | Blob container for original PDFs |
| `INGESTION_API_KEY` | with storage³ | — | Shared secret guarding `POST /ingest` |
| `ENVIRONMENT` | No | `development` | Environment label |
| `LOG_LEVEL` | No | `info` | Log level |
| `DEFAULT_READING_SPEED` | No | `1` | Messages per minute |
| `MAX_CONCURRENT_READINGS` | No | `100` | Max simultaneous readers |
| `CONTEXT_WINDOW_CHUNKS` | No | `50` | Max chunks fed to the AI context window |
| `RATE_LIMIT_PER_MINUTE` | No | `12` | Sustained max messages one chat may send per minute before throttling (guards the paid AI calls + DB from spam/DoS). `0` disables it. |
| `RATE_LIMIT_BURST` | No | `5` | Max messages a chat may send back-to-back (token-bucket capacity). Kept below WhatsApp's outbound pair rate limit (#131056) so our throttle — and its one-time "slow down" notice — engages first. `0` falls back to `RATE_LIMIT_PER_MINUTE`. |

> ¹ At least one of Telegram, Discord, or WhatsApp must be configured.
> ² If **any** `WHATSAPP_*` var is set, **all four** are required — partial config is a startup error.
> ³ Ingestion is all-or-nothing: if `AZURE_STORAGE_CONNECTION_STRING` is set, `INGESTION_API_KEY` is required. Without storage, uploads are rejected and `/ingest` isn't mounted.

## Ingesting books

- **WhatsApp upload** — send a PDF to the bot (requires storage configured).
- **Admin endpoint** — `POST /ingest` with the PDF as multipart `file` and the `X-API-Key` header.
- **Dev shortcut** — [`scripts/ingest_book.py`](scripts/ingest_book.py) inserts a PDF straight into `books` + `book_chunks`. ⚠️ It does **not** upload to Blob Storage (`blob_url` is left empty); use it only for quick local data, not as a substitute for real ingestion.

## Development

- `make build` — Build the binary
- `make run` — Run the bot (`go run cmd/bot/main.go`)
- `make test` — Run tests
- `make test-coverage` — Run tests with a coverage report
- `make lint` — Lint with golangci-lint
- `make dev` — Run with hot reload (requires `air`)

Repository tests need a Postgres they can create tables in. They read `TEST_DATABASE_URL` (do **not** point this at production). CI spins up a throwaway Postgres service container for this.

## 🚀 Deployment

Infrastructure runs on **Azure Container Apps + PostgreSQL Flexible Server + Blob Storage**, deployed via the Bicep template at [`.github/infra/main.bicep`](.github/infra/main.bicep) by the CD workflow (`.github/workflows/cd.yml`), which authenticates to Azure with **GitHub OIDC** (no long-lived credentials).

### GitHub configuration

The CD workflow splits config into **Variables** (recallable, non-secret) and **Secrets** (masked). Configure under **Settings → Secrets and variables → Actions**.

**Variables** (Variables tab):

| Name | Description |
|------|-------------|
| `APP_NAME` | Prefix for all Azure resources (e.g. `aibook`) |
| `LOCATION` | Azure region (e.g. `brazilsouth`) |
| `RESOURCE_GROUP` | Target resource group (e.g. `rg-aibook`) |
| `AZURE_CLIENT_ID` | OIDC app registration client ID |
| `AZURE_TENANT_ID` | Azure AD tenant ID |
| `AZURE_SUBSCRIPTION_ID` | Azure subscription ID |
| `AZURE_AI_PROJECT_ENDPOINT` | Foundry project endpoint |
| `AZURE_ROUTER_AGENT_NAME` / `AZURE_ROUTER_AGENT_VERSION` | Router agent name/version |
| `AZURE_QA_AGENT_NAME` / `AZURE_QA_AGENT_VERSION` | QA agent name/version |
| `WHATSAPP_PHONE_NUMBER_ID` | WhatsApp phone number ID (not secret) |

**Secrets** (Secrets tab):

| Name | Description |
|------|-------------|
| `AZURE_AI_KEY` | Foundry API key |
| `POSTGRES_ADMIN_PASSWORD` | Postgres admin password (min 8 chars, upper + number) |
| `INGESTION_API_KEY` | Shared secret for `/ingest` (wired into the bot by Bicep) |
| `TELEGRAM_BOT_TOKEN` | Telegram bot token |
| `DISCORD_BOT_TOKEN` | Discord bot token |
| `WHATSAPP_ACCESS_TOKEN` | WhatsApp permanent access token |
| `WHATSAPP_VERIFY_TOKEN` | WhatsApp webhook verify token |
| `WHATSAPP_APP_SECRET` | WhatsApp app secret |

> At least one platform (Telegram, Discord, or WhatsApp) must be configured. WhatsApp requires all of its values if any are set.

### Infrastructure

[`.github/infra/main.bicep`](.github/infra/main.bicep) provisions:
- Azure Container Registry (Basic SKU)
- Container Apps Environment with Log Analytics
- PostgreSQL Flexible Server (Burstable B1ms)
- Storage Account + `books` container for original PDFs
- Container App (bot — external HTTP ingress for `/healthz`, the WhatsApp webhook, and `/ingest`)

> ⚠️ **Storage account naming:** the account name is `${appName}sa${uniqueString(resourceGroup().id)}`. Changing that naming expression provisions a *new* account and orphans the old one (uploads then go to the new account). If blobs ever appear "missing," confirm which storage account the deployed app is actually wired to.

### ⚠️ Azure prerequisites (manual, one-time)

1. **Azure AI Foundry project** — create a Foundry project and run [`scripts/setup_foundry_agents.py`](scripts/setup_foundry_agents.py) to create/refresh the Router and QA agents. Put the endpoint, key, and agent names/versions into GitHub Variables/Secrets.
2. **Resource providers** — registered automatically by CD, but if it fails:
   ```bash
   az provider register --namespace Microsoft.ContainerRegistry
   az provider register --namespace Microsoft.App
   az provider register --namespace Microsoft.OperationalInsights
   az provider register --namespace Microsoft.DBforPostgreSQL
   az provider register --namespace Microsoft.Storage
   ```
3. **GitHub OIDC (workload identity federation)** — set up once:
   ```bash
   # 1. App registration
   az ad app create --display-name "aibook-github-actions"
   # Note the appId → AZURE_CLIENT_ID

   # 2. Service principal
   az ad sp create --id <APP_ID>

   # 3. Contributor on the resource group
   az role assignment create \
     --assignee <APP_ID> \
     --role Contributor \
     --scope /subscriptions/<SUBSCRIPTION_ID>/resourceGroups/<RESOURCE_GROUP>

   # 4. Federated credential for GitHub Actions
   az ad app federated-credential create --id <APP_ID> --parameters '{
     "name": "aibook-github-main",
     "issuer": "https://token.actions.githubusercontent.com",
     "subject": "repo:<GITHUB_USER>/aibook:ref:refs/heads/main",
     "audiences": ["api://AzureADTokenExchange"]
   }'
   ```
   Copy **client ID** → `AZURE_CLIENT_ID`, **tenant ID** → `AZURE_TENANT_ID`, **subscription ID** → `AZURE_SUBSCRIPTION_ID`.

### ⚠️ Branch protection (manual)

After CI runs once on a PR, go to **Settings → Branches → Add branch protection rule** for `main`:
- ✅ Require status checks to pass before merging → select **"Build, Test & Lint"**
- ✅ Require branches to be up to date before merging

> The check won't appear in search until CI has run at least once.

### ⚠️ WhatsApp setup (manual)

To connect the bot to WhatsApp you need a Meta Business account and a WhatsApp Business app:

1. **Create a Meta App** — [Meta App Dashboard](https://developers.facebook.com/apps/) → **Create App** → name it → **Other** use case → **Business** type → select/create a Business Portfolio → **Create App**.
2. **Add WhatsApp Product** — app sidebar → **Add Product** → **WhatsApp** → **Set up** (creates a WhatsApp Business Account + test number).
3. **Get Phone Number ID** — **WhatsApp → API Setup** → copy the **Phone Number ID** → `WHATSAPP_PHONE_NUMBER_ID`.
4. **Configure Webhook** — **WhatsApp → Configuration** → Edit Webhook → **Callback URL:** `https://<your-container-app-url>/webhook` → **Verify Token:** a secret of your choice (`WHATSAPP_VERIFY_TOKEN`) → **Verify and Save** → subscribe to the **messages** field.
5. **Generate Permanent Access Token** — [Meta Business Settings](https://business.facebook.com/settings/) → **Users → System Users** → **Add** ("aibook-bot", Admin) → **Add Assets** (your app + WhatsApp account, Full Control) → **Generate New Token** → enable `whatsapp_business_messaging`, `whatsapp_business_management` → copy → `WHATSAPP_ACCESS_TOKEN`.
6. **Find App Secret** — **App Dashboard → Settings → Basic** → **Show** next to App Secret → `WHATSAPP_APP_SECRET`.

> WhatsApp is optional. If none of the 4 `WHATSAPP_*` values are set, the bot starts without it. If any is set, all 4 are required.
