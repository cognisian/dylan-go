package upnp

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type UPnPServer struct {
	HttpServer *http.Server
	DoneCh     chan bool
}

func NewUPnPHttpServer(cfg *Main, dev *Root, lgr *slog.Logger) *UPnPServer {

	server := new(UPnPServer)

	// Register static file Handler
	http.Handle("/", http.FileServer(http.Dir(cfg.WorkDir)))

	// Register Service Endpoint Handlers
	for _, s := range dev.Device.Services {
		p := "GET " + s.ControlURL
		http.HandleFunc(p, handleServiceControl)
		p = "GET " + s.EventSubURL
		http.HandleFunc(p, handleServiceEvent)
	}

	addr := cfg.IP.String() + ":" + strconv.Itoa(cfg.Port)
	s := &http.Server{
		Addr:         addr,
		Handler:      logging(lgr)(http.DefaultServeMux),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	server.HttpServer = s
	server.DoneCh = make(chan bool)

	return server
}

func handleServiceControl(w http.ResponseWriter, r *http.Request) {
}

func handleServiceEvent(w http.ResponseWriter, r *http.Request) {
}

// This creates a logging handler which logs the details of the request using
// the provided logger prior to passing the request to the next request handler
func logging(lgr *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				lgr.Info("Received HTTP request",
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.String("remote_addr", r.RemoteAddr),
					slog.String("user_agent", r.UserAgent()))
			}()
			next.ServeHTTP(w, r)
		})
	}
}
