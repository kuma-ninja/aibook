@description('Location for all resources')
param location string = resourceGroup().location

@description('Short app name used as prefix for all resources')
param appName string = 'aibook'

@description('Telegram bot token (leave empty if using Discord)')
@secure()
param telegramBotToken string = ''

@description('Discord bot token (leave empty if using Telegram)')
@secure()
param discordBotToken string = ''

@description('WhatsApp access token (leave empty to skip WhatsApp)')
@secure()
param whatsappAccessToken string = ''

@description('WhatsApp phone number ID')
param whatsappPhoneNumberID string = ''

@description('WhatsApp verify token for webhook subscription')
@secure()
param whatsappVerifyToken string = ''

@description('WhatsApp app secret for HMAC signature validation')
@secure()
param whatsappAppSecret string = ''

@description('Azure AI Foundry project endpoint, e.g. https://<resource>.services.ai.azure.com/api/projects/<project>')
param azureAIProjectEndpoint string

@description('Azure AI Foundry api-key')
@secure()
param azureAIKey string

@description('Foundry router agent name')
param azureRouterAgentName string = 'Router'

@description('Foundry router agent version (empty = latest)')
param azureRouterAgentVersion string = ''

@description('Foundry Q&A agent name')
param azureQAAgentName string = 'QA'

@description('Foundry Q&A agent version (empty = latest)')
param azureQAAgentVersion string = ''

@description('Bot container image (overridden by CD pipeline on each deploy)')
param containerImage string = 'mcr.microsoft.com/k8se/quickstart:latest'

@description('PostgreSQL admin password')
@secure()
param postgresAdminPassword string

@description('Shared secret guarding the public /ingest HTTP endpoint. Treated as opaque.')
@secure()
param ingestionAPIKey string

// ── Container Registry (ACR — stores Docker images) ─────────────────────────
var acrName = '${appName}acr${uniqueString(resourceGroup().id)}'

resource acr 'Microsoft.ContainerRegistry/registries@2023-07-01' = {
  name: acrName
  location: location
  sku: { name: 'Basic' }
  properties: {
    adminUserEnabled: true
  }
}

// ── Storage Account (stores the raw uploaded PDFs) ──────────────────────────
// Storage account names must be 3–24 lowercase alphanumeric — uniqueString
// guarantees both global uniqueness and length compliance.
var storageAccountName = take('${appName}sa${uniqueString(resourceGroup().id)}', 24)
var blobContainerName = 'books'

resource storageAccount 'Microsoft.Storage/storageAccounts@2023-05-01' = {
  name: storageAccountName
  location: location
  sku: { name: 'Standard_LRS' }
  kind: 'StorageV2'
  properties: {
    minimumTlsVersion: 'TLS1_2'
    allowBlobPublicAccess: false
  }
}

resource blobService 'Microsoft.Storage/storageAccounts/blobServices@2023-05-01' = {
  parent: storageAccount
  name: 'default'
}

resource booksContainer 'Microsoft.Storage/storageAccounts/blobServices/containers@2023-05-01' = {
  parent: blobService
  name: blobContainerName
  properties: {
    publicAccess: 'None'
  }
}

// Connection string used by the ingestion service to upload blobs.
var storageConnectionString = 'DefaultEndpointsProtocol=https;AccountName=${storageAccount.name};AccountKey=${storageAccount.listKeys().keys[0].value};EndpointSuffix=${environment().suffixes.storage}'

// ── Log Analytics (required by Container Apps) ──────────────────────────────
resource logAnalytics 'Microsoft.OperationalInsights/workspaces@2022-10-01' = {
  name: '${appName}-logs'
  location: location
  properties: {
    sku: { name: 'PerGB2018' }
    retentionInDays: 30
  }
}

// ── Container Apps Environment ───────────────────────────────────────────────
resource containerAppsEnv 'Microsoft.App/managedEnvironments@2024-03-01' = {
  name: '${appName}-env'
  location: location
  properties: {
    appLogsConfiguration: {
      destination: 'log-analytics'
      logAnalyticsConfiguration: {
        customerId: logAnalytics.properties.customerId
        sharedKey: logAnalytics.listKeys().primarySharedKey
      }
    }
  }
}

// ── PostgreSQL Flexible Server (Burstable B1ms — cheapest tier) ──────────────
var postgresAdminUser = 'aibook'
var postgresDbName = 'aibook'

resource postgresServer 'Microsoft.DBforPostgreSQL/flexibleServers@2023-06-01-preview' = {
  name: '${appName}-postgres'
  location: location
  sku: {
    name: 'Standard_B1ms'
    tier: 'Burstable'
  }
  properties: {
    administratorLogin: postgresAdminUser
    administratorLoginPassword: postgresAdminPassword
    storage: { storageSizeGB: 32 }
    version: '16'
    backup: {
      backupRetentionDays: 7
      geoRedundantBackup: 'Disabled'
    }
    highAvailability: { mode: 'Disabled' }
  }
}

