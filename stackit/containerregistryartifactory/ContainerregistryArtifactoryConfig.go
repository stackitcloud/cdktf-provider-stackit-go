package containerregistryartifactory

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type ContainerregistryArtifactoryConfig struct {
	// Experimental.
	Connection interface{} `field:"optional" json:"connection" yaml:"connection"`
	// Experimental.
	Count interface{} `field:"optional" json:"count" yaml:"count"`
	// Experimental.
	DependsOn *[]cdktf.ITerraformDependable `field:"optional" json:"dependsOn" yaml:"dependsOn"`
	// Experimental.
	ForEach cdktf.ITerraformIterator `field:"optional" json:"forEach" yaml:"forEach"`
	// Experimental.
	Lifecycle *cdktf.TerraformResourceLifecycle `field:"optional" json:"lifecycle" yaml:"lifecycle"`
	// Experimental.
	Provider cdktf.TerraformProvider `field:"optional" json:"provider" yaml:"provider"`
	// Experimental.
	Provisioners *[]interface{} `field:"optional" json:"provisioners" yaml:"provisioners"`
	// A user-chosen name to distinguish multiple STACKIT artifactories.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/containerregistry_artifactory#name ContainerregistryArtifactory#name}
	Name *string `field:"required" json:"name" yaml:"name"`
	// STACKIT project ID to which the container registry artifactory is associated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/containerregistry_artifactory#project_id ContainerregistryArtifactory#project_id}
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// Proxy configuration if this artifactory is created as a proxy-cache for an upstream registry.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/containerregistry_artifactory#proxy ContainerregistryArtifactory#proxy}
	Proxy *ContainerregistryArtifactoryProxy `field:"optional" json:"proxy" yaml:"proxy"`
	// STACKIT region where the container registry artifactory is located. If not defined, the provider default_region is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/containerregistry_artifactory#region ContainerregistryArtifactory#region}
	Region *string `field:"optional" json:"region" yaml:"region"`
}

