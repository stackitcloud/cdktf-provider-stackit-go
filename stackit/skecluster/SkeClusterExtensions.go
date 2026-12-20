package skecluster


type SkeClusterExtensions struct {
	// Cluster access control configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/ske_cluster#acl SkeCluster#acl}
	Acl *SkeClusterExtensionsAcl `field:"optional" json:"acl" yaml:"acl"`
	// Application Load Balancer extension.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/ske_cluster#application_load_balancer SkeCluster#application_load_balancer}
	ApplicationLoadBalancer *SkeClusterExtensionsApplicationLoadBalancer `field:"optional" json:"applicationLoadBalancer" yaml:"applicationLoadBalancer"`
	// DNS extension configuration.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/ske_cluster#dns SkeCluster#dns}
	Dns *SkeClusterExtensionsDns `field:"optional" json:"dns" yaml:"dns"`
	// A single observability block as defined below.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/ske_cluster#observability SkeCluster#observability}
	Observability *SkeClusterExtensionsObservability `field:"optional" json:"observability" yaml:"observability"`
}

