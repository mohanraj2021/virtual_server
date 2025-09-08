package customValidator

import "github.com/go-playground/validator/v10"

var ValidRegions = map[string]struct{}{
	"ap-south-1":   {},
	"eu-central-1": {},
	"us-east-1":    {},
	"us-west-2":    {},
}

var ValidType = map[string]struct{}{
	"t2.micro":  {},
	"t2.small":  {},
	"t2.medium": {},
	"m5.large":  {},
	"c5.xlarge": {},
}

func RegionValidator(fl validator.FieldLevel) bool {
	_, ok := ValidRegions[fl.Field().String()]
	return ok
}

func TypeValidator(fl validator.FieldLevel) bool {
	_, ok := ValidType[fl.Field().String()]
	return ok
}
