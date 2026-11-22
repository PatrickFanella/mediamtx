// Package ui contains the MediaMTX UI server.
package ui

import (
	"context"
	"net/http"
	"time"

	"github.com/bluenviron/mediamtx/internal/logger"
	"github.com/bluenviron/mediamtx/internal/protocols/httpp"
	"github.com/bluenviron/mediamtx/internal/protocols/httpp3"
)

type serverParent interface {
	logger.Writer
	OnFatalError(context.Context, error)
}

type moqServer interface {
	HTTPHandlerForWebTransport(*httpp3.Server) http.Handler
	HTTP3Handler(*httpp3.Server) http.Handler
}

// Server serves the embedded UI and enabled HTTP features.
type Server struct {
	Address            string
	ServerCert         string
	ServerKey          string
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	UDPReadBufferSize  uint
	UDPWriteBufferSize uint
	UDPMaxPayloadSize  int
	DumpPackets        bool
	Routes             map[string]http.Handler
	MoQ                moqServer
	Parent             serverParent

	httpServer  *httpp.Server
	http3Server *httpp3.Server
}

// Initialize initializes the UI server.
func (s *Server) Initialize() error {
	routes := make(map[string]http.Handler, len(s.Routes)+1)
	for name, handler := range s.Routes {
		if name != "metrics" {
			handler = mount("/"+name, handler)
		}
		routes[name] = handler
	}

	if s.MoQ != nil {
		s.http3Server = &httpp3.Server{
			Address:            s.Address,
			UDPReadBufferSize:  s.UDPReadBufferSize,
			UDPWriteBufferSize: s.UDPWriteBufferSize,
			UDPMaxPayloadSize:  s.UDPMaxPayloadSize,
			EnableWebTransport: true,
			Parent:             s,
			OnListenError:      s.onListenError,
		}
		s.http3Server.Handler = mountMoQWebTransport(s.MoQ.HTTP3Handler(s.http3Server))
		if err := s.http3Server.Initialize(); err != nil {
			return err
		}
		routes["moq"] = mount("/moq", s.MoQ.HTTPHandlerForWebTransport(s.http3Server))
	}

	s.httpServer = &httpp.Server{
		Address:           s.Address,
		ReadTimeout:       s.ReadTimeout,
		WriteTimeout:      s.WriteTimeout,
		DumpPackets:       s.DumpPackets,
		DumpPacketsPrefix: "ui_server_conn",
		Encryption:        true,
		AllowAutoCert:     true,
		ServerCert:        s.ServerCert,
		ServerKey:         s.ServerKey,
		PerRouteOrigins:   true,
		Handler:           applicationHandler(routes),
		Parent:            s,
		OnListenError:     s.onListenError,
	}
	if err := s.httpServer.Initialize(); err != nil {
		if s.http3Server != nil {
			s.http3Server.Close()
		}
		return err
	}

	transport := "TCP/HTTPS"
	if s.http3Server != nil {
		transport += ", UDP/HTTP3"
	}
	s.Log(logger.Info, "started with listener on %s (%s)", s.Address, transport)
	return nil
}

// Close closes the UI server.
func (s *Server) Close() {
	s.Log(logger.Info, "closing")
	s.httpServer.Close()
	if s.http3Server != nil {
		s.http3Server.Close()
	}
}

// Log implements logger.Writer.
func (s *Server) Log(level logger.Level, format string, args ...any) {
	s.Parent.Log(level, "[UI] "+format, args...)
}

func (s *Server) onListenError(ctx context.Context, err error) {
	s.Log(logger.Error, "%s", err)
	s.Parent.OnFatalError(ctx, err)
}
