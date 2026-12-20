package datastackitserviceenablement

import (
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type DataStackitServiceEnablementConfig struct {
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
	// STACKIT project ID.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/data-sources/service_enablement#project_id DataStackitServiceEnablement#project_id}
	ProjectId *string `field:"required" json:"projectId" yaml:"projectId"`
	// The identifier of the STACKIT service. Possible values are: `cloud.stackit.ske`.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/data-sources/service_enablement#service_id DataStackitServiceEnablement#service_id}
	ServiceId *string `field:"required" json:"serviceId" yaml:"serviceId"`
	// The resource region. If not defined, the provider region is used.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/data-sources/service_enablement#region DataStackitServiceEnablement#region}
	Region *string `field:"optional" json:"region" yaml:"region"`
}

