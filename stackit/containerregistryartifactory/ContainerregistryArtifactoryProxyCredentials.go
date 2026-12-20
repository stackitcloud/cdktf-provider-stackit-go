package containerregistryartifactory


type ContainerregistryArtifactoryProxyCredentials struct {
	// Access key or username for the upstream registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#access_key ContainerregistryArtifactory#access_key}
	AccessKey *string `field:"required" json:"accessKey" yaml:"accessKey"`
	// Access secret or password for the upstream registry. Write-only argument `access_secret_wo` should be preferred.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#access_secret ContainerregistryArtifactory#access_secret}
	AccessSecret *string `field:"optional" json:"accessSecret" yaml:"accessSecret"`
	// Write-only access secret or password for the upstream registry - never stored in state and never returned by the API.
	//
	// To rotate the secret, update this value AND increment `access_secret_wo_version`. Changing this field alone will NOT trigger an update.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#access_secret_wo ContainerregistryArtifactory#access_secret_wo}
	AccessSecretWo *string `field:"optional" json:"accessSecretWo" yaml:"accessSecretWo"`
	// User-managed rotation counter for `access_secret_wo`. Must be incremented every time `access_secret_wo` is updated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#access_secret_wo_version ContainerregistryArtifactory#access_secret_wo_version}
	AccessSecretWoVersion *float64 `field:"optional" json:"accessSecretWoVersion" yaml:"accessSecretWoVersion"`
}

