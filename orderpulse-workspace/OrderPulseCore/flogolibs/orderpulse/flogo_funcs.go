package orderpulse

import (
	"fmt"

	"github.com/project-flogo/core/data"
	"github.com/project-flogo/core/data/coerce"
	"github.com/project-flogo/core/data/expression/function"
)

func init() {
	_ = function.Register(&fnVerifyWebhookHMAC{})
	_ = function.Register(&fnMaskSensitiveId{})
}

type fnVerifyWebhookHMAC struct{}

func (fnVerifyWebhookHMAC) Name() string {
	return "VerifyWebhookHMAC"
}

func (fnVerifyWebhookHMAC) Sig() (paramTypes []data.Type, isVariadic bool) {
	return []data.Type{data.TypeString, data.TypeString, data.TypeString}, false
}

func (fnVerifyWebhookHMAC) Eval(params ...interface{}) (interface{}, error) {
	if len(params) < 3 {
		return nil, fmt.Errorf("VerifyWebhookHMAC requires 3 string arguments")
	}
	rawBody, err := coerce.ToString(params[0])
	if err != nil {
		return nil, err
	}
	sigHeader, err := coerce.ToString(params[1])
	if err != nil {
		return nil, err
	}
	secret, err := coerce.ToString(params[2])
	if err != nil {
		return nil, err
	}
	return VerifyWebhookHMAC(rawBody, sigHeader, secret), nil
}

type fnMaskSensitiveId struct{}

func (fnMaskSensitiveId) Name() string {
	return "MaskSensitiveId"
}

func (fnMaskSensitiveId) Sig() (paramTypes []data.Type, isVariadic bool) {
	return []data.Type{data.TypeString}, false
}

func (fnMaskSensitiveId) Eval(params ...interface{}) (interface{}, error) {
	if len(params) < 1 {
		return nil, fmt.Errorf("MaskSensitiveId requires 1 string argument")
	}
	raw, err := coerce.ToString(params[0])
	if err != nil {
		return nil, err
	}
	return MaskSensitiveId(raw), nil
}
