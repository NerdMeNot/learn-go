// Package cam is a stand-in for an IP camera: an RTSP server on 127.0.0.1
// that serves one H264 stream. The frames are fake (the right NAL unit types
// and sizes, but no picture in them), which is all an RTSP client can tell.
package cam

import (
	"sync"
	"sync/atomic"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/base"
	"github.com/bluenviron/gortsplib/v5/pkg/description"
	"github.com/bluenviron/gortsplib/v5/pkg/format"
	"github.com/bluenviron/gortsplib/v5/pkg/format/rtph264"
)

// Camera serves rtsp://127.0.0.1:8554/stream.
type Camera struct {
	Server *gortsplib.Server
	Stream *gortsplib.ServerStream
	Media  *description.Media
	Format *format.H264

	// WriteErrors counts packets the server could not queue for a reader.
	WriteErrors atomic.Int64

	enc       *rtph264.Encoder
	timestamp uint32
	once      sync.Once
	playing   chan struct{}
}

// Start opens the camera. With tcpOnly it offers no UDP ports. A queueSize of
// zero keeps the server's default for the queue of packets waiting to be sent.
func Start(tcpOnly bool, queueSize int) (*Camera, error) {
	c := &Camera{
		Format:  &format.H264{PayloadTyp: 96, PacketizationMode: 1},
		playing: make(chan struct{}),
	}
	c.Media = &description.Media{
		Type:    description.MediaTypeVideo,
		Formats: []format.Format{c.Format},
	}
	c.Server = &gortsplib.Server{Handler: c, RTSPAddress: "127.0.0.1:8554", WriteQueueSize: queueSize}
	if !tcpOnly {
		c.Server.UDPRTPAddress = "127.0.0.1:8000"
		c.Server.UDPRTCPAddress = "127.0.0.1:8001"
	}
	if err := c.Server.Start(); err != nil {
		return nil, err
	}
	c.Stream = &gortsplib.ServerStream{
		Server: c.Server,
		Desc:   &description.Session{Medias: []*description.Media{c.Media}},
	}
	if err := c.Stream.Initialize(); err != nil {
		return nil, err
	}
	var err error
	c.enc, err = c.Format.CreateEncoder()
	return c, err
}

// Close shuts the camera down.
func (c *Camera) Close() {
	c.Stream.Close()
	c.Server.Close()
}

// WaitForPlay blocks until a client has sent PLAY.
func (c *Camera) WaitForPlay() { <-c.playing }

// Send writes one frame: a single NAL unit of the given type (5 is a keyframe,
// 1 is an ordinary frame) and size. It returns how many RTP packets that took.
// The clock moves on by 3600 ticks, which is 25 frames a second.
func (c *Camera) Send(naluType byte, size int) (int, error) {
	nalu := make([]byte, size)
	nalu[0] = naluType
	pkts, err := c.enc.Encode([][]byte{nalu})
	if err != nil {
		return 0, err
	}
	for _, pkt := range pkts {
		pkt.Timestamp = c.timestamp
		if err := c.Stream.WritePacketRTP(c.Media, pkt); err != nil {
			return 0, err
		}
	}
	c.timestamp += 3600
	return len(pkts), nil
}

func (c *Camera) OnDescribe(*gortsplib.ServerHandlerOnDescribeCtx) (*base.Response, *gortsplib.ServerStream, error) {
	return &base.Response{StatusCode: base.StatusOK}, c.Stream, nil
}

func (c *Camera) OnSetup(*gortsplib.ServerHandlerOnSetupCtx) (*base.Response, *gortsplib.ServerStream, error) {
	return &base.Response{StatusCode: base.StatusOK}, c.Stream, nil
}

func (c *Camera) OnPlay(*gortsplib.ServerHandlerOnPlayCtx) (*base.Response, error) {
	c.once.Do(func() { close(c.playing) })
	return &base.Response{StatusCode: base.StatusOK}, nil
}

// OnStreamWriteError is called when a packet could not be queued for a reader.
func (c *Camera) OnStreamWriteError(*gortsplib.ServerHandlerOnStreamWriteErrorCtx) {
	c.WriteErrors.Add(1)
}
