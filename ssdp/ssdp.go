package ssdp

import (
	"context"
	"errors"
	"log/slog"
	"main/upnp"
	"math/rand/v2"
	"net"
	"os"
	"time"
)

// SSDP Consts
const (
	MADDR         = "239.255.255.250"
	MPORT         = 1900
	MULTICAST_TTL = 4
	CACHE_TIME    = 1800
	SOCK          = "/var/run/ssdp.sock"
)

// Map of announced UPnP Control Points and associted UDP addresses
type ControlPoints map[string][]*net.UDPAddr

// Properties to contain SSDP properties of this UPnP device
type ServerProps struct {
	Inf        *net.Interface
	Address    *net.UDPAddr
	Ttl        int
	CacheTime  uint16
	SearchPort uint8
	BootID     uint32
	ConfigID   uint32
}

type SsdpServer struct {
	*ServerProps
	Conn       *net.UDPConn
	RootDevice *upnp.Root
	MessageCh  chan SSDPMessage
	ErrorCh    chan error
	ctx        context.Context
	cancel     context.CancelFunc
}

type Server interface {
	Start() error
	receive(*net.UDPConn)
	announce()
	dataReceived(conn *net.UDPConn, n int, buf []byte, addr *net.UDPAddr)
	log() *slog.Logger
}

// Create a new SSDP server with the specified props (if empty then use defaults)
// that will send/receive SSDP messages for the Device d and log to the specified logger.
// The server and the cancel function are returned and if it was not created the error.
func New(props *ServerProps, d *upnp.Root, log *slog.Logger) (*SsdpServer, func(), error) {

	// If no network interface provided then error
	if props.Inf == nil {
		return nil, nil, errors.New("no network interface specified")
	}

	// If no SSDP address provided then use default
	if props.Address.IP == nil {
		props.Address = &net.UDPAddr{IP: net.ParseIP(MADDR), Port: MPORT, Zone: ""}
	}

	// If no SSDP TTL TTL provided use default
	if props.Ttl == 0 {
		props.Ttl = MULTICAST_TTL
	}

	// If no SSDP cache time provided then use default
	if props.CacheTime == 0 {
		props.CacheTime = CACHE_TIME
	}

	srv := new(SsdpServer)
	srv.ServerProps = props
	srv.RootDevice = d

	srv.ErrorCh = make(chan error)
	srv.MessageCh = make(chan SSDPMessage)

	// Create the context to cancel/stop the server
	srvCtx, cancel := context.WithCancel(context.Background())
	srvCtx = context.WithValue(srvCtx, slog.Logger{}, log)
	srv.ctx = srvCtx
	srv.cancel = cancel

	return srv, cancel, nil
}

// Start the SSDP to listen for UDP SSDP messages
func (srv *SsdpServer) Start() error {

	// Star the SSDP server
	conn, err := net.ListenMulticastUDP("udp", srv.ServerProps.Inf, srv.ServerProps.Address)
	if err != nil {
		return err
	}
	srv.Conn = conn
	srv.log().Info("Started SSDP Server",
		slog.String("inf", srv.ServerProps.Inf.Name),
		slog.String("addr", srv.ServerProps.Address.String()))

	// Announce this Device
	go srv.announce()

	// Listen and respond to incoming SSDP messages
	go srv.receive(conn)

	return nil
}

// Loop waiting for network messages
func (srv *SsdpServer) receive(conn *net.UDPConn) {
	for {
		select {
		case <-srv.ctx.Done():
			srv.log().Info("Cancel received")
			return
		default:
			buf := make([]byte, 512)
			n, addr, err := conn.ReadFromUDP(buf[0:])
			if err != nil {
				srv.ErrorCh <- err
				srv.log().Error("Error reading from network",
					slog.Any("error", err))
			} else {
				go srv.dataReceived(conn, n, buf, addr)
			}
		}
	}
}

