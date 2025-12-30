# AirCandy 

AirCandy is a set of simple applications designed to visualize ham radio contacts (QSOs) in real-time. It is particularly useful for public outreach activities, allowing non-hams to see radio connections on a map as they happen without needing to understand technical jargon.

## Components

### 1. AirCandy Server (`aircandy-server`)
The core application that acts as a bridge between your logging software and the visualizations.
*   **Input**: Accepts QSO data via UDP (N1MM XML format).
*   **Processing**: Performs lookups (e.g., QRZ) to enrich data with names and images.
*   **Output (Local)**: Serves a WebSocket for the **Live Log**.
*   **Output (Global)**: Publishes data to an MQTT broker for the **Swarm Viewer**.

### 2. Live Log (`live-log.html`)
A browser-based visualization intended for the local operator's station.
*   Shows the current QSO being typed and logged.
*   Displays a map with the connection path.
*   Shows a history of recent contacts.
*   *Note: This must be served by the AirCandy Server to function correctly.*

### 3. Swarm Viewer (`swarm-viewer.html`)
A browser-based visualization for monitoring multiple stations (a "swarm of activators" for example).
*   Connects to a public MQTT broker.
*   Visualizes activity from all participating AirCandy nodes.
*   Great for club events or multi-station activations.

### 4. Simulators
Tools to test the setup without a real radio or logger.
*   **XML Simulator**: Replays an ADIF log file via UDP to the server (mimics N1MM Logger).
*   **JSON MQTT Simulator**: Generates traffic directly to the MQTT broker to test the Swarm Viewer.

---

## Installation

Just unzip, binaries and all supporting files for Windows, Mac, Linux are in "dist"

## Understanding  interaction with HamConnect (or other applications recieveing QSO updates from the logger)
In principle, only one application can recieve QSO updates from the logger using UDP, only one application can listen to one "port". This is sovled by AirCandy recieving the data and immediatly sending it out again. So Log->AirCandy->HamConnect for example.   HamConnect may listen on port 12060. The set your log to transmit on port 12061 and to forwared everything it recieves to port 12060. This way the info can be consumed by both apps.
Caveat: If AirCandy server is not running, HamConnect will not recieved the QSO data.

## Usage

### Running the AirCandy Server  
1.  Start `aircandy-server.exe` from the `dist` director and provide the following options
 -user <yourQRZUsername> -pass <yourQRZPassword> -udp <LogUDPPort> -forward <hamConnectUDPPort> -grid <yourGridSquary> -mycall <yourCallsign>
2.  Configure your logging software (e.g., N1MM, DXlog) to send QSOs  (default port is typically `12061`). 
For DXLog, set it to also broadcast when you leave the entry field (before QSO is complete) by enableing
Options->Broadcast->Callsign on space or tab
3.  Open a web browser and navigate to the server's address (e.g., `http://localhost:8080/) to view the **Live Log**.

### Using the Swarm Viewer
1.  Open `swarm-viewer.html` in any web browser (can be opened directly as a file).
2.  It connects directly to the configured MQTT broker (default: `broker.emqx.io`).
3.  Watch for incoming traffic from active AirCandy stations.

### Testing with Simulators

**Scenario A: Test Local Setup (Server + Live Log)**
1.  Start `aircandy-server.exe`.
2.  Open the Live Log in your browser (via the server URL).
3.  Run the XML Simulator to replay the demo log-
4.  You should see contacts appearing in the Live Log.

**Scenario B: Test Swarm Viewer**
1.  Open `swarm-viewer.html` in your browser.
2.  Run the JSON MQTT Simulator:
3.  You should see simulated traffic on the Swarm Viewer map.

# LICENSE
AirCandy, Suite of QSO visualizing components
Copyright (C) 2025 Ingomar Otter DL9ET
This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program.  If not, see <https://www.gnu.org/licenses/
