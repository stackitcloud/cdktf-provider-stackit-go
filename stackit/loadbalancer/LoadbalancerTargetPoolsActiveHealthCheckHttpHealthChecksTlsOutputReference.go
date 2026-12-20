package loadbalancer

import (
	_init_ "github.com/stackitcloud/cdktf-provider-stackit-go/stackit/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/stackitcloud/cdktf-provider-stackit-go/stackit/loadbalancer/internal"
	"github.com/hashicorp/terraform-cdk-go/cdktf"
)

type LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference interface {
	cdktf.ComplexObject
	// the index of the complex object in a list.
	// Experimental.
	ComplexObjectIndex() interface{}
	// Experimental.
	SetComplexObjectIndex(val interface{})
	// set to true if this item is from inside a set and needs tolist() for accessing it set to "0" for single list items.
	// Experimental.
	ComplexObjectIsFromSet() *bool
	// Experimental.
	SetComplexObjectIsFromSet(val *bool)
	// The creation stack of this resolvable which will be appended to errors thrown during resolution.
	//
	// If this returns an empty array the stack will not be attached.
	// Experimental.
	CreationStack() *[]*string
	CustomCa() *string
	SetCustomCa(val *string)
	CustomCaInput() *string
	Enabled() interface{}
	SetEnabled(val interface{})
	EnabledInput() interface{}
	// Experimental.
	Fqn() *string
	InternalValue() interface{}
	SetInternalValue(val interface{})
	SkipCertificateValidation() interface{}
	SetSkipCertificateValidation(val interface{})
	SkipCertificateValidationInput() interface{}
	// Experimental.
	TerraformAttribute() *string
	// Experimental.
	SetTerraformAttribute(val *string)
	// Experimental.
	TerraformResource() cdktf.IInterpolatingParent
	// Experimental.
	SetTerraformResource(val cdktf.IInterpolatingParent)
	// Experimental.
	ComputeFqn() *string
	// Experimental.
	GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{}
	// Experimental.
	GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable
	// Experimental.
	GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool
	// Experimental.
	GetListAttribute(terraformAttribute *string) *[]*string
	// Experimental.
	GetNumberAttribute(terraformAttribute *string) *float64
	// Experimental.
	GetNumberListAttribute(terraformAttribute *string) *[]*float64
	// Experimental.
	GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64
	// Experimental.
	GetStringAttribute(terraformAttribute *string) *string
	// Experimental.
	GetStringMapAttribute(terraformAttribute *string) *map[string]*string
	// Experimental.
	InterpolationAsList() cdktf.IResolvable
	// Experimental.
	InterpolationForAttribute(property *string) cdktf.IResolvable
	ResetCustomCa()
	ResetEnabled()
	ResetSkipCertificateValidation()
	// Produce the Token's value at resolution time.
	// Experimental.
	Resolve(_context cdktf.IResolveContext) interface{}
	// Return a string representation of this resolvable object.
	//
	// Returns a reversible string representation.
	// Experimental.
	ToString() *string
}

