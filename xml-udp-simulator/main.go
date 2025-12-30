package main

//
//   AirCandy, Suite of QSO visualizing components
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
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net"
	"regexp"
	"strings"
	"time"
)

var (
	adifFile    = flag.String("adif", "./demo.adif", "Path to the ADIF file")
	udpDest     = flag.String("dest", "127.0.0.1:12061", "UDP destination address and port")
	typingDelay = flag.Duration("typing-delay", 4*time.Second, "Delay after sending a 'typing' message")
	loggedDelay = flag.Duration("logged-delay", 5*time.Second, "Delay after sending a 'logged' message")
)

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

	// UDP setup
	conn, err := net.Dial("udp", *udpDest)
	if err != nil {
		log.Fatalf("Could not connect to UDP destination %s: %v", *udpDest, err)
	}
	defer conn.Close()

	fmt.Printf("--------------------------------------------------\n")
	fmt.Printf("ADIF Simulator Started (UDP Mode)\n")
	fmt.Printf(" -> Reading from: %s\n", *adifFile)
	fmt.Printf(" -> Sending to UDP: %s\n", *udpDest)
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

		// Send "typing" message
		typingXML := fmt.Sprintf("<lookupinfo><call>%s</call></lookupinfo>", call)
		_, _ = conn.Write([]byte(typingXML))
		fmt.Printf("Sent 'typing' for %s\n", call)
		time.Sleep(*typingDelay)

		// Send "logged" message
		loggedXML := fmt.Sprintf("<logqso><call>%s</call></logqso>", call)
		_, _ = conn.Write([]byte(loggedXML))
		fmt.Printf("Sent 'logged' for %s\n", call)
		time.Sleep(*loggedDelay)

		idx++
	}
}
