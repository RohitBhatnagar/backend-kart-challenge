package order

import "errors"

var ErrInValidCoupon = errors.New("invalid coupon code")
var ErrFailedToValidateCoupon = errors.New("failed to validate coupon")
