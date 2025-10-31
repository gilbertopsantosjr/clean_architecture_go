package webserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type WebServer struct {
	Router        chi.Router
	Handlers      map[string]http.HandlerFunc
	WebServerPort string
}

func NewWebServer(serverPort string) *WebServer {
	return &WebServer{
		Router:        chi.NewRouter(),
		Handlers:      make(map[string]http.HandlerFunc),
		WebServerPort: serverPort,
	}
}

func (s *WebServer) AddHandler(path string, handler http.HandlerFunc) {
	s.Handlers[path] = handler
}

func (s *WebServer) AddHandlerWithMethod(method string, path string, handler http.HandlerFunc) {
	key := method + ":" + path
	s.Handlers[key] = handler
}

// loop through the handlers and add them to the router
// register middeleware logger
// start the server
func (s *WebServer) Start() {
	s.Router.Use(middleware.Logger)
	for path, handler := range s.Handlers {
		if len(path) >= 5 && path[:4] == "GET:" {
			s.Router.Get(path[4:], handler)
		} else if len(path) >= 6 && path[:5] == "POST:" {
			s.Router.Post(path[5:], handler)
		} else {
			s.Router.Handle(path, handler)
		}
	}
	http.ListenAndServe(s.WebServerPort, s.Router)
}
