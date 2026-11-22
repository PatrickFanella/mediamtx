package core

import (
	"net/http"
	"time"

	"github.com/bluenviron/mediamtx/internal/ui"
)

func (p *Core) createUI() error {
	s := &ui.Server{
		Address:            p.conf.UIAddress,
		ServerCert:         p.conf.UIServerCert,
		ServerKey:          p.conf.UIServerKey,
		ReadTimeout:        time.Duration(p.conf.ReadTimeout),
		WriteTimeout:       time.Duration(p.conf.WriteTimeout),
		UDPReadBufferSize:  p.conf.UDPReadBufferSize,
		UDPWriteBufferSize: p.conf.UDPWriteBufferSize,
		UDPMaxPayloadSize:  p.conf.UDPMaxPayloadSize,
		DumpPackets:        p.conf.DumpPackets,
		Routes:             make(map[string]http.Handler),
		Parent:             p,
	}
	if p.api != nil {
		s.Routes["api"] = p.api.HTTPHandler()
	}
	if p.hlsServer != nil {
		s.Routes["hls"] = p.hlsServer.HTTPHandler()
	}
	if p.webRTCServer != nil {
		s.Routes["webrtc"] = p.webRTCServer.HTTPHandler()
	}
	if p.playbackServer != nil {
		s.Routes["playback"] = p.playbackServer.HTTPHandler()
	}
	if p.pprof != nil {
		s.Routes["pprof"] = p.pprof.HTTPHandler()
	}
	if p.metrics != nil {
		s.Routes["metrics"] = p.metrics.HTTPHandler()
	}
	if p.moqServer != nil {
		s.MoQ = p.moqServer
	}

	if err := s.Initialize(); err != nil {
		return err
	}
	p.ui = s
	return nil
}
