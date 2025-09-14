package wsserver

import "net/http"

type WSServer interface {
	Start() error
}
type wsServer struct {
	mux    *http.ServeMux
	server *http.Server
}

func New(address string) WSServer {
	mux := http.NewServeMux()
	return &wsServer{
		mux: mux,
		server: &http.Server{
			Addr:    address,
			Handler: mux,
		},
	}
}

func (ws *wsServer) Start() error {
	ws.mux.HandleFunc("/test", ws.testHandler)
	return ws.server.ListenAndServe()
}

func (ws *wsServer) testHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Test is successful"))
}
