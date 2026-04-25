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
| `WHATSAPP_ACCESS_TOKEN` | At least one¹ | WhatsApp system user access token — generate a **permanent token** in Meta Business Settings (see WhatsApp Setup below) |
| `WHATSAPP_PHONE_NUMBER_ID` | At least one¹ | WhatsApp Business phone number ID (numeric, e.g., `123456789012345`) — found on API Setup page |
| `WHATSAPP_VERIFY_TOKEN` | At least one¹ | Webhook verification token — any secret string you choose (used during webhook subscription) |
| `WHATSAPP_APP_SECRET` | At least one¹ | App secret for HMAC-SHA256 webhook signature verification — found in App Dashboard → Settings → Basic |
| `AZURE_OPENAI_ENDPOINT` | Yes | Azure OpenAI endpoint URL (e.g., `https://my-resource.openai.azure.com`) |
| `AZURE_OPENAI_KEY` | Yes | Azure OpenAI API key |
| `AZURE_OPENAI_DEPLOYMENT` | No | Model deployment name (default: `gpt-4o-mini`) |
| `AZURE_OPENAI_API_VERSION` | No | API version (default: `2024-02-01`) |
| `POSTGRES_ADMIN_PASSWORD` | Yes | PostgreSQL admin password (min 8 chars, uppercase + number required) |
| `AZURE_CLIENT_ID` | Yes | Azure AD app registration client ID (for OIDC — see prerequisites below) |
| `AZURE_TENANT_ID` | Yes | Azure AD tenant ID (for OIDC — see prerequisites below) |
| `AZURE_SUBSCRIPTION_ID` | Yes | Azure subscription ID (for OIDC — see prerequisites below) |

> ¹ At least one platform must be configured: Telegram, Discord, or WhatsApp. Multiple platforms can run simultaneously. WhatsApp requires all 4 `WHATSAPP_*` variables if any is set — partial configuration is an error.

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
- Container App (bot — external HTTP ingress for health checks and WhatsApp webhooks)

### ⚠️ WhatsApp Setup (Manual Setup Required)

To connect the bot to WhatsApp, you need a Meta Business account and a WhatsApp Business app:

1. **⚠️ Create a Meta App** — Go to [Meta App Dashboard](https://developers.facebook.com/apps/) → Click **"Create App"** → Enter app name (e.g., "AIBook WhatsApp") → Select **"Other"** use case → Select **"Business"** type → Select or create a Business Portfolio → Click **"Create App"**

2. **⚠️ Add WhatsApp Product** — In your app dashboard sidebar → Click **"Add Product"** → Find **"WhatsApp"** → Click **"Set up"** → This creates a WhatsApp Business Account and provides a test phone number

3. **⚠️ Get Phone Number ID** — Go to **WhatsApp** → **API Setup** in the sidebar → Copy the **Phone Number ID** (numeric string) → This is your `WHATSAPP_PHONE_NUMBER_ID`

4. **⚠️ Configure Webhook** — Go to **WhatsApp** → **Configuration** in the sidebar → Click **"Edit"** next to Webhook → **Callback URL:** `https://<your-container-app-url>/webhook` → **Verify Token:** Enter a secret string of your choice (this is your `WHATSAPP_VERIFY_TOKEN`) → Click **"Verify and Save"** → Under **Webhook Fields**, click **"Subscribe"** next to **"messages"**

5. **⚠️ Generate Permanent Access Token** — The temporary token on the API Setup page expires in ~24 hours. For production: → Go to [Meta Business Settings](https://business.facebook.com/settings/) → **Users** → **System Users** → Click **"Add"** → Name: "aibook-bot", Role: Admin → Click **"Add Assets"** → Select your app + WhatsApp account → Grant **Full Control** → Click **"Generate New Token"** → Select your app → Enable permissions: `whatsapp_business_messaging`, `whatsapp_business_management` → Copy the token → This is your `WHATSAPP_ACCESS_TOKEN`

6. **⚠️ Find App Secret** — Go to **App Dashboard** → **Settings** → **Basic** → Click **"Show"** next to **App Secret** → This is your `WHATSAPP_APP_SECRET`

> **Note:** WhatsApp is optional. If none of the 4 `WHATSAPP_*` variables are set, the bot starts without WhatsApp support. If any are set, all 4 must be set — partial configuration is an error.

## Architecture

Built with clean architecture principles, using the adapter pattern for platform independence.
