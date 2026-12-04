// Package parameter contains MoQ parameters.
package parameter

import (
	"fmt"
	"math"

	"github.com/bluenviron/mediamtx/internal/protocols/moq/varint"
	"github.com/bluenviron/mediamtx/internal/protocols/moq/version"
)

// Parameter is a parameter of a control message.
// spec:
// * draft-17, section 9.3
// * draft-18/19, section 10.2
type Parameter interface {
	isParameter()
	paramType() uint64
	unmarshal(data []byte, version version.Version) (int, error)
	marshalSize(version version.Version) int
	marshalTo(buf []byte, version version.Version) int
}

// Parameters is a list of parameters.
type Parameters []Parameter

// Unmarshal decodes parameters. Returns the number of bytes consumed.
func (p *Parameters) Unmarshal(count int, buf []byte, versio version.Version) (int, error) {
	if count < 0 || count > len(buf)/2 {
		return 0, fmt.Errorf("invalid parameter count: %d", count)
	}

	var currentType uint64
	total := 0

	for range count {
		var typeDelta varint.Varint
		n, err := typeDelta.Unmarshal(buf)
		if err != nil {
			return 0, err
		}
		buf = buf[n:]

		if uint64(typeDelta) > math.MaxUint64-currentType {
			return 0, fmt.Errorf("parameter type overflow")
		}

		total += n

		currentType += uint64(typeDelta)

		var param Parameter

		switch {
		case currentType == typeAuthorizationToken:
			param = &AuthorizationToken{}

		case currentType == typeLocationFilter:
			param = &LocationFilter{}

		case currentType == typeFillParameters:
			param = &FillParameters{}

		case currentType == typeIncludeProperties:
			param = &IncludeProperties{}

		case currentType == typeExpires && versio >= version.Draft23:
			param = &Expires{}

		case currentType == typeLargestObject && versio >= version.Draft23:
			param = &LargestObject{}

		case currentType == typePaused && versio >= version.Draft23:
			param = &Paused{}

		default:
			return 0, fmt.Errorf("unsupported parameter type: %d", currentType)
		}

		n, err = param.unmarshal(buf, versio)
		if err != nil {
			return 0, fmt.Errorf("failed to unmarshal parameter %d: %w", currentType, err)
		}
		buf = buf[n:]

		*p = append(*p, param)
		total += n
	}

	return total, nil
}

// MarshalSize returns the size of marshaled parameters.
func (p Parameters) MarshalSize(versio version.Version) int {
	n := 0
	var prevType uint64

	for _, param := range p {
		t := param.paramType()
		delta := t - prevType
		n += varint.Varint(delta).MarshalSize() + param.marshalSize(versio)
		prevType = t
	}

	return n
}

// MarshalTo encodes parameters.
func (p Parameters) MarshalTo(buf []byte, versio version.Version) int {
	n := 0
	var prevType uint64

	for _, param := range p {
		t := param.paramType()
		delta := t - prevType
		n += varint.Varint(delta).MarshalTo(buf[n:])
		n += param.marshalTo(buf[n:], versio)
		prevType = t
	}

	return n
}
