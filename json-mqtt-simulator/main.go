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
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"math"
	"math/rand"
	"regexp"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

var (
	adifFile    = flag.String("adif", "./demo.adif", "Path to the ADIF file")
	mqttBroker  = flag.String("mqtt", "tcp://broker.emqx.io:1883", "MQTT Broker URL")
	eventName   = flag.String("event", "DA0WWA", "Event Name")
	typingDelay = flag.Duration("typing-delay", 4*time.Second, "Delay after sending a 'typing' message")
	loggedDelay = flag.Duration("logged-delay", 5*time.Second, "Delay after sending a 'logged' message")
)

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

type Operator struct {
	Call string
	Grid string
	Lat  float64
	Lon  float64
}

var operators = []Operator{
	{"DL1ABC", "JO30", 50.94, 6.96},  // Cologne
	{"DL2DEF", "JO40", 50.58, 8.67},  // Giessen
	{"DL3GHI", "JN39", 49.48, 8.46},  // Mannheim
	{"DL4JKL", "JN49", 49.45, 11.07}, // Nuremberg
}

func main() {
	flag.Parse()

	// Read ADIF file
	content, err := ioutil.ReadFile(*adifFile)
	if err != nil {
		log.Fatalf("Error reading ADIF file '%s': %v", *adifFile, err)
	}

	// Regex to find callsigns. It's case-insensitive `(?i)`.
	re := regexp.MustCompile(`(?i)<CALL:\d+>([^<]+)`)

	// Split records by the <EOR> tag (case-insensitive)
	records := regexp.MustCompile(`(?i)<EOR>`).Split(string(content), -1)

	var calls []string
	for _, record := range records {
		// Skip empty records
		if strings.TrimSpace(record) == "" {
			continue
		}
		matches := re.FindStringSubmatch(record)
		if len(matches) > 1 {
			calls = append(calls, strings.TrimSpace(matches[1]))
		}
	}

	if len(calls) == 0 {
		log.Fatalf("No callsigns found in ADIF file '%s'.", *adifFile)
	}

	// MQTT setup
	opts := mqtt.NewClientOptions().AddBroker(*mqttBroker)
	opts.SetClientID(fmt.Sprintf("ham-sim-%d", time.Now().UnixNano()))
	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Could not connect to MQTT broker %s: %v", *mqttBroker, token.Error())
	}
	defer client.Disconnect(250)

	fmt.Printf("--------------------------------------------------\n")
	fmt.Printf("ADIF Simulator Started\n")
	fmt.Printf(" -> Reading from: %s\n", *adifFile)
	fmt.Printf(" -> Broker: %s\n", *mqttBroker)
	fmt.Printf(" -> Event: %s\n", *eventName)
	fmt.Printf(" -> Found %d QSOs to simulate.\n", len(calls))
	fmt.Printf("--------------------------------------------------\n")

	// Simulation loop
	idx := 0
	for {
		if idx >= len(calls) {
			idx = 0
			fmt.Println("--- End of ADIF file, restarting simulation. ---")
			time.Sleep(5 * time.Second) // Pause before restarting
		}

		call := calls[idx]
		op := operators[rand.Intn(len(operators))]

		// Generate fake DX location for visualization
		dxLat := (rand.Float64() * 140) - 70 // Avoid extreme poles
		dxLon := (rand.Float64() * 360) - 180
		dist := calculateDistance(op.Lat, op.Lon, dxLat, dxLon)

		qso := QSO{
			Callsign:  call,
			Name:      "Simulated DX",
			Country:   "DX Land",
			Lat:       dxLat,
			Lon:       dxLon,
			Distance:  dist,
			Status:    "typing",
			Timestamp: time.Now().Unix(),
			OpGrid:    op.Grid,
			OpCall:    op.Call,
		}

		topic := fmt.Sprintf("/dl9et/aircandy/%s/%s", *eventName, op.Call)

		// Send "typing" message
		payload, _ := json.Marshal(qso)
		client.Publish(topic, 0, false, payload)
		fmt.Printf("[%s] Typing: %s -> %s\n", op.Call, call, topic)
		time.Sleep(*typingDelay)

		// Send "logged" message
		qso.Status = "logged"
		qso.Timestamp = time.Now().Unix()
		payload, _ = json.Marshal(qso)
		client.Publish(topic, 0, false, payload)
		fmt.Printf("[%s] Logged: %s -> %s\n", op.Call, call, topic)
		time.Sleep(*loggedDelay)

		idx++
	}
}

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
