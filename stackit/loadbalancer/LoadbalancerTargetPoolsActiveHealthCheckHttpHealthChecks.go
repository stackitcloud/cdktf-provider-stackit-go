package loadbalancer


type LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecks struct {
	// List of HTTP status codes that indicate a healthy response.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#ok_status Loadbalancer#ok_status}
	OkStatus *[]*string `field:"required" json:"okStatus" yaml:"okStatus"`
	// Path to send the health check request to.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#path Loadbalancer#path}
	Path *string `field:"required" json:"path" yaml:"path"`
	// TLS configuration for HTTP health checks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.0/docs/resources/loadbalancer#tls Loadbalancer#tls}
	Tls *LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTls `field:"optional" json:"tls" yaml:"tls"`
}

