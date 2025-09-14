package wsserver

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	log "github.com/sirupsen/logrus"
)

const (
	tempaltePath = "../../web/templates/html"
)

type WSServer interface {
	Start() error
	Stop() error
}
type wsServer struct {
	mux        *http.ServeMux
	server     *http.Server
	wsUpgrader *websocket.Upgrader
	wsClients  map[*websocket.Conn]struct{}
	mutex      *sync.RWMutex
	broadcast  chan *wsMessage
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
		wsClients:  map[*websocket.Conn]struct{}{},
		mutex:      &sync.RWMutex{},
		broadcast:  make(chan *wsMessage),
	}
}

func (ws *wsServer) Start() error {
	ws.mux.Handle("/", http.FileServer(http.Dir(tempaltePath)))
	ws.mux.HandleFunc("/ws", ws.wsHandler)
	go ws.writeToClientBroadcast()
	return ws.server.ListenAndServe()
}

func (ws *wsServer) Stop() error {
	log.Info("Before ", ws.wsClients)
	close(ws.broadcast)
	ws.mutex.Lock()
	for conn := range ws.wsClients {
		if err := conn.Close(); err != nil {
			log.Errorf("Error with closing: %v", err)
		}

		delete(ws.wsClients, conn)
	}
	ws.mutex.Unlock()
	log.Info("After ", ws.wsClients)
	return ws.server.Shutdown(context.Background())
}

func (ws *wsServer) wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.wsUpgrader.Upgrade(w, r, nil)

	if err != nil {
		log.Errorf("Error with websocket connection: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Infof("Client with address %s connected", conn.RemoteAddr().String())
	ws.mutex.Lock()
	ws.wsClients[conn] = struct{}{}
	ws.mutex.Unlock()

	go ws.readFromClient(conn)
}

func (ws *wsServer) readFromClient(conn *websocket.Conn) {
	for {
		msg := new(wsMessage)

		if err := conn.ReadJSON(msg); err != nil {
			wsError, ok := err.(*websocket.CloseError)
			if !ok || wsError.Code != websocket.CloseGoingAway {
				log.Errorf("Error with reading from WebSocket: %v", err)
			}
			break
		}

		host, _, err := net.SplitHostPort(conn.RemoteAddr().String())
		if err != nil {
			log.Errorf("Error with address split: %v", err)
		}

		msg.IPAddress = host
		msg.Time = time.Now().Format("15:04")
		ws.broadcast <- msg
	}

	ws.mutex.Lock()
	delete(ws.wsClients, conn)
	ws.mutex.Unlock()
}

func (ws *wsServer) writeToClientBroadcast() {
	for msg := range ws.broadcast {
		ws.mutex.RLock()
		for client := range ws.wsClients {
			func() {
				if err := client.WriteJSON(msg); err != nil {
					log.Errorf("Error with writing message: %v", err)
				}
			}()

		}
		ws.mutex.RUnlock()
	}
}