// The jsii proxy struct for LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference
type jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference struct {
	internal.Type__cdktfComplexObject
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ComplexObjectIndex() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"complexObjectIndex",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ComplexObjectIsFromSet() *bool {
	var returns *bool
	_jsii_.Get(
		j,
		"complexObjectIsFromSet",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) CreationStack() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"creationStack",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) CustomCa() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customCa",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) CustomCaInput() *string {
	var returns *string
	_jsii_.Get(
		j,
		"customCaInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) Enabled() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enabled",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) EnabledInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"enabledInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) Fqn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"fqn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) InternalValue() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"internalValue",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) SkipCertificateValidation() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"skipCertificateValidation",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) SkipCertificateValidationInput() interface{} {
	var returns interface{}
	_jsii_.Get(
		j,
		"skipCertificateValidationInput",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) TerraformAttribute() *string {
	var returns *string
	_jsii_.Get(
		j,
		"terraformAttribute",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) TerraformResource() cdktf.IInterpolatingParent {
	var returns cdktf.IInterpolatingParent
	_jsii_.Get(
		j,
		"terraformResource",
		&returns,
	)
	return returns
}


func NewLoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference(terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference {
	_init_.Initialize()

	if err := validateNewLoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReferenceParameters(terraformResource, terraformAttribute); err != nil {
		panic(err)
	}
	j := jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference{}

	_jsii_.Create(
		"stackit.loadbalancer.LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		&j,
	)

	return &j
}

func NewLoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference_Override(l LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference, terraformResource cdktf.IInterpolatingParent, terraformAttribute *string) {
	_init_.Initialize()

	_jsii_.Create(
		"stackit.loadbalancer.LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference",
		[]interface{}{terraformResource, terraformAttribute},
		l,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetComplexObjectIndex(val interface{}) {
	if err := j.validateSetComplexObjectIndexParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIndex",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetComplexObjectIsFromSet(val *bool) {
	if err := j.validateSetComplexObjectIsFromSetParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"complexObjectIsFromSet",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetCustomCa(val *string) {
	if err := j.validateSetCustomCaParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"customCa",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetEnabled(val interface{}) {
	if err := j.validateSetEnabledParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"enabled",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetInternalValue(val interface{}) {
	if err := j.validateSetInternalValueParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"internalValue",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetSkipCertificateValidation(val interface{}) {
	if err := j.validateSetSkipCertificateValidationParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"skipCertificateValidation",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetTerraformAttribute(val *string) {
	if err := j.validateSetTerraformAttributeParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformAttribute",
		val,
	)
}

func (j *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference)SetTerraformResource(val cdktf.IInterpolatingParent) {
	if err := j.validateSetTerraformResourceParameters(val); err != nil {
		panic(err)
	}
	_jsii_.Set(
		j,
		"terraformResource",
		val,
	)
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ComputeFqn() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"computeFqn",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetAnyMapAttribute(terraformAttribute *string) *map[string]interface{} {
	if err := l.validateGetAnyMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]interface{}

	_jsii_.Invoke(
		l,
		"getAnyMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetBooleanAttribute(terraformAttribute *string) cdktf.IResolvable {
	if err := l.validateGetBooleanAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		l,
		"getBooleanAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetBooleanMapAttribute(terraformAttribute *string) *map[string]*bool {
	if err := l.validateGetBooleanMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*bool

	_jsii_.Invoke(
		l,
		"getBooleanMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetListAttribute(terraformAttribute *string) *[]*string {
	if err := l.validateGetListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*string

	_jsii_.Invoke(
		l,
		"getListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetNumberAttribute(terraformAttribute *string) *float64 {
	if err := l.validateGetNumberAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *float64

	_jsii_.Invoke(
		l,
		"getNumberAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetNumberListAttribute(terraformAttribute *string) *[]*float64 {
	if err := l.validateGetNumberListAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *[]*float64

	_jsii_.Invoke(
		l,
		"getNumberListAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetNumberMapAttribute(terraformAttribute *string) *map[string]*float64 {
	if err := l.validateGetNumberMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*float64

	_jsii_.Invoke(
		l,
		"getNumberMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetStringAttribute(terraformAttribute *string) *string {
	if err := l.validateGetStringAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *string

	_jsii_.Invoke(
		l,
		"getStringAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) GetStringMapAttribute(terraformAttribute *string) *map[string]*string {
	if err := l.validateGetStringMapAttributeParameters(terraformAttribute); err != nil {
		panic(err)
	}
	var returns *map[string]*string

	_jsii_.Invoke(
		l,
		"getStringMapAttribute",
		[]interface{}{terraformAttribute},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) InterpolationAsList() cdktf.IResolvable {
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		l,
		"interpolationAsList",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) InterpolationForAttribute(property *string) cdktf.IResolvable {
	if err := l.validateInterpolationForAttributeParameters(property); err != nil {
		panic(err)
	}
	var returns cdktf.IResolvable

	_jsii_.Invoke(
		l,
		"interpolationForAttribute",
		[]interface{}{property},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ResetCustomCa() {
	_jsii_.InvokeVoid(
		l,
		"resetCustomCa",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ResetEnabled() {
	_jsii_.InvokeVoid(
		l,
		"resetEnabled",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ResetSkipCertificateValidation() {
	_jsii_.InvokeVoid(
		l,
		"resetSkipCertificateValidation",
		nil, // no parameters
	)
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) Resolve(_context cdktf.IResolveContext) interface{} {
	if err := l.validateResolveParameters(_context); err != nil {
		panic(err)
	}
	var returns interface{}

	_jsii_.Invoke(
		l,
		"resolve",
		[]interface{}{_context},
		&returns,
	)

	return returns
}

func (l *jsiiProxy_LoadbalancerTargetPoolsActiveHealthCheckHttpHealthChecksTlsOutputReference) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		l,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

