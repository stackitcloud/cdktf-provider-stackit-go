package datastackitcontainerregistryartifactory

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type DataStackitContainerregistryArtifactoryConfig struct {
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
	// The unique identifier of the container registry artifactory.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/data-sources/containerregistry_artifactory#artifactory_id DataStackitContainerregistryArtifactory#artifactory_id}
	ArtifactoryId *string `field:"required" json:"artifactoryId" yaml:"artifactoryId"`
	// STACKIT project ID to which the container registry artifactory is associated.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/data-sources/containerregistry_artifactory#project_id DataStackitContainerregistryArtifactory#project_id}
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// STACKIT region where the container registry artifactory is located. If not defined, the provider default_region is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/data-sources/containerregistry_artifactory#region DataStackitContainerregistryArtifactory#region}
	Region *string `field:"optional" json:"region" yaml:"region"`
}

