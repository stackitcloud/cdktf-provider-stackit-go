package loadbalancer


type LoadbalancerOptions struct {
	// Enable per-request access logs on the Load Balancer. Defaults to false.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#access_logs Loadbalancer#access_logs}
	AccessLogs interface{} `field:"optional" json:"accessLogs" yaml:"accessLogs"`
	// Load Balancer is accessible only from an IP address in this range.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#acl Loadbalancer#acl}
	Acl *[]*string `field:"optional" json:"acl" yaml:"acl"`
	// This option automates the handling of the external IP address for a Load Balancer.
	//
	// If set to true a new IP address will be automatically created. It will also be automatically deleted when the Load Balancer is deleted.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#ephemeral_address Loadbalancer#ephemeral_address}
	EphemeralAddress interface{} `field:"optional" json:"ephemeralAddress" yaml:"ephemeralAddress"`
	// We offer Load Balancer metrics observability via ARGUS or external solutions. Not changeable after creation.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#observability Loadbalancer#observability}
	Observability *LoadbalancerOptionsObservability `field:"optional" json:"observability" yaml:"observability"`
	// If true, Load Balancer is accessible only via a private network IP address.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#private_network_only Loadbalancer#private_network_only}
	PrivateNetworkOnly interface{} `field:"optional" json:"privateNetworkOnly" yaml:"privateNetworkOnly"`
}