// Send the announce messages
// On startup wait  random 0-100ms to send all announcements
// It should send initial announcement no more than 3 times
// After initial announcement remaining 2 announcements should have
// random delay (0-100ms) between each message in the announcement
// After the initial announcement, periodically before cache-control expires
// to resend announcement (with inter-message delay)
func (srv *SsdpServer) announce() {

	delay := rand.IntN(100) + 1
	initialTimer := time.NewTimer(time.Duration(delay) * time.Millisecond)

	// On start wait a small random time to send initial announce
	select {
	case <-srv.ctx.Done():
		srv.log().Debug("Intial announce timer cancel received")
		initialTimer.Stop()
		return
	default:
		<-initialTimer.C
		srv.log().Info("Initial SSDP Announcement")
		msgs, _ := NewAliveMessages(srv.ServerProps, srv.RootDevice)
		for _, msg := range msgs {
			srv.log().Info("Send SSDP Alive Message",
				slog.String("message", msg.String()),
				slog.String("addr", srv.ServerProps.Address.String()))
			srv.Conn.WriteToUDP([]byte(msg.String()), srv.ServerProps.Address)
		}
	}
	initialTimer.Stop()

	// Loop while server alive
	for {
		// Set new random inter message delay based, use the intial delay to push out
		// the second annoucement past the intial announcement
		interDelay := rand.IntN(int(srv.CacheTime)) + 1
		interMsgTimer := time.NewTimer(time.Duration(interDelay) * time.Second)

		// Set new random intra messsage delay
		intraMsgTimer := time.NewTimer(time.Duration(delay) * time.Millisecond)

		select {
		case <-srv.ctx.Done():
			srv.log().Debug("Announce timer cancel received")
			interMsgTimer.Stop()
			return
		default:
			// Wait for next interval (before cache timeout expires) to send announcements
			<-interMsgTimer.C
			go func() {
				srv.log().Info("Periodic SSDP Announcement")
				msgs, _ := NewAliveMessages(srv.ServerProps, srv.RootDevice)
				for _, msg := range msgs {
					// Wait small random time between announce messages
					select {
					case <-srv.ctx.Done():
						srv.log().Debug("Announce intra message timer cancel received")
						intraMsgTimer.Stop()
						return
					default:
						<-intraMsgTimer.C
						srv.Conn.WriteToUDP([]byte(msg.String()), srv.ServerProps.Address)
						slog.Info("Send SSDP Alive Message",
							slog.String("message", msg.String()),
							slog.String("addr", srv.ServerProps.Address.String()))
					}
				}
				intraMsgTimer.Stop()
			}()
		}
	}
}

// Process the incoming message to determine if it is of interest
func (srv *SsdpServer) dataReceived(conn *net.UDPConn, n int, buf []byte, addr *net.UDPAddr) {
	// Check if we need to add this to our list of control points
	// Send response
	msgMap := Parse(buf)
	ssdpMsg, err := Unmarshal(msgMap)
	if err != nil {
		srv.ErrorCh <- err
		return
	}

	// With the given message create it and set its values
	switch ssdpMsg.MessageType() {
	case ALIVE:
		ssdpMsg = ssdpMsg.(*Alive)
		srv.MessageCh <- ssdpMsg
		srv.log().Info("Received SSDP Alive Message",
			slog.String("message", ssdpMsg.String()),
			slog.String("addr", addr.String()))
	case UPDATE:
		ssdpMsg = ssdpMsg.(*Update)
		srv.MessageCh <- ssdpMsg
		srv.log().Info("Received SSDP Update Message",
			slog.String("message", ssdpMsg.String()),
			slog.String("addr", addr.String()))
	case BYEBYE:
		ssdpMsg = ssdpMsg.(*ByeBye)
		srv.MessageCh <- ssdpMsg
		srv.log().Info("Received SSDP ByeBye Message",
			slog.String("message", ssdpMsg.String()),
			slog.String("addr", addr.String()))
	case DISCOVER:
		ssdpMsg = ssdpMsg.(*Search)
		srv.MessageCh <- ssdpMsg
		srv.log().Info("Received SSDP Discover Message",
			slog.String("message", ssdpMsg.String()),
			slog.String("addr", addr.String()))

		// Check if this is a message we respond to
		ssdpResp := NewSearchResponseMessage(srv.ServerProps, ssdpMsg.(*Search),
			srv.RootDevice)
		if ssdpResp != nil {
			_, err = conn.WriteToUDP([]byte(ssdpResp.String()), addr)
			if err != nil {
				srv.ErrorCh <- err
				return
			}

			//
			srv.log().Info("Sent SSDP Response Message",
				slog.String("message", ssdpResp.String()),
				slog.String("addr", addr.String()))
		}
	}
}

// Get the server's logger
func (srv *SsdpServer) log() *slog.Logger {
	l := srv.ctx.Value(slog.Logger{}).(*slog.Logger)
	if l != nil {
		return l
	}

	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	l = slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(l)

	return l
}
