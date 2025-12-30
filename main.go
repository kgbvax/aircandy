package main

//
//  AirCandy, Suite of QSO visualizing components
//   Copyright (C) 2025 Ingomar Otter DL9ET
//   This program is free software: you can redistribute it and/or modify
//   it under the terms of the GNU Affero General Public License as published by
//   the Free Software Foundation, either version 3 of the License, or
//   (at your option) any later version.
//
//   This program is distributed in the hope that it will be useful,
//   but WITHOUT ANY WARRANTY; without even the implied warranty of
//   MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
//   GNU Affero General Public License for more details.
//
//   You should have received a copy of the GNU Affero General Public License
//   along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
import (
	"encoding/json"
	"encoding/xml"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/gorilla/websocket"
)

// --- CONFIG ---
var (
	port        = flag.String("port", "8080", "HTTP port")
	udpPort     = flag.String("udp", "12061", "UDP Listener port")
	forwardPort = flag.String("forward", "", "Optional: Rebroadcast UDP to localhost:PORT")
	mqttBroker  = flag.String("mqtt", "tcp://broker.emqx.io:1883", "MQTT Broker URL")
	myGrid      = flag.String("grid", "", "Operator Maidenhead Locator")
	myCall      = flag.String("mycall", "N0CALL", "Operator Callsign")
	demoMode    = flag.Bool("demo", false, "Run in demo mode")
	qrzUser     = flag.String("user", "", "QRZ Username")
	qrzPass     = flag.String("pass", "", "QRZ Password")
	eventName   = flag.String("event", "FIELD DAY", "Event Name")
	myLat       = flag.Float64("lat", 52.17, "Latitude")
	myLon       = flag.Float64("lon", 7.87, "Longitude")
	qrzSession  string
	mqttClient  mqtt.Client
)

// --- JSON SENT TO BROWSER ---
type QSO struct {
	Callsign  string  `json:"callsign"`
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	ImageURL  string  `json:"image"`
	Lat       float64 `json:"lat"`
	Lon       float64 `json:"lon"`
	Distance  float64 `json:"dist"`
	Status    string  `json:"status"` // "typing" or "logged"
	Timestamp int64   `json:"timestamp"`
	OpGrid    string  `json:"op_grid"`
	OpCall    string  `json:"op_call"`
}

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
var clients = make(map[*websocket.Conn]bool)
var broadcast = make(chan QSO)
var mutex = &sync.Mutex{}

func main() {
	flag.Parse()

	go startUDPServer()

	if *demoMode {
		go runDemoMode()
	}

	http.HandleFunc("/ws", handleConnections)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "live-log.html")
	})

	if *qrzUser != "" {
		getQRZSession()
	}

	if *mqttBroker != "" {
		opts := mqtt.NewClientOptions().AddBroker(*mqttBroker)
		opts.SetClientID(fmt.Sprintf("aircandy-%d", time.Now().UnixNano()))
		mqttClient = mqtt.NewClient(opts)
		if token := mqttClient.Connect(); token.Wait() && token.Error() != nil {
			log.Printf("Warning: Could not connect to MQTT: %v", token.Error())
			mqttClient = nil
		}
	}

	fmt.Printf("--------------------------------------------------\n")
	fmt.Printf(" EVENT: %s LIVE\n", *eventName)
	fmt.Printf(" OPERATOR: %s\n", *myCall)
	fmt.Printf(" UI: http://localhost:%s\n", *port)
	fmt.Printf(" UDP LISTENER: %s\n", *udpPort)
	if *forwardPort != "" {
		fmt.Printf(" UDP FORWARD: 127.0.0.1:%s\n", *forwardPort)
	}
	if mqttClient != nil {
		fmt.Printf(" MQTT BROKER: %s\n", *mqttBroker)
		fmt.Printf(" MQTT TOPIC: /dl9et/aircandy/%s/%s\n", *eventName, *myCall)
	}
	fmt.Printf("--------------------------------------------------\n")

	go handleMessages()

	log.Fatal(http.ListenAndServe(":"+*port, nil))
}

// --- UDP LOGIC ---
func startUDPServer() {
	// 1. Setup Listener
	addr, _ := net.ResolveUDPAddr("udp", ":"+*udpPort)
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// 2. Setup Forwarder (if requested)
	var fwdConn *net.UDPConn
	if *forwardPort != "" {
		fwdAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:"+*forwardPort)
		if err != nil {
			log.Printf("Error resolving forward address: %v", err)
		} else {
			// DialUDP creates a connected socket, making Writes slightly faster/easier
			c, err := net.DialUDP("udp", nil, fwdAddr)
			if err != nil {
				log.Printf("Error setting up forwarder: %v", err)
			} else {
				fwdConn = c
				defer fwdConn.Close()
			}
		}
	}

	buf := make([]byte, 8192)

	for {
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}

		// --- 3. REBROADCAST IMMEDIATELY ---
		if fwdConn != nil {
			_, _ = fwdConn.Write(buf[:n])
			// We ignore errors here (like destination unreachable) to ensure
			// the visualizer keeps running smoothly even if the secondary app is closed.
		}

		// --- 4. Process for Visualizer ---
		rawXML := string(buf[:n])
		fmt.Printf("\n[UDP %s] %s\n", remoteAddr, rawXML)

		call := extractTag(rawXML, "call")
		if call == "" {
			continue
		}

		if strings.Contains(rawXML, "<lookupinfo") {
			processQSO(call, "typing")
		} else if strings.Contains(rawXML, "<contactinfo") || strings.Contains(rawXML, "<logqso") {
			processQSO(call, "logged")
		}
	}
}

