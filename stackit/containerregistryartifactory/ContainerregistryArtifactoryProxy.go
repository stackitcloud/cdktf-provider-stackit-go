package containerregistryartifactory


type ContainerregistryArtifactoryProxy struct {
	// Which replication adapter to use for this registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#registry_type ContainerregistryArtifactory#registry_type}
	RegistryType *string `field:"required" json:"registryType" yaml:"registryType"`
	// Upstream registry URL to proxy.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#url ContainerregistryArtifactory#url}
	Url *string `field:"required" json:"url" yaml:"url"`
	// Credentials for the upstream registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#credentials ContainerregistryArtifactory#credentials}
	Credentials *ContainerregistryArtifactoryProxyCredentials `field:"optional" json:"credentials" yaml:"credentials"`
	// Description of the upstream registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/containerregistry_artifactory#description ContainerregistryArtifactory#description}
	Description *string `field:"optional" json:"description" yaml:"description"`
}

