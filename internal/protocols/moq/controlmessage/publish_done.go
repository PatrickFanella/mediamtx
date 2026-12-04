package controlmessage

import (
	"fmt"

	"github.com/bluenviron/mediamtx/internal/protocols/moq/varint"
	"github.com/bluenviron/mediamtx/internal/protocols/moq/version"
)

const typePublishDone varint.Varint = 0x0B

// PublishDoneStatusCode is the reason a subscription ended.
type PublishDoneStatusCode uint64

// PublishDoneStatusTrackEnded indicates that the track has finished.
const PublishDoneStatusTrackEnded PublishDoneStatusCode = 0x02

// PublishDone is the PUBLISH_DONE control message.
type PublishDone struct {
	StatusCode  PublishDoneStatusCode
	StreamCount uint64
	Reason      string
}

func (PublishDone) messageType() varint.Varint { return typePublishDone }

func (m PublishDone) String() string {
	return fmt.Sprintf("PUBLISH_DONE statusCode=%d streamCount=%d reason=%s", m.StatusCode, m.StreamCount, m.Reason)
}

func (m *PublishDone) unmarshal(buf []byte, versio version.Version) error {
	var status, count varint.Varint
	n, err := status.Unmarshal(buf)
	if err != nil {
		return err
	}
	buf = buf[n:]
	n, err = count.Unmarshal(buf)
	if err != nil {
		return err
	}
	buf = buf[n:]

	reason, n, err := unmarshalReason(buf, versio)
	if err != nil {
		return err
	}
	if n != len(buf) {
		return fmt.Errorf("unexpected bytes after PUBLISH_DONE reason phrase")
	}

	m.StatusCode = PublishDoneStatusCode(status)
	m.StreamCount = uint64(count)
	m.Reason = reason
	return nil
}

func (m PublishDone) marshalBodySize(_ version.Version) int {
	return varint.Varint(m.StatusCode).MarshalSize() + varint.Varint(m.StreamCount).MarshalSize() +
		varint.Varint(len(m.Reason)).MarshalSize() + len(m.Reason)
}

func (m PublishDone) marshalBodyTo(buf []byte, _ version.Version) {
	n := varint.Varint(m.StatusCode).MarshalTo(buf)
	n += varint.Varint(m.StreamCount).MarshalTo(buf[n:])
	n += varint.Varint(len(m.Reason)).MarshalTo(buf[n:])
	copy(buf[n:], m.Reason)
}

// Marshal implements Message.
func (m PublishDone) Marshal(versio version.Version) []byte {
	return marshalMessage(&m, versio, m.marshalBodySize(versio))
}
