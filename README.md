# 📚 AIBook

A WhatsApp/Telegram/Discord bot that progressively sends book content and answers questions using local AI (Ollama).

## Features

- 📖 Send book content progressively (chunk by chunk)
- 🤖 Answer questions about what has been read (no spoilers!)
- 🔌 Platform-agnostic (Telegram, Discord, WhatsApp support)
- 🏠 Runs locally with Ollama (no API costs)
- 🧪 Built with TDD

## Prerequisites

- Go 1.21+
- Ollama with Llama 3.2 model
- PostgreSQL 16+

## Setup

1. Clone the repository
2. Copy `.env.example` to `.env` and configure
3. Install dependencies: `go mod download`
4. Run: `make run`

## Development

- `make build` - Build the binary
- `make run` - Run the bot
- `make test` - Run tests
- `make test-coverage` - Run tests with coverage report
- `make lint` - Lint the code
- `make dev` - Run with hot reload (requires air)

## 🚀 Deployment

Infrastructure runs on **Azure Container Apps + PostgreSQL Flexible Server**, deployed via Bicep template at [`.github/infra/main.bicep`](.github/infra/main.bicep).

### Required Secrets

Configure these in your GitHub repo: **Settings → Secrets and Variables → Actions → New repository secret**

| Secret Name | Required | Description |
|-------------|----------|-------------|
| `RESOURCE_GROUP` | Yes | Azure resource group name (e.g., `aibook-rg`) |
| `LOCATION` | Yes | Azure region (e.g., `eastus`) |
| `APP_NAME` | Yes | App name prefix for all Azure resources (e.g., `aibook`) |
| `TELEGRAM_BOT_TOKEN` | At least one¹ | Telegram bot token from @BotFather |
| `DISCORD_BOT_TOKEN` | At least one¹ | Discord bot token from Developer Portal |
| `AZURE_OPENAI_ENDPOINT` | Yes | Azure OpenAI endpoint URL (e.g., `https://my-resource.openai.azure.com`) |
| `AZURE_OPENAI_KEY` | Yes | Azure OpenAI API key |
| `AZURE_OPENAI_DEPLOYMENT` | No | Model deployment name (default: `gpt-4o-mini`) |
| `AZURE_OPENAI_API_VERSION` | No | API version (default: `2024-02-01`) |
| `POSTGRES_ADMIN_PASSWORD` | Yes | PostgreSQL admin password (min 8 chars, uppercase + number required) |
| `AZURE_CLIENT_ID` | Yes | Azure AD app registration client ID (for OIDC — see prerequisites below) |
| `AZURE_TENANT_ID` | Yes | Azure AD tenant ID (for OIDC — see prerequisites below) |
| `AZURE_SUBSCRIPTION_ID` | Yes | Azure subscription ID (for OIDC — see prerequisites below) |

> ¹ At least one bot token (Telegram or Discord) must be provided. Both can be set to run on multiple platforms.

### ⚠️ Azure Prerequisites (Manual Setup Required)

Before the CD pipeline can deploy, you must complete these steps in the Azure portal or CLI:

1. **⚠️ Azure OpenAI Resource** — Create at [portal.azure.com](https://portal.azure.com) → Azure OpenAI → Create resource → Deploy a `gpt-4o-mini` model. Copy the endpoint URL and API key into GitHub secrets.

2. **⚠️ Azure Subscription** — Ensure your subscription has these resource providers registered (the CD pipeline registers them automatically, but if it fails):
   ```bash
   az provider register --namespace Microsoft.ContainerRegistry
   az provider register --namespace Microsoft.App
   az provider register --namespace Microsoft.OperationalInsights
   az provider register --namespace Microsoft.DBforPostgreSQL
   az provider register --namespace Microsoft.Storage
   ```

3. **⚠️ Resource Group** — The CD pipeline creates this automatically via Bicep, but you need an Azure subscription with Contributor access.

4. **⚠️ GitHub OIDC Authentication** — The CD pipeline uses workload identity federation (no long-lived secrets). Set up once via Azure CLI:
   ```bash
   # 1. Create an Azure AD app registration
   az ad app create --display-name "aibook-github-actions"
   # Note the "appId" from the output — this is your AZURE_CLIENT_ID

   # 2. Create a service principal for the app
   az ad sp create --id <APP_ID>

   # 3. Assign Contributor role on your resource group
   az role assignment create \
     --assignee <APP_ID> \
     --role Contributor \
     --scope /subscriptions/<SUBSCRIPTION_ID>/resourceGroups/<RESOURCE_GROUP>

   # 4. Create federated credential for GitHub Actions
   az ad app federated-credential create --id <APP_ID> --parameters '{
     "name": "aibook-github-main",
     "issuer": "https://token.actions.githubusercontent.com",
     "subject": "repo:<GITHUB_USER>/aibook:ref:refs/heads/main",
     "audiences": ["api://AzureADTokenExchange"]
   }'
   ```
   Copy into GitHub secrets: **Application (client) ID** → `AZURE_CLIENT_ID`, **Directory (tenant) ID** → `AZURE_TENANT_ID`, **Subscription ID** → `AZURE_SUBSCRIPTION_ID`.

### ⚠️ Branch Protection (Manual Setup Required)

After the CI workflow runs successfully on at least one PR, configure branch protection to enforce CI checks:

1. **⚠️ Required Status Checks** — Go to **Settings → Branches → Add branch protection rule**:
   - Branch name pattern: `main`
   - ✅ Check "Require status checks to pass before merging"
   - Search for and select the **"Build, Test & Lint"** status check (this is the CI job name)
   - ✅ Check "Require branches to be up to date before merging"
   - Click "Create" to save the rule

> **Note:** The status check won't appear in the search until the CI workflow has run at least once. Push a test PR first, then configure this rule.

### Infrastructure

The Azure infrastructure is defined in [`.github/infra/main.bicep`](.github/infra/main.bicep) and provisions:
- Azure Container Registry (Basic SKU)
- Container Apps Environment with Log Analytics
- PostgreSQL Flexible Server (Burstable B1ms)
- Storage Account for book PDFs
- Container App (bot — long polling, no HTTP ingress)

## Architecture

Built with clean architecture principles, using the adapter pattern for platform independence.
