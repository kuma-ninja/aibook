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

@description('Azure OpenAI endpoint (e.g. https://my-resource.openai.azure.com)')
param azureOpenAIEndpoint string

@description('Azure OpenAI API key')
@secure()
param azureOpenAIKey string

@description('Azure OpenAI deployment name')
param azureOpenAIDeployment string = 'gpt-4o-mini'

@description('Azure OpenAI API version')
param azureOpenAIAPIVersion string = '2024-02-01'

@description('Container image to deploy (overridden by CD pipeline on each deploy)')
param containerImage string = 'mcr.microsoft.com/k8se/quickstart:latest'

@description('PostgreSQL admin password')
@secure()
param postgresAdminPassword string

// ── Storage Account (PDF blob storage) ──────────────────────────────────────
var storageAccountName = '${appName}${uniqueString(resourceGroup().id)}'

resource storageAccount 'Microsoft.Storage/storageAccounts@2023-01-01' = {
  name: storageAccountName
  location: location
  sku: { name: 'Standard_LRS' }
  kind: 'StorageV2'
  properties: {
    accessTier: 'Hot'
    allowBlobPublicAccess: false
    minimumTlsVersion: 'TLS1_2'
  }
}

resource blobService 'Microsoft.Storage/storageAccounts/blobServices@2023-01-01' = {
  parent: storageAccount
  name: 'default'
}

resource booksContainer 'Microsoft.Storage/storageAccounts/blobServices/containers@2023-01-01' = {
  parent: blobService
  name: 'books'
  properties: {
    publicAccess: 'None'
  }
}

var storageConnectionString = 'DefaultEndpointsProtocol=https;AccountName=${storageAccount.name};AccountKey=${storageAccount.listKeys().keys[0].value};EndpointSuffix=${environment().suffixes.storage}'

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

// ── Container App (bot — external HTTP ingress for health + WhatsApp webhooks) ────────
resource botApp 'Microsoft.App/containerApps@2024-03-01' = {
  name: '${appName}-bot'
  location: location
  properties: {
    environmentId: containerAppsEnv.id
    configuration: {
      secrets: [
        { name: 'telegram-bot-token', value: telegramBotToken }
        { name: 'discord-bot-token', value: discordBotToken }
        { name: 'azure-openai-key', value: azureOpenAIKey }
        { name: 'database-url', value: databaseURL }
        { name: 'acr-password', value: acr.listCredentials().passwords[0].value }
        { name: 'storage-connection-string', value: storageConnectionString }
        { name: 'whatsapp-access-token', value: whatsappAccessToken }
        { name: 'whatsapp-verify-token', value: whatsappVerifyToken }
        { name: 'whatsapp-app-secret', value: whatsappAppSecret }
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
            cpu: json('0.25')
            memory: '0.5Gi'
          }
          env: [
            { name: 'TELEGRAM_BOT_TOKEN', secretRef: 'telegram-bot-token' }
            { name: 'DISCORD_BOT_TOKEN', secretRef: 'discord-bot-token' }
            { name: 'AZURE_OPENAI_ENDPOINT', value: azureOpenAIEndpoint }
            { name: 'AZURE_OPENAI_KEY', secretRef: 'azure-openai-key' }
            { name: 'AZURE_OPENAI_DEPLOYMENT', value: azureOpenAIDeployment }
            { name: 'AZURE_OPENAI_API_VERSION', value: azureOpenAIAPIVersion }
            { name: 'DATABASE_URL', secretRef: 'database-url' }
            { name: 'AZURE_STORAGE_CONNECTION_STRING', secretRef: 'storage-connection-string' }
            { name: 'AZURE_STORAGE_CONTAINER', value: 'books' }
            { name: 'ENVIRONMENT', value: 'production' }
            { name: 'LOG_LEVEL', value: 'info' }
            { name: 'WHATSAPP_ACCESS_TOKEN', secretRef: 'whatsapp-access-token' }
            { name: 'WHATSAPP_PHONE_NUMBER_ID', value: whatsappPhoneNumberID }
            { name: 'WHATSAPP_VERIFY_TOKEN', secretRef: 'whatsapp-verify-token' }
            { name: 'WHATSAPP_APP_SECRET', secretRef: 'whatsapp-app-secret' }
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
output postgresHost string = postgresServer.properties.fullyQualifiedDomainName
output acrLoginServer string = acr.properties.loginServer
output acrName string = acr.name
