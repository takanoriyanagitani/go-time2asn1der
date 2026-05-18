package time2der

import (
	"encoding/asn1"
	"time"
)

type TimeToDer func(time.Time) ([]byte, error)

func TimeToDerGen(inp time.Time) ([]byte, error) {
	return asn1.MarshalWithParams(inp, "generalized")
}

func TimeToDerUtc(inp time.Time) ([]byte, error) {
	return asn1.MarshalWithParams(inp, "utc")
}
