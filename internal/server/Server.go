package server

import (
	"fmt"
	"log"
	"net/http"
)

// RouteHandler Func
type RouteHandler func(w http.ResponseWriter, r *http.Request)

// RegisterRoute Func
type RegisterRoute func(path string, method string, handler RouteHandler)

// Route Struct
type Route struct {
	path    string
	method  string
	handler RouteHandler
}

// Server Struct
type Server struct {
	Route RegisterRoute
	Start func(serverPort string)
}

var routes = make(map[string]Route)

func registerRoute(path string, method string, handler RouteHandler) {
	if _, found := routes[path]; found {
		log.Printf("Route with path %s has already been registered!", path)
		return
	}

	routes[path] = Route{path, method, handler}
}

func requestHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	route, foundRoute := routes[path]

	if !foundRoute {
		w.Write([]byte("Requested path was not found on this server"))
		return
	}

	log.Printf("Path = %s\nReq Method = %s\nRoute = %+v\n", path, r.Method, route)

	if r.Method == route.method {
		route.handler(w, r)
		return
	}

	w.WriteHeader(http.StatusNotImplemented)
	w.Write([]byte(fmt.Sprintf("%s Method Not Implemented!", r.Method)))
}

// Start starts server
func Start(serverPort string) {
	http.HandleFunc("/", requestHandler)
	log.Printf("Server is listening on %s\n", serverPort)
	log.Fatal(http.ListenAndServe(":"+serverPort, nil))
}

// CreateServer creates server
func CreateServer() Server {
	server := Server{Route: registerRoute, Start: Start}
	return server
}
