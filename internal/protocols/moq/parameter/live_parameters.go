package parameter

import (
	"fmt"

	"github.com/bluenviron/mediamtx/internal/protocols/moq/varint"
	"github.com/bluenviron/mediamtx/internal/protocols/moq/version"
)

const (
	typeExpires       = 0x08
	typeLargestObject = 0x09
	typePaused        = 0x11
)

// Expires is the time until a request expires, in milliseconds.
type Expires struct {
	Value uint64
}

func (*Expires) isParameter() {}

func (*Expires) paramType() uint64 { return typeExpires }

func (p *Expires) unmarshal(buf []byte, _ version.Version) (int, error) {
	var value varint.Varint
	n, err := value.Unmarshal(buf)
	if err != nil {
		return 0, err
	}
	p.Value = uint64(value)
	return n, nil
}

func (p Expires) marshalSize(_ version.Version) int {
	return varint.Varint(p.Value).MarshalSize()
}

func (p Expires) marshalTo(buf []byte, _ version.Version) int {
	return varint.Varint(p.Value).MarshalTo(buf)
}

// LargestObject is the position of the largest object known to the sender.
type LargestObject struct {
	Group  uint64
	Object uint64
}

func (*LargestObject) isParameter() {}

func (*LargestObject) paramType() uint64 { return typeLargestObject }

func (p *LargestObject) unmarshal(buf []byte, _ version.Version) (int, error) {
	var group, object varint.Varint
	n, err := group.Unmarshal(buf)
	if err != nil {
		return 0, err
	}
	size, err := object.Unmarshal(buf[n:])
	if err != nil {
		return 0, err
	}
	p.Group, p.Object = uint64(group), uint64(object)
	return n + size, nil
}

func (p LargestObject) marshalSize(_ version.Version) int {
	return varint.Varint(p.Group).MarshalSize() + varint.Varint(p.Object).MarshalSize()
}

func (p LargestObject) marshalTo(buf []byte, _ version.Version) int {
	n := varint.Varint(p.Group).MarshalTo(buf)
	return n + varint.Varint(p.Object).MarshalTo(buf[n:])
}

// Paused specifies whether a subscription is paused.
type Paused struct {
	Value bool
}

func (*Paused) isParameter() {}

func (*Paused) paramType() uint64 { return typePaused }

func (p *Paused) unmarshal(buf []byte, _ version.Version) (int, error) {
	if len(buf) == 0 || buf[0] > 1 {
		return 0, fmt.Errorf("invalid PAUSED value")
	}
	p.Value = buf[0] == 1
	return 1, nil
}

func (p Paused) marshalSize(_ version.Version) int { return 1 }

func (p Paused) marshalTo(buf []byte, _ version.Version) int {
	if p.Value {
		buf[0] = 1
	} else {
		buf[0] = 0
	}
	return 1
}
