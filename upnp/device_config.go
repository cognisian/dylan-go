package upnp

import (
	"log/slog"
	"net"

	"gopkg.in/ini.v1"
)

const (
	DEFAULT = `
		[Server]
			user=dylan
			group=dylan
			work_dir=/var/lib/dylan
			log_dir=/var/lib/dylan/log
			log_level=info
			port=8200
			net_interface=enp6s0

			[DLNA]
			name=Dylan DLNA
			serial=123456789
			model=1
			ssdpd_socket=/run/dylan/ssdpd.sock

			[Video]
			video_dirs=''
			video_categories="Movies,Actors,Genres,Rated,Random_Movies,Random_Actors,Random_Genres"
			random_count=25
			lookup_provider=""

			[Audio]
			audio_dirs=''
	`
)

// ///////////////////////////////////////////////
// go-dylan configuration structures
// ///////////////////////////////////////////////
type DLNA struct {
	Name        string `ini:"name,,allowshadow"`
	Serial      string `ini:"serial,,allowshadow"`
	Model       string `ini:"model,,allowshadow"`
	SsdpdSocket string `ini:"ssdpd_socket,,allowshadow"`
}

type Video struct {
	VideoDirs       []string `ini:"video_dirs,,allowshadow" delim:","`
	VideoCategories []string `ini:"video_categories,,allowshadow" delim:","`
	RandomCount     int      `ini:"random_count,omitempty,allowshadow"`
	LookupProvider  string   `ini:"lookup_provider,,allowshadow"`
}

type Audio struct {
	AudioDirs       []string `ini:"audio_dirs,,allowshadow" delim:","`
	AudioCategories []string `ini:"audio_categories,,allowshadow" delim:","`
	RandomCount     int      `ini:"random_count,,allowshadow"`
	LookupProvider  string   `ini:"lookup_provider,,allowshadow"`
}

type Server struct {
	User         string `ini:"user,,allowshadow"`
	Group        string `ini:"group,,allowshadow"`
	WorkDir      string `ini:"work_dir,,allowshadow"`
	LogDir       string `ini:"log_dir,,allowshadow"`
	LogLevel     string `ini:"log_level,,allowshadow"`
	Port         int    `ini:"port,,allowshadow"`
	NetInterface string `ini:"net_interface,,allowshadow"`
	IP           net.IP
	DLNA
	Video
	Audio
}

// Load the configuration file
func LoadConfig(cfgFileName string) (*Server, error) {

	cfg, err := ini.Load(
		[]byte(DEFAULT), // Load the default config
		cfgFileName,     // Load the config from file overwriting default
	)
	if err != nil {
		slog.Error("unable to open INI file", slog.Any("error", err))
		return nil, err
	}

	serverCfg := new(Server)
	err = cfg.Section("Server").MapTo(serverCfg)
	if err != nil {
		slog.Error("unable to translate INI to struct", slog.Any("error", err))
		return nil, err
	}

	// Find the interface
	intf, err := net.InterfaceByName(serverCfg.NetInterface)
	if err != nil {
		slog.Error("unable to retrieve network interfaces",
			slog.String("interface", serverCfg.NetInterface),
			slog.Any("error", err))
		return nil, err
	}

	// Find the associated address from the interface
	addrs, err := intf.Addrs()
	if err != nil {
		slog.Error("unable to get network address for interface",
			slog.Any("error", err))
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				serverCfg.IP = ipnet.IP.To4()
				slog.Info("IP", slog.String("ip", ipnet.IP.To4().String()),
					slog.String("interface", serverCfg.NetInterface))
			}
		}
	}

	return serverCfg, nil
}
