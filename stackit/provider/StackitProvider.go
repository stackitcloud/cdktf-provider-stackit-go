package provider

import (
	_init_ "github.com/stackitcloud/cdktf-provider-stackit-go/stackit/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/stackitcloud/cdktf-provider-stackit-go/stackit/provider/internal"
	"github.com/aws/constructs-go/constructs/v10"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

// Represents a {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs stackit}.
type StackitProvider interface {
	cdktf.TerraformProvider
	AlbCertificatesCustomEndpoint() *string
	SetAlbCertificatesCustomEndpoint(val *string)
	AlbCertificatesCustomEndpointInput() *string
	AlbCustomEndpoint() *string
	SetAlbCustomEndpoint(val *string)
	AlbCustomEndpointInput() *string
	AlbWafCustomEndpoint() *string
	SetAlbWafCustomEndpoint(val *string)
	AlbWafCustomEndpointInput() *string
	Alias() *string
	SetAlias(val *string)
	AliasInput() *string
	AuthorizationCustomEndpoint() *string
	SetAuthorizationCustomEndpoint(val *string)
	AuthorizationCustomEndpointInput() *string
	AutomationCustomEndpoint() *string
	SetAutomationCustomEndpoint(val *string)
	AutomationCustomEndpointInput() *string
	// Experimental.
	CdktfStack() cdktf.TerraformStack
	CdnCustomEndpoint() *string
	SetCdnCustomEndpoint(val *string)
	CdnCustomEndpointInput() *string
	// Experimental.
	ConstructNodeMetadata() *map[string]interface{}
	ContainerRegistryCustomEndpoint() *string
	SetContainerRegistryCustomEndpoint(val *string)
	ContainerRegistryCustomEndpointInput() *string
	CredentialsPath() *string
	SetCredentialsPath(val *string)
	CredentialsPathInput() *string
	DefaultRegion() *string
	SetDefaultRegion(val *string)
	DefaultRegionInput() *string
	DnsCustomEndpoint() *string
	SetDnsCustomEndpoint(val *string)
	DnsCustomEndpointInput() *string
	DremioCustomEndpoint() *string
	SetDremioCustomEndpoint(val *string)
	DremioCustomEndpointInput() *string
	EdgecloudCustomEndpoint() *string
	SetEdgecloudCustomEndpoint(val *string)
	EdgecloudCustomEndpointInput() *string
	EnableBetaResources() interface{}
	SetEnableBetaResources(val interface{})
	EnableBetaResourcesInput() interface{}
	Experiments() *[]*string
	SetExperiments(val *[]*string)
	ExperimentsInput() *[]*string
	// Experimental.
	Fqn() *string
	// Experimental.
	FriendlyUniqueId() *string
	GitCustomEndpoint() *string
	SetGitCustomEndpoint(val *string)
	GitCustomEndpointInput() *string
	IaasCustomEndpoint() *string
	SetIaasCustomEndpoint(val *string)
	IaasCustomEndpointInput() *string
	IntakeCustomEndpoint() *string
	SetIntakeCustomEndpoint(val *string)
	IntakeCustomEndpointInput() *string
	KmsCustomEndpoint() *string
	SetKmsCustomEndpoint(val *string)
	KmsCustomEndpointInput() *string
	LoadbalancerCustomEndpoint() *string
	SetLoadbalancerCustomEndpoint(val *string)
	LoadbalancerCustomEndpointInput() *string
	LogmeCustomEndpoint() *string
	SetLogmeCustomEndpoint(val *string)
	LogmeCustomEndpointInput() *string
	LogsCustomEndpoint() *string
	SetLogsCustomEndpoint(val *string)
	LogsCustomEndpointInput() *string
	MariadbCustomEndpoint() *string
	SetMariadbCustomEndpoint(val *string)
	MariadbCustomEndpointInput() *string
	// Experimental.
	MetaAttributes() *map[string]interface{}
	ModelexperimentsCustomEndpoint() *string
	SetModelexperimentsCustomEndpoint(val *string)
	ModelexperimentsCustomEndpointInput() *string
	ModelservingCustomEndpoint() *string
	SetModelservingCustomEndpoint(val *string)
	ModelservingCustomEndpointInput() *string
	MongodbflexCustomEndpoint() *string
	SetMongodbflexCustomEndpoint(val *string)
	MongodbflexCustomEndpointInput() *string
	// The tree node.
	Node() constructs.Node
	ObjectstorageCustomEndpoint() *string
	SetObjectstorageCustomEndpoint(val *string)
	ObjectstorageCustomEndpointInput() *string
	ObservabilityCustomEndpoint() *string
	SetObservabilityCustomEndpoint(val *string)
	ObservabilityCustomEndpointInput() *string
	OidcRequestToken() *string
	SetOidcRequestToken(val *string)
	OidcRequestTokenInput() *string
	OidcRequestUrl() *string
	SetOidcRequestUrl(val *string)
	OidcRequestUrlInput() *string
	OpensearchCustomEndpoint() *string
	SetOpensearchCustomEndpoint(val *string)
	OpensearchCustomEndpointInput() *string
	PostgresflexCustomEndpoint() *string
	SetPostgresflexCustomEndpoint(val *string)
	PostgresflexCustomEndpointInput() *string
	PrivateKey() *string
	SetPrivateKey(val *string)
	PrivateKeyInput() *string
	PrivateKeyPath() *string
	SetPrivateKeyPath(val *string)
	PrivateKeyPathInput() *string
	RabbitmqCustomEndpoint() *string
	SetRabbitmqCustomEndpoint(val *string)
	RabbitmqCustomEndpointInput() *string
	// Experimental.
	RawOverrides() interface{}
	RedisCustomEndpoint() *string
	SetRedisCustomEndpoint(val *string)
	RedisCustomEndpointInput() *string
	ResourcemanagerCustomEndpoint() *string
	SetResourcemanagerCustomEndpoint(val *string)
	ResourcemanagerCustomEndpointInput() *string
	RunCommandCustomEndpoint() *string
	SetRunCommandCustomEndpoint(val *string)
	RunCommandCustomEndpointInput() *string
	ScfCustomEndpoint() *string
	SetScfCustomEndpoint(val *string)
	ScfCustomEndpointInput() *string
	SecretsmanagerCustomEndpoint() *string
	SetSecretsmanagerCustomEndpoint(val *string)
	SecretsmanagerCustomEndpointInput() *string
	ServerBackupCustomEndpoint() *string
	SetServerBackupCustomEndpoint(val *string)
	ServerBackupCustomEndpointInput() *string
	ServerUpdateCustomEndpoint() *string
	SetServerUpdateCustomEndpoint(val *string)
	ServerUpdateCustomEndpointInput() *string
	ServiceAccountCustomEndpoint() *string
	SetServiceAccountCustomEndpoint(val *string)
	ServiceAccountCustomEndpointInput() *string
	ServiceAccountEmail() *string
	SetServiceAccountEmail(val *string)
	ServiceAccountEmailInput() *string
	ServiceAccountFederatedToken() *string
	SetServiceAccountFederatedToken(val *string)
	ServiceAccountFederatedTokenInput() *string
	ServiceAccountFederatedTokenPath() *string
	SetServiceAccountFederatedTokenPath(val *string)
	ServiceAccountFederatedTokenPathInput() *string
	ServiceAccountKey() *string
	SetServiceAccountKey(val *string)
	ServiceAccountKeyInput() *string
	ServiceAccountKeyPath() *string
	SetServiceAccountKeyPath(val *string)
	ServiceAccountKeyPathInput() *string
	ServiceAccountToken() *string
	SetServiceAccountToken(val *string)
	ServiceAccountTokenInput() *string
	ServiceConnectionId() *string
	SetServiceConnectionId(val *string)
	ServiceConnectionIdInput() *string
	ServiceEnablementCustomEndpoint() *string
	SetServiceEnablementCustomEndpoint(val *string)
	ServiceEnablementCustomEndpointInput() *string
	SfsCustomEndpoint() *string
	SetSfsCustomEndpoint(val *string)
	SfsCustomEndpointInput() *string
	SkeCustomEndpoint() *string
	SetSkeCustomEndpoint(val *string)
	SkeCustomEndpointInput() *string
	SqlserverflexCustomEndpoint() *string
	SetSqlserverflexCustomEndpoint(val *string)
	SqlserverflexCustomEndpointInput() *string
	TelemetrylinkCustomEndpoint() *string
	SetTelemetrylinkCustomEndpoint(val *string)
	TelemetrylinkCustomEndpointInput() *string
	TelemetryrouterCustomEndpoint() *string
	SetTelemetryrouterCustomEndpoint(val *string)
	TelemetryrouterCustomEndpointInput() *string
	// Experimental.
	TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata
	// Experimental.
	TerraformProviderSource() *string
	// Experimental.
	TerraformResourceType() *string
	TokenCustomEndpoint() *string
	SetTokenCustomEndpoint(val *string)
	TokenCustomEndpointInput() *string
	UseOidc() interface{}
	SetUseOidc(val interface{})
	UseOidcInput() interface{}
	ValkeyCustomEndpoint() *string
	SetValkeyCustomEndpoint(val *string)
	ValkeyCustomEndpointInput() *string
	VpnCustomEndpoint() *string
	SetVpnCustomEndpoint(val *string)
	VpnCustomEndpointInput() *string
	// Experimental.
	AddOverride(path *string, value interface{})
	// Overrides the auto-generated logical ID with a specific ID.
	// Experimental.
	OverrideLogicalId(newLogicalId *string)
	ResetAlbCertificatesCustomEndpoint()
	ResetAlbCustomEndpoint()
	ResetAlbWafCustomEndpoint()
	ResetAlias()
	ResetAuthorizationCustomEndpoint()
	ResetAutomationCustomEndpoint()
	ResetCdnCustomEndpoint()
	ResetContainerRegistryCustomEndpoint()
	ResetCredentialsPath()
	ResetDefaultRegion()
	ResetDnsCustomEndpoint()
	ResetDremioCustomEndpoint()
	ResetEdgecloudCustomEndpoint()
	ResetEnableBetaResources()
	ResetExperiments()
	ResetGitCustomEndpoint()
	ResetIaasCustomEndpoint()
	ResetIntakeCustomEndpoint()
	ResetKmsCustomEndpoint()
	ResetLoadbalancerCustomEndpoint()
	ResetLogmeCustomEndpoint()
	ResetLogsCustomEndpoint()
	ResetMariadbCustomEndpoint()
	ResetModelexperimentsCustomEndpoint()
	ResetModelservingCustomEndpoint()
	ResetMongodbflexCustomEndpoint()
	ResetObjectstorageCustomEndpoint()
	ResetObservabilityCustomEndpoint()
	ResetOidcRequestToken()
	ResetOidcRequestUrl()
	ResetOpensearchCustomEndpoint()
	// Resets a previously passed logical Id to use the auto-generated logical id again.
	// Experimental.
	ResetOverrideLogicalId()
	ResetPostgresflexCustomEndpoint()
	ResetPrivateKey()
	ResetPrivateKeyPath()
	ResetRabbitmqCustomEndpoint()
	ResetRedisCustomEndpoint()
	ResetResourcemanagerCustomEndpoint()
	ResetRunCommandCustomEndpoint()
	ResetScfCustomEndpoint()
	ResetSecretsmanagerCustomEndpoint()
	ResetServerBackupCustomEndpoint()
	ResetServerUpdateCustomEndpoint()
	ResetServiceAccountCustomEndpoint()
	ResetServiceAccountEmail()
	ResetServiceAccountFederatedToken()
	ResetServiceAccountFederatedTokenPath()
	ResetServiceAccountKey()
	ResetServiceAccountKeyPath()
	ResetServiceAccountToken()
	ResetServiceConnectionId()
	ResetServiceEnablementCustomEndpoint()
	ResetSfsCustomEndpoint()
	ResetSkeCustomEndpoint()
	ResetSqlserverflexCustomEndpoint()
	ResetTelemetrylinkCustomEndpoint()
	ResetTelemetryrouterCustomEndpoint()
	ResetTokenCustomEndpoint()
	ResetUseOidc()
	ResetValkeyCustomEndpoint()
	ResetVpnCustomEndpoint()
	SynthesizeAttributes() *map[string]interface{}
	SynthesizeHclAttributes() *map[string]interface{}
	// Experimental.
	ToHclTerraform() interface{}
	// Experimental.
	ToMetadata() interface{}
	// Returns a string representation of this construct.
	ToString() *string
	// Adds this resource to the terraform JSON output.
	// Experimental.
	ToTerraform() interface{}
}

// The jsii proxy struct for StackitProvider
type jsiiProxy_StackitProvider struct {
	internal.Type__cdktfTerraformProvider
}

func (j *jsiiProxy_StackitProvider) AlbCertificatesCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"albCertificatesCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AlbCertificatesCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"albCertificatesCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AlbCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"albCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AlbCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"albCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AlbWafCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"albWafCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AlbWafCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"albWafCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) Alias() *string {
	var returns *string
	_jsii_.Get(
		j,
		"alias",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AliasInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"aliasInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AuthorizationCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authorizationCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AuthorizationCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"authorizationCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AutomationCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"automationCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) AutomationCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"automationCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) CdktfStack() cdktf.TerraformStack {
	var returns cdktf.TerraformStack
	_jsii_.Get(
		j,
		"cdktfStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) CdnCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cdnCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) CdnCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"cdnCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ConstructNodeMetadata() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"constructNodeMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ContainerRegistryCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"containerRegistryCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ContainerRegistryCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"containerRegistryCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) CredentialsPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"credentialsPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) CredentialsPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"credentialsPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) DefaultRegion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultRegion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) DefaultRegionInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"defaultRegionInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) DnsCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dnsCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) DnsCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dnsCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) DremioCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dremioCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) DremioCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"dremioCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) EdgecloudCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"edgecloudCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) EdgecloudCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"edgecloudCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) EnableBetaResources() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enableBetaResources",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) EnableBetaResourcesInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enableBetaResourcesInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) Experiments() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"experiments",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ExperimentsInput() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"experimentsInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) FriendlyUniqueId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"friendlyUniqueId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) GitCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"gitCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) GitCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"gitCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) IaasCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"iaasCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) IaasCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"iaasCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) IntakeCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"intakeCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) IntakeCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"intakeCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) KmsCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"kmsCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) KmsCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"kmsCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) LoadbalancerCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"loadbalancerCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) LoadbalancerCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"loadbalancerCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) LogmeCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logmeCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) LogmeCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logmeCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) LogsCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logsCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) LogsCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"logsCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) MariadbCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mariadbCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) MariadbCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mariadbCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) MetaAttributes() *map[string]interface{} {
	var returns *map[string]interface{}
	_jsii_.Get(
		j,
		"metaAttributes",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ModelexperimentsCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelexperimentsCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ModelexperimentsCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelexperimentsCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ModelservingCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelservingCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ModelservingCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"modelservingCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) MongodbflexCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mongodbflexCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) MongodbflexCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"mongodbflexCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ObjectstorageCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"objectstorageCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ObjectstorageCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"objectstorageCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ObservabilityCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"observabilityCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ObservabilityCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"observabilityCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) OidcRequestToken() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oidcRequestToken",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) OidcRequestTokenInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oidcRequestTokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) OidcRequestUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oidcRequestUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) OidcRequestUrlInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"oidcRequestUrlInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) OpensearchCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"opensearchCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) OpensearchCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"opensearchCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) PostgresflexCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"postgresflexCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) PostgresflexCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"postgresflexCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) PrivateKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) PrivateKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) PrivateKeyPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) PrivateKeyPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"privateKeyPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RabbitmqCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"rabbitmqCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RabbitmqCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"rabbitmqCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RawOverrides() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"rawOverrides",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RedisCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"redisCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RedisCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"redisCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ResourcemanagerCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourcemanagerCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ResourcemanagerCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"resourcemanagerCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RunCommandCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runCommandCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) RunCommandCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"runCommandCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ScfCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scfCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ScfCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"scfCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SecretsmanagerCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"secretsmanagerCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SecretsmanagerCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"secretsmanagerCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServerBackupCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverBackupCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServerBackupCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverBackupCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServerUpdateCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverUpdateCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServerUpdateCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serverUpdateCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountEmail() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountEmail",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountEmailInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountEmailInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountFederatedToken() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountFederatedToken",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountFederatedTokenInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountFederatedTokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountFederatedTokenPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountFederatedTokenPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountFederatedTokenPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountFederatedTokenPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountKey() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountKeyInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountKeyInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountKeyPath() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountKeyPath",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountKeyPathInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountKeyPathInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountToken() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountToken",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceAccountTokenInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceAccountTokenInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceConnectionId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceConnectionId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceConnectionIdInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceConnectionIdInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceEnablementCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceEnablementCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ServiceEnablementCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"serviceEnablementCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SfsCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sfsCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SfsCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sfsCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SkeCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"skeCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SkeCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"skeCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SqlserverflexCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlserverflexCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) SqlserverflexCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"sqlserverflexCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TelemetrylinkCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"telemetrylinkCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TelemetrylinkCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"telemetrylinkCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TelemetryrouterCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"telemetryrouterCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TelemetryrouterCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"telemetryrouterCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TerraformGeneratorMetadata() *cdktf.TerraformProviderGeneratorMetadata {
	var returns *cdktf.TerraformProviderGeneratorMetadata
	_jsii_.Get(
		j,
		"terraformGeneratorMetadata",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TerraformProviderSource() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformProviderSource",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TerraformResourceType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformResourceType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TokenCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) TokenCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"tokenCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) UseOidc() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"useOidc",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) UseOidcInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"useOidcInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ValkeyCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"valkeyCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) ValkeyCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"valkeyCustomEndpointInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) VpnCustomEndpoint() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vpnCustomEndpoint",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_StackitProvider) VpnCustomEndpointInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"vpnCustomEndpointInput",
		&returns,
	)
	return returns
}


