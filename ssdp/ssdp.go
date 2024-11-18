package ssdp

import (
	"main/upnp"
	"net"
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
type ControlPoints map[string][]net.UDPAddr

// Properties to contain SSDP properties of this UPnP device
type ServerProps struct {
	Address    net.UDPAddr
	Ttl        int
	CacheTime  uint16
	SearchPort uint8
	BootID     uint32
	ConfigID   uint32
}

type SsdpServer struct {
	ControlPoints
	ServerProps
	UPnPServerDesc string
	URLBase        string
	DeviceUUID     string
	DeviceType     string
	ServiceTypes   []string
}

type Server interface {
	Start()
	Stop()
}

// Start the SSDP to listen for UDP SSDP messages
func (srv SsdpServer) Start(addr *net.UDPAddr) error {

	// Star the SSDP server
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}

	// Send the announce messages
	timer := time.NewTimer(5 * time.Second)
	go func() {
		// Get the announce messages
		<-timer.C
		msgs, _ := NewAliveMessages(srv.ServerProps, srv.URLBase, srv.UPnPServerDesc,
			srv.DeviceUUID, srv.DeviceType, srv.ServiceTypes)
		for _, msg := range msgs {
			conn.WriteToUDP([]byte(msg.String()), &srv.ServerProps.Address)
		}
	}()
	timer.Stop()

	for {
		var buf [512]byte
		n, addr, err := conn.ReadFromUDP(buf[0:])
		if err != nil {
			return err
		}
		go dataReceived(conn, n, buf, addr)
	}
}

func (srv SsdpServer) Stop() error {
	return nil
}

// Create a new SSDP server with the specified props (if empty then use defaults)
// that will send/receive SSDP messages for the Device d
func New(d upnp.RootDevice, props ServerProps) (*SsdpServer, error) {

	// If no SSDP address provided then use default
	if props.Address.IP == nil {
		props.Address = net.UDPAddr{IP: net.ParseIP(MADDR), Port: MPORT, Zone: ""}
	}

	// If no SSDP TTL TTL provided use default
	if props.Ttl == 0 {
		props.Ttl = MULTICAST_TTL
	}

	// If no SSDP cache time provided then use default
	if props.CacheTime == 0 {
		props.CacheTime = CACHE_TIME
	}

	serviceTypes := make([]string, 0, len(d.Device.Services.ServiceList))
	for _, service := range d.Device.Services.ServiceList {
		serviceTypes = append(serviceTypes, service.ServiceType)
	}

	srv := new(SsdpServer)
	srv.ServerProps = props
	srv.UPnPServerDesc = d.Device.UPnPServerDesc
	srv.URLBase = d.URLBase
	srv.DeviceUUID = d.Device.UDN
	srv.DeviceType = d.Device.DeviceType
	srv.ServiceTypes = serviceTypes

	return srv, nil
}

// This is a goroutine to listen for UDP connections
func startConn(addr net.Addr) error {
	return nil
}

func dataReceived(conn *net.UDPConn, n int, buf [512]byte, addr *net.UDPAddr) error {
	// Check if we need to add this to our list of control points
	// Send response
	return nil
}