func extractTag(xmlStr, tagName string) string {
	startTag := "<" + tagName + ">"
	endTag := "</" + tagName + ">"
	startIndex := strings.Index(xmlStr, startTag)
	if startIndex == -1 {
		return ""
	}
	startIndex += len(startTag)
	endIndex := strings.Index(xmlStr[startIndex:], endTag)
	if endIndex == -1 {
		return ""
	}
	return strings.TrimSpace(xmlStr[startIndex : startIndex+endIndex])
}

func processQSO(call, status string) {
	qso := QSO{
		Callsign:  call,
		Status:    status,
		Timestamp: time.Now().Unix(),
		OpGrid:    *myGrid,
		OpCall:    *myCall,
	}
	enrichWithQRZ(&qso)
	if qso.Lat != 0 {
		qso.Distance = calculateDistance(*myLat, *myLon, qso.Lat, qso.Lon)
	}

	if mqttClient != nil && mqttClient.IsConnected() {
		topic := fmt.Sprintf("/dl9et/aircandy/%s/%s", *eventName, *myCall)
		payload, _ := json.Marshal(qso)
		mqttClient.Publish(topic, 0, false, payload)
	}

	broadcast <- qso
}

// --- WEBSOCKET ---
func handleConnections(w http.ResponseWriter, r *http.Request) {
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	mutex.Lock()
	clients[ws] = true
	mutex.Unlock()

	ws.WriteJSON(map[string]interface{}{
		"type": "config", "event": *eventName, "myLat": *myLat, "myLon": *myLon,
	})

	for {
		if _, _, err := ws.ReadMessage(); err != nil {
			mutex.Lock()
			delete(clients, ws)
			mutex.Unlock()
			break
		}
	}
}

func handleMessages() {
	for {
		msg := <-broadcast
		mutex.Lock()
		for client := range clients {
			client.WriteJSON(msg)
		}
		mutex.Unlock()
	}
}

// --- HELPERS ---
func calculateDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371
	dLat := (lat2 - lat1) * (math.Pi / 180.0)
	dLon := (lon2 - lon1) * (math.Pi / 180.0)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*(math.Pi/180.0))*math.Cos(lat2*(math.Pi/180.0))*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}

// --- QRZ ---
type QRZDatabase struct {
	Session struct {
		Key string `xml:"Key"`
	} `xml:"Session"`
	Callsign struct {
		Fname string `xml:"fname"`
		Lname string `xml:"name"`
		Land  string `xml:"land"`
		Lat   string `xml:"lat"`
		Lon   string `xml:"lon"`
		Image string `xml:"image"`
	} `xml:"Callsign"`
}

func getQRZSession() {
	url := fmt.Sprintf("https://xmldata.qrz.com/xml/current/?username=%s&password=%s", *qrzUser, *qrzPass)
	resp, err := http.Get(url)
	if err == nil {
		defer resp.Body.Close()
		var db QRZDatabase
		xml.NewDecoder(resp.Body).Decode(&db)
		qrzSession = db.Session.Key
		if qrzSession != "" {
			fmt.Println("QRZ Login Successful")
		}
	}
}

func enrichWithQRZ(q *QSO) {
	if *demoMode || qrzSession == "" {
		if len(q.Callsign) > 0 && q.Lat == 0 {
			q.Name = "Unknown Op"
			q.Country = "DX Land"
			q.Lat = 40.0
			q.Lon = -74.0
		}
		return
	}
	url := fmt.Sprintf("https://xmldata.qrz.com/xml/current/?s=%s&callsign=%s", qrzSession, q.Callsign)
	resp, err := http.Get(url)
	if err == nil {
		defer resp.Body.Close()
		var db QRZDatabase
		xml.NewDecoder(resp.Body).Decode(&db)
		q.Name = fmt.Sprintf("%s %s", db.Callsign.Fname, db.Callsign.Lname)
		q.Country = db.Callsign.Land
		q.ImageURL = db.Callsign.Image
		fmt.Sscanf(db.Callsign.Lat, "%f", &q.Lat)
		fmt.Sscanf(db.Callsign.Lon, "%f", &q.Lon)
	}
}

func runDemoMode() {
	calls := []string{"W1AW", "DL0D", "VK3YYY", "PY1AA", "ZL1AA"}
	for {
		c := calls[rand.Intn(len(calls))]
		processQSO(c, "typing")
		time.Sleep(3 * time.Second)
		processQSO(c, "logged")
		time.Sleep(4 * time.Second)
	}
}