resource postgresDb 'Microsoft.DBforPostgreSQL/flexibleServers/databases@2023-06-01-preview' = {
  parent: postgresServer
  name: postgresDbName
}

// Allow all Azure services to reach PostgreSQL (0.0.0.0 is Azure magic for this)
resource postgresFirewall 'Microsoft.DBforPostgreSQL/flexibleServers/firewallRules@2023-06-01-preview' = {
  parent: postgresServer
  name: 'AllowAzureServices'
  properties: {
    startIpAddress: '0.0.0.0'
    endIpAddress: '0.0.0.0'
  }
}

var databaseURL = 'postgres://${postgresAdminUser}:${postgresAdminPassword}@${postgresServer.properties.fullyQualifiedDomainName}:5432/${postgresDbName}?sslmode=require'

// ── Container App (bot — external HTTP ingress for health + WhatsApp webhooks + /ingest) ────────
resource botApp 'Microsoft.App/containerApps@2024-03-01' = {
  name: '${appName}-bot'
  location: location
  properties: {
    environmentId: containerAppsEnv.id
    configuration: {
      secrets: [
        { name: 'telegram-bot-token', value: telegramBotToken }
        { name: 'discord-bot-token', value: discordBotToken }
        { name: 'azure-ai-key', value: azureAIKey }
        { name: 'database-url', value: databaseURL }
        { name: 'acr-password', value: acr.listCredentials().passwords[0].value }
        { name: 'whatsapp-access-token', value: whatsappAccessToken }
        { name: 'whatsapp-verify-token', value: whatsappVerifyToken }
        { name: 'whatsapp-app-secret', value: whatsappAppSecret }
        { name: 'ingestion-api-key', value: ingestionAPIKey }
        { name: 'storage-connection-string', value: storageConnectionString }
      ]
      registries: [
        {
          server: acr.properties.loginServer
          username: acr.listCredentials().username
          passwordSecretRef: 'acr-password'
        }
      ]
      ingress: {
        external: true
        targetPort: 8080
      }
    }
    template: {
      containers: [
        {
          name: 'bot'
          image: containerImage
          resources: {
            // Sized to handle PDF ingestion (50 MB cap, 5–6k chunks) on the same
            // pod as the messaging loops.
            cpu: json('0.5')
            memory: '1.0Gi'
          }
          env: [
            { name: 'TELEGRAM_BOT_TOKEN', secretRef: 'telegram-bot-token' }
            { name: 'DISCORD_BOT_TOKEN', secretRef: 'discord-bot-token' }
            { name: 'AZURE_AI_PROJECT_ENDPOINT', value: azureAIProjectEndpoint }
            { name: 'AZURE_AI_KEY', secretRef: 'azure-ai-key' }
            { name: 'AZURE_ROUTER_AGENT_NAME', value: azureRouterAgentName }
            { name: 'AZURE_ROUTER_AGENT_VERSION', value: azureRouterAgentVersion }
            { name: 'AZURE_QA_AGENT_NAME', value: azureQAAgentName }
            { name: 'AZURE_QA_AGENT_VERSION', value: azureQAAgentVersion }
            { name: 'DATABASE_URL', secretRef: 'database-url' }
            { name: 'ENVIRONMENT', value: 'production' }
            { name: 'LOG_LEVEL', value: 'info' }
            { name: 'WHATSAPP_ACCESS_TOKEN', secretRef: 'whatsapp-access-token' }
            { name: 'WHATSAPP_PHONE_NUMBER_ID', value: whatsappPhoneNumberID }
            { name: 'WHATSAPP_VERIFY_TOKEN', secretRef: 'whatsapp-verify-token' }
            { name: 'WHATSAPP_APP_SECRET', secretRef: 'whatsapp-app-secret' }
            { name: 'AZURE_STORAGE_CONNECTION_STRING', secretRef: 'storage-connection-string' }
            { name: 'AZURE_STORAGE_CONTAINER', value: blobContainerName }
            { name: 'INGESTION_API_KEY', secretRef: 'ingestion-api-key' }
          ]
          probes: [
            {
              type: 'Liveness'
              httpGet: {
                port: 8080
                path: '/healthz'
              }
              initialDelaySeconds: 5
              periodSeconds: 30
              failureThreshold: 3
            }
          ]
        }
      ]
      scale: {
        minReplicas: 1
        maxReplicas: 1
      }
    }
  }
}

output botAppName string = botApp.name
output botFQDN string = botApp.properties.configuration.ingress.fqdn
output postgresHost string = postgresServer.properties.fullyQualifiedDomainName
output acrLoginServer string = acr.properties.loginServer
output acrName string = acr.name
output storageAccountName string = storageAccount.name
