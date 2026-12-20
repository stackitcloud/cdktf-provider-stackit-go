package loadbalancer


type LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTls struct {
	// Specifies a custom Certificate Authority (CA).
	//
	// When provided, the health check will trust certificates signed by this CA, in addition to any system-trusted CAs. `enabled` needs to be set to true and `skip_certificate_validation` to false for this option.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/loadbalancer#custom_ca Loadbalancer#custom_ca}
	CustomCa *string `field:"optional" json:"customCa" yaml:"customCa"`
	// Enable TLS for HTTP health checks.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/loadbalancer#enabled Loadbalancer#enabled}
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// Bypass certificate validation for TLS HTTP health checks. This option is insecure and meant for testing purposes only.
	//
	// Docs at Terraform Registry: {@link https://registry.terraform.io/providers/stackitcloud/stackit/0.125.1/docs/resources/loadbalancer#skip_certificate_validation Loadbalancer#skip_certificate_validation}
	SkipCertificateValidation interface{} `field:"optional" json:"skipCertificateValidation" yaml:"skipCertificateValidation"`
}

