package provider


type StackitProviderConfig struct {
	// Custom endpoint for the Application Load Balancer TLS Certificate service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#alb_certificates_custom_endpoint StackitProvider#alb_certificates_custom_endpoint}
	AlbCertificatesCustomEndpoint *string `field:"optional" json:"albCertificatesCustomEndpoint" yaml:"albCertificatesCustomEndpoint"`
	// Custom endpoint for the Application Load Balancer service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#alb_custom_endpoint StackitProvider#alb_custom_endpoint}
	AlbCustomEndpoint *string `field:"optional" json:"albCustomEndpoint" yaml:"albCustomEndpoint"`
	// Custom endpoint for the Application Load Balancer Web Application Firewall service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#alb_waf_custom_endpoint StackitProvider#alb_waf_custom_endpoint}
	AlbWafCustomEndpoint *string `field:"optional" json:"albWafCustomEndpoint" yaml:"albWafCustomEndpoint"`
	// Alias name.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#alias StackitProvider#alias}
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// Custom endpoint for the Membership service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#authorization_custom_endpoint StackitProvider#authorization_custom_endpoint}
	AuthorizationCustomEndpoint *string `field:"optional" json:"authorizationCustomEndpoint" yaml:"authorizationCustomEndpoint"`
	// Custom endpoint for the Automation service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#automation_custom_endpoint StackitProvider#automation_custom_endpoint}
	AutomationCustomEndpoint *string `field:"optional" json:"automationCustomEndpoint" yaml:"automationCustomEndpoint"`
	// Custom endpoint for the CDN service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#cdn_custom_endpoint StackitProvider#cdn_custom_endpoint}
	CdnCustomEndpoint *string `field:"optional" json:"cdnCustomEndpoint" yaml:"cdnCustomEndpoint"`
	// Custom endpoint for the Container Registry service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#container_registry_custom_endpoint StackitProvider#container_registry_custom_endpoint}
	ContainerRegistryCustomEndpoint *string `field:"optional" json:"containerRegistryCustomEndpoint" yaml:"containerRegistryCustomEndpoint"`
	// Path of JSON from where the credentials are read.
	//
	// Takes precedence over the env var `STACKIT_CREDENTIALS_PATH`. Default value is `~/.stackit/credentials.json`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#credentials_path StackitProvider#credentials_path}
	CredentialsPath *string `field:"optional" json:"credentialsPath" yaml:"credentialsPath"`
	// Region will be used as the default location for regional services.
	//
	// Not all services require a region, some are global
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#default_region StackitProvider#default_region}
	DefaultRegion *string `field:"optional" json:"defaultRegion" yaml:"defaultRegion"`
	// Custom endpoint for the DNS service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#dns_custom_endpoint StackitProvider#dns_custom_endpoint}
	DnsCustomEndpoint *string `field:"optional" json:"dnsCustomEndpoint" yaml:"dnsCustomEndpoint"`
	// Custom endpoint for the Dremio service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#dremio_custom_endpoint StackitProvider#dremio_custom_endpoint}
	DremioCustomEndpoint *string `field:"optional" json:"dremioCustomEndpoint" yaml:"dremioCustomEndpoint"`
	// Custom endpoint for the Edge Cloud service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#edgecloud_custom_endpoint StackitProvider#edgecloud_custom_endpoint}
	EdgecloudCustomEndpoint *string `field:"optional" json:"edgecloudCustomEndpoint" yaml:"edgecloudCustomEndpoint"`
	// Enable beta resources. Default is false.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#enable_beta_resources StackitProvider#enable_beta_resources}
	EnableBetaResources interface{} `field:"optional" json:"enableBetaResources" yaml:"enableBetaResources"`
	// Enables experiments.
	//
	// These are unstable features without official support. More information can be found in the README. Available Experiments: dremio, iam, network, routing-tables, vpc, ske
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#experiments StackitProvider#experiments}
	Experiments *[]*string `field:"optional" json:"experiments" yaml:"experiments"`
	// Custom endpoint for the Git service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#git_custom_endpoint StackitProvider#git_custom_endpoint}
	GitCustomEndpoint *string `field:"optional" json:"gitCustomEndpoint" yaml:"gitCustomEndpoint"`
	// Custom endpoint for the IaaS service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#iaas_custom_endpoint StackitProvider#iaas_custom_endpoint}
	IaasCustomEndpoint *string `field:"optional" json:"iaasCustomEndpoint" yaml:"iaasCustomEndpoint"`
	// Custom endpoint for the Intake service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#intake_custom_endpoint StackitProvider#intake_custom_endpoint}
	IntakeCustomEndpoint *string `field:"optional" json:"intakeCustomEndpoint" yaml:"intakeCustomEndpoint"`
	// Custom endpoint for the KMS service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#kms_custom_endpoint StackitProvider#kms_custom_endpoint}
	KmsCustomEndpoint *string `field:"optional" json:"kmsCustomEndpoint" yaml:"kmsCustomEndpoint"`
	// Custom endpoint for the Load Balancer service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#loadbalancer_custom_endpoint StackitProvider#loadbalancer_custom_endpoint}
	LoadbalancerCustomEndpoint *string `field:"optional" json:"loadbalancerCustomEndpoint" yaml:"loadbalancerCustomEndpoint"`
	// Custom endpoint for the LogMe service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#logme_custom_endpoint StackitProvider#logme_custom_endpoint}
	LogmeCustomEndpoint *string `field:"optional" json:"logmeCustomEndpoint" yaml:"logmeCustomEndpoint"`
	// Custom endpoint for the Logs service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#logs_custom_endpoint StackitProvider#logs_custom_endpoint}
	LogsCustomEndpoint *string `field:"optional" json:"logsCustomEndpoint" yaml:"logsCustomEndpoint"`
	// Custom endpoint for the MariaDB service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#mariadb_custom_endpoint StackitProvider#mariadb_custom_endpoint}
	MariadbCustomEndpoint *string `field:"optional" json:"mariadbCustomEndpoint" yaml:"mariadbCustomEndpoint"`
	// Custom endpoint for the AI Model Experiments service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#modelexperiments_custom_endpoint StackitProvider#modelexperiments_custom_endpoint}
	ModelexperimentsCustomEndpoint *string `field:"optional" json:"modelexperimentsCustomEndpoint" yaml:"modelexperimentsCustomEndpoint"`
	// Custom endpoint for the AI Model Serving service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#modelserving_custom_endpoint StackitProvider#modelserving_custom_endpoint}
	ModelservingCustomEndpoint *string `field:"optional" json:"modelservingCustomEndpoint" yaml:"modelservingCustomEndpoint"`
	// Custom endpoint for the MongoDB Flex service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#mongodbflex_custom_endpoint StackitProvider#mongodbflex_custom_endpoint}
	MongodbflexCustomEndpoint *string `field:"optional" json:"mongodbflexCustomEndpoint" yaml:"mongodbflexCustomEndpoint"`
	// Custom endpoint for the Object Storage service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#objectstorage_custom_endpoint StackitProvider#objectstorage_custom_endpoint}
	ObjectstorageCustomEndpoint *string `field:"optional" json:"objectstorageCustomEndpoint" yaml:"objectstorageCustomEndpoint"`
	// Custom endpoint for the Observability service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#observability_custom_endpoint StackitProvider#observability_custom_endpoint}
	ObservabilityCustomEndpoint *string `field:"optional" json:"observabilityCustomEndpoint" yaml:"observabilityCustomEndpoint"`
	// The bearer token for the request to the OIDC provider.
	//
	// For use when authenticating as a Service Account using OpenID Connect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#oidc_request_token StackitProvider#oidc_request_token}
	OidcRequestToken *string `field:"optional" json:"oidcRequestToken" yaml:"oidcRequestToken"`
	// The URL for the OIDC provider from which to request an ID token.
	//
	// For use when authenticating as a Service Account using OpenID Connect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#oidc_request_url StackitProvider#oidc_request_url}
	OidcRequestUrl *string `field:"optional" json:"oidcRequestUrl" yaml:"oidcRequestUrl"`
	// Custom endpoint for the OpenSearch service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#opensearch_custom_endpoint StackitProvider#opensearch_custom_endpoint}
	OpensearchCustomEndpoint *string `field:"optional" json:"opensearchCustomEndpoint" yaml:"opensearchCustomEndpoint"`
	// Custom endpoint for the PostgresFlex service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#postgresflex_custom_endpoint StackitProvider#postgresflex_custom_endpoint}
	PostgresflexCustomEndpoint *string `field:"optional" json:"postgresflexCustomEndpoint" yaml:"postgresflexCustomEndpoint"`
	// Private RSA key used for authentication, relevant for the key flow.
	//
	// It takes precedence over the private key that is included in the service account key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#private_key StackitProvider#private_key}
	PrivateKey *string `field:"optional" json:"privateKey" yaml:"privateKey"`
	// Path for the private RSA key used for authentication, relevant for the key flow.
	//
	// It takes precedence over the private key that is included in the service account key.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#private_key_path StackitProvider#private_key_path}
	PrivateKeyPath *string `field:"optional" json:"privateKeyPath" yaml:"privateKeyPath"`
	// Custom endpoint for the RabbitMQ service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#rabbitmq_custom_endpoint StackitProvider#rabbitmq_custom_endpoint}
	RabbitmqCustomEndpoint *string `field:"optional" json:"rabbitmqCustomEndpoint" yaml:"rabbitmqCustomEndpoint"`
	// Custom endpoint for the Redis service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#redis_custom_endpoint StackitProvider#redis_custom_endpoint}
	RedisCustomEndpoint *string `field:"optional" json:"redisCustomEndpoint" yaml:"redisCustomEndpoint"`
	// Custom endpoint for the Resource Manager service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#resourcemanager_custom_endpoint StackitProvider#resourcemanager_custom_endpoint}
	ResourcemanagerCustomEndpoint *string `field:"optional" json:"resourcemanagerCustomEndpoint" yaml:"resourcemanagerCustomEndpoint"`
	// Custom endpoint for the Run Command service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#run_command_custom_endpoint StackitProvider#run_command_custom_endpoint}
	RunCommandCustomEndpoint *string `field:"optional" json:"runCommandCustomEndpoint" yaml:"runCommandCustomEndpoint"`
	// Custom endpoint for the Cloud Foundry (SCF) service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#scf_custom_endpoint StackitProvider#scf_custom_endpoint}
	ScfCustomEndpoint *string `field:"optional" json:"scfCustomEndpoint" yaml:"scfCustomEndpoint"`
	// Custom endpoint for the Secrets Manager service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#secretsmanager_custom_endpoint StackitProvider#secretsmanager_custom_endpoint}
	SecretsmanagerCustomEndpoint *string `field:"optional" json:"secretsmanagerCustomEndpoint" yaml:"secretsmanagerCustomEndpoint"`
	// Custom endpoint for the Server Backup service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#server_backup_custom_endpoint StackitProvider#server_backup_custom_endpoint}
	ServerBackupCustomEndpoint *string `field:"optional" json:"serverBackupCustomEndpoint" yaml:"serverBackupCustomEndpoint"`
	// Custom endpoint for the Server Update service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#server_update_custom_endpoint StackitProvider#server_update_custom_endpoint}
	ServerUpdateCustomEndpoint *string `field:"optional" json:"serverUpdateCustomEndpoint" yaml:"serverUpdateCustomEndpoint"`
	// Custom endpoint for the Service Account service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_custom_endpoint StackitProvider#service_account_custom_endpoint}
	ServiceAccountCustomEndpoint *string `field:"optional" json:"serviceAccountCustomEndpoint" yaml:"serviceAccountCustomEndpoint"`
	// Service account email.
	//
	// It can also be set using the environment variable STACKIT_SERVICE_ACCOUNT_EMAIL. It is required if you want to use the resource manager project resource. This value is required using OpenID Connect authentication.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_email StackitProvider#service_account_email}
	ServiceAccountEmail *string `field:"optional" json:"serviceAccountEmail" yaml:"serviceAccountEmail"`
	// The OIDC ID token for use when authenticating as a Service Account using OpenID Connect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_federated_token StackitProvider#service_account_federated_token}
	ServiceAccountFederatedToken *string `field:"optional" json:"serviceAccountFederatedToken" yaml:"serviceAccountFederatedToken"`
	// Path for workload identity assertion. It can also be set using the environment variable STACKIT_FEDERATED_TOKEN_FILE.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_federated_token_path StackitProvider#service_account_federated_token_path}
	ServiceAccountFederatedTokenPath *string `field:"optional" json:"serviceAccountFederatedTokenPath" yaml:"serviceAccountFederatedTokenPath"`
	// Service account key used for authentication. If set, the key flow will be used to authenticate all operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_key StackitProvider#service_account_key}
	ServiceAccountKey *string `field:"optional" json:"serviceAccountKey" yaml:"serviceAccountKey"`
	// Path for the service account key used for authentication.
	//
	// If set, the key flow will be used to authenticate all operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_key_path StackitProvider#service_account_key_path}
	ServiceAccountKeyPath *string `field:"optional" json:"serviceAccountKeyPath" yaml:"serviceAccountKeyPath"`
	// Token used for authentication. If set, the token flow will be used to authenticate all operations.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_account_token StackitProvider#service_account_token}
	ServiceAccountToken *string `field:"optional" json:"serviceAccountToken" yaml:"serviceAccountToken"`
	// The ID of the Azure DevOps pipeline service connection.
	//
	// For use when authenticating as a Service Account using OpenID Connect.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_connection_id StackitProvider#service_connection_id}
	ServiceConnectionId *string `field:"optional" json:"serviceConnectionId" yaml:"serviceConnectionId"`
	// Custom endpoint for the Service Enablement API.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#service_enablement_custom_endpoint StackitProvider#service_enablement_custom_endpoint}
	ServiceEnablementCustomEndpoint *string `field:"optional" json:"serviceEnablementCustomEndpoint" yaml:"serviceEnablementCustomEndpoint"`
	// Custom endpoint for the Stackit Filestorage API.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#sfs_custom_endpoint StackitProvider#sfs_custom_endpoint}
	SfsCustomEndpoint *string `field:"optional" json:"sfsCustomEndpoint" yaml:"sfsCustomEndpoint"`
	// Custom endpoint for the Kubernetes Engine (SKE) service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#ske_custom_endpoint StackitProvider#ske_custom_endpoint}
	SkeCustomEndpoint *string `field:"optional" json:"skeCustomEndpoint" yaml:"skeCustomEndpoint"`
	// Custom endpoint for the SQL Server Flex service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#sqlserverflex_custom_endpoint StackitProvider#sqlserverflex_custom_endpoint}
	SqlserverflexCustomEndpoint *string `field:"optional" json:"sqlserverflexCustomEndpoint" yaml:"sqlserverflexCustomEndpoint"`
	// Custom endpoint for the Telemetry Link service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#telemetrylink_custom_endpoint StackitProvider#telemetrylink_custom_endpoint}
	TelemetrylinkCustomEndpoint *string `field:"optional" json:"telemetrylinkCustomEndpoint" yaml:"telemetrylinkCustomEndpoint"`
	// Custom endpoint for the Telemetry Router service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#telemetryrouter_custom_endpoint StackitProvider#telemetryrouter_custom_endpoint}
	TelemetryrouterCustomEndpoint *string `field:"optional" json:"telemetryrouterCustomEndpoint" yaml:"telemetryrouterCustomEndpoint"`
	// Custom endpoint for the token API, which is used to request access tokens when using the key flow.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#token_custom_endpoint StackitProvider#token_custom_endpoint}
	TokenCustomEndpoint *string `field:"optional" json:"tokenCustomEndpoint" yaml:"tokenCustomEndpoint"`
	// Enables OIDC for Authentication. This can also be sourced from the `STACKIT_USE_OIDC` Environment Variable. Defaults to `false`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#use_oidc StackitProvider#use_oidc}
	UseOidc interface{} `field:"optional" json:"useOidc" yaml:"useOidc"`
	// Custom endpoint for the Key Value Store service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#valkey_custom_endpoint StackitProvider#valkey_custom_endpoint}
	ValkeyCustomEndpoint *string `field:"optional" json:"valkeyCustomEndpoint" yaml:"valkeyCustomEndpoint"`
	// Custom endpoint for the VPN service.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs#vpn_custom_endpoint StackitProvider#vpn_custom_endpoint}
	VpnCustomEndpoint *string `field:"optional" json:"vpnCustomEndpoint" yaml:"vpnCustomEndpoint"`
}