// Create a new {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs stackit} Resource.
func NewStackitProvider(scope constructs.Construct, id *string, config *StackitProviderConfig) StackitProvider {
	_init_.Initialize()

	if err := validateNewStackitProviderParameters(scope, id, config); err != nil {
		panic(err)
	}
	j := jsiiProxy_StackitProvider{}

	_jsii_.Create(
		"stackit.provider.StackitProvider",
		[]interface{}{scope, id, config},
		&j,
	)

	return &j
}

// Create a new {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs stackit} Resource.
func NewStackitProvider_Override(s StackitProvider, scope constructs.Construct, id *string, config *StackitProviderConfig) {
	_init_.Initialize()

	_jsii_.Create(
		"stackit.provider.StackitProvider",
		[]interface{}{scope, id, config},
		s,
	)
}

func (j *jsiiProxy_StackitProvider)SetAlbCertificatesCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"albCertificatesCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetAlbCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"albCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetAlbWafCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"albWafCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetAlias(val *string) {
	_jsii_.Set(
		j,
		"alias",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetAuthorizationCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"authorizationCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetAutomationCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"automationCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetCdnCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"cdnCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetContainerRegistryCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"containerRegistryCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetCredentialsPath(val *string) {
	_jsii_.Set(
		j,
		"credentialsPath",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetDefaultRegion(val *string) {
	_jsii_.Set(
		j,
		"defaultRegion",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetDnsCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"dnsCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetDremioCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"dremioCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetEdgecloudCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"edgecloudCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetEnableBetaResources(val interface{}) {
	if err := j.validateSetEnableBetaResourcesParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enableBetaResources",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetExperiments(val *[]*string) {
	_jsii_.Set(
		j,
		"experiments",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetGitCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"gitCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetIaasCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"iaasCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetIntakeCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"intakeCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetKmsCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"kmsCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetLoadbalancerCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"loadbalancerCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetLogmeCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"logmeCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetLogsCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"logsCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetMariadbCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"mariadbCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetModelexperimentsCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"modelexperimentsCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetModelservingCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"modelservingCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetMongodbflexCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"mongodbflexCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetObjectstorageCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"objectstorageCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetObservabilityCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"observabilityCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetOidcRequestToken(val *string) {
	_jsii_.Set(
		j,
		"oidcRequestToken",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetOidcRequestUrl(val *string) {
	_jsii_.Set(
		j,
		"oidcRequestUrl",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetOpensearchCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"opensearchCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetPostgresflexCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"postgresflexCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetPrivateKey(val *string) {
	_jsii_.Set(
		j,
		"privateKey",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetPrivateKeyPath(val *string) {
	_jsii_.Set(
		j,
		"privateKeyPath",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetRabbitmqCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"rabbitmqCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetRedisCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"redisCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetResourcemanagerCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"resourcemanagerCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetRunCommandCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"runCommandCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetScfCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"scfCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetSecretsmanagerCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"secretsmanagerCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServerBackupCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"serverBackupCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServerUpdateCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"serverUpdateCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountEmail(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountEmail",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountFederatedToken(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountFederatedToken",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountFederatedTokenPath(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountFederatedTokenPath",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountKey(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountKey",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountKeyPath(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountKeyPath",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceAccountToken(val *string) {
	_jsii_.Set(
		j,
		"serviceAccountToken",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceConnectionId(val *string) {
	_jsii_.Set(
		j,
		"serviceConnectionId",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetServiceEnablementCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"serviceEnablementCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetSfsCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"sfsCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetSkeCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"skeCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetSqlserverflexCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"sqlserverflexCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetTelemetrylinkCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"telemetrylinkCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetTelemetryrouterCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"telemetryrouterCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetTokenCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"tokenCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetUseOidc(val interface{}) {
	if err := j.validateSetUseOidcParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"useOidc",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetValkeyCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"valkeyCustomEndpoint",
		val,
	)
}

func (j *jsiiProxy_StackitProvider)SetVpnCustomEndpoint(val *string) {
	_jsii_.Set(
		j,
		"vpnCustomEndpoint",
		val,
	)
}

// Generates CDKTF code for importing a StackitProvider resource upon running "cdktf plan <stack-name>".
func StackitProvider_GenerateConfigForImport(scope constructs.Construct, importToId *string, importFromId *string, provider cdktf.TerraformProvider) cdktf.ImportableResource {
	_init_.Initialize()

	if err := validateStackitProvider_GenerateConfigForImportParameters(scope, importToId, importFromId); err != nil {
		panic(err)
	}
	var returns cdktf.ImportableResource

	_jsii_.StaticInvoke(
		"stackit.provider.StackitProvider",
		"generateConfigForImport",
		[]interface{}{scope, importToId, importFromId, provider},
		&returns,
	)

	return returns
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
func StackitProvider_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStackitProvider_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"stackit.provider.StackitProvider",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func StackitProvider_IsTerraformElement(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStackitProvider_IsTerraformElementParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"stackit.provider.StackitProvider",
		"isTerraformElement",
		[]interface{}{x},
		&returns,
	)

	return returns
}

// Experimental.
func StackitProvider_IsTerraformProvider(x interface{}) *bool {
	_init_.Initialize()

	if err := validateStackitProvider_IsTerraformProviderParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"stackit.provider.StackitProvider",
		"isTerraformProvider",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func StackitProvider_TfResourceType() *string {
	_init_.Initialize()
	var returns *string
	_jsii_.StaticGet(
		"stackit.provider.StackitProvider",
		"tfResourceType",
		&returns,
	)
	return returns
}

func (s *jsiiProxy_StackitProvider) AddOverride(path *string, value interface{}) {
	if err := s.validateAddOverrideParameters(path, value); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"addOverride",
		[]interface{}{path, value},
	)
}

func (s *jsiiProxy_StackitProvider) OverrideLogicalId(newLogicalId *string) {
	if err := s.validateOverrideLogicalIdParameters(newLogicalId); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		s,
		"overrideLogicalId",
		[]interface{}{newLogicalId},
	)
}

func (s *jsiiProxy_StackitProvider) ResetAlbCertificatesCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetAlbCertificatesCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetAlbCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetAlbCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetAlbWafCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetAlbWafCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetAlias() {
	_jsii_.InvokeVoid(
		s,
		"resetAlias",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetAuthorizationCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetAuthorizationCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetAutomationCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetAutomationCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetCdnCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetCdnCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetContainerRegistryCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetContainerRegistryCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetCredentialsPath() {
	_jsii_.InvokeVoid(
		s,
		"resetCredentialsPath",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetDefaultRegion() {
	_jsii_.InvokeVoid(
		s,
		"resetDefaultRegion",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetDnsCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetDnsCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetDremioCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetDremioCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetEdgecloudCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetEdgecloudCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetEnableBetaResources() {
	_jsii_.InvokeVoid(
		s,
		"resetEnableBetaResources",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetExperiments() {
	_jsii_.InvokeVoid(
		s,
		"resetExperiments",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetGitCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetGitCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetIaasCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetIaasCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetIntakeCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetIntakeCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetKmsCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetKmsCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetLoadbalancerCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetLoadbalancerCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetLogmeCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetLogmeCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetLogsCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetLogsCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetMariadbCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetMariadbCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetModelexperimentsCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetModelexperimentsCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetModelservingCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetModelservingCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetMongodbflexCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetMongodbflexCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetObjectstorageCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetObjectstorageCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetObservabilityCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetObservabilityCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetOidcRequestToken() {
	_jsii_.InvokeVoid(
		s,
		"resetOidcRequestToken",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetOidcRequestUrl() {
	_jsii_.InvokeVoid(
		s,
		"resetOidcRequestUrl",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetOpensearchCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetOpensearchCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetOverrideLogicalId() {
	_jsii_.InvokeVoid(
		s,
		"resetOverrideLogicalId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetPostgresflexCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetPostgresflexCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetPrivateKey() {
	_jsii_.InvokeVoid(
		s,
		"resetPrivateKey",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetPrivateKeyPath() {
	_jsii_.InvokeVoid(
		s,
		"resetPrivateKeyPath",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetRabbitmqCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetRabbitmqCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetRedisCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetRedisCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetResourcemanagerCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetResourcemanagerCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetRunCommandCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetRunCommandCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetScfCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetScfCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetSecretsmanagerCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetSecretsmanagerCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServerBackupCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetServerBackupCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServerUpdateCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetServerUpdateCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountEmail() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountEmail",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountFederatedToken() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountFederatedToken",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountFederatedTokenPath() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountFederatedTokenPath",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountKey() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountKey",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountKeyPath() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountKeyPath",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceAccountToken() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceAccountToken",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceConnectionId() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceConnectionId",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetServiceEnablementCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetServiceEnablementCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetSfsCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetSfsCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetSkeCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetSkeCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetSqlserverflexCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetSqlserverflexCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetTelemetrylinkCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetTelemetrylinkCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetTelemetryrouterCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetTelemetryrouterCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetTokenCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetTokenCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetUseOidc() {
	_jsii_.InvokeVoid(
		s,
		"resetUseOidc",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetValkeyCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetValkeyCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) ResetVpnCustomEndpoint() {
	_jsii_.InvokeVoid(
		s,
		"resetVpnCustomEndpoint",
		nil, // no parameters
	)
}

func (s *jsiiProxy_StackitProvider) SynthesizeAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StackitProvider) SynthesizeHclAttributes() *map[string]interface{} {
	var returns *map[string]interface{}

	_jsii_.Invoke(
		s,
		"synthesizeHclAttributes",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StackitProvider) ToHclTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toHclTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StackitProvider) ToMetadata() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toMetadata",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StackitProvider) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		s,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (s *jsiiProxy_StackitProvider) ToTerraform() interface{} {
	var returns interface{}

	_jsii_.Invoke(
		s,
		"toTerraform",
		nil, // no parameters
		&returns,
	)

	return returns
}

