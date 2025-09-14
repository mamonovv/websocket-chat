package wsserver

import (
	"net/http"

	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
)

const (
	tempaltePath = "../../web/templates/html"
)

type WSServer interface {
	Start() error
}
type wsServer struct {
	mux        *http.ServeMux
	server     *http.Server
	wsUpgrader *websocket.Upgrader
}

func New(address string) WSServer {
	mux := http.NewServeMux()
	return &wsServer{
		mux: mux,
		server: &http.Server{
			Addr:    address,
			Handler: mux,
		},
		wsUpgrader: &websocket.Upgrader{},
	}
}

func (ws *wsServer) Start() error {
	ws.mux.Handle("/", http.FileServer(http.Dir(tempaltePath)))
	ws.mux.HandleFunc("/ws", ws.wsHandler)
	ws.mux.HandleFunc("/test", ws.testHandler)
	return ws.server.ListenAndServe()
}

func (ws *wsServer) testHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Test is successful"))
}

func (ws *wsServer) wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.wsUpgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Errorf("Error with websocket connection: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Info(conn.RemoteAddr().String())
}
