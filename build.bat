@echo off
setlocal

:: Set a title for the build window
title Building AirCandy Suite

:: Define the output directory
set BUILD_DIR=dist

:: Clean up previous builds and create the build directory
echo Cleaning up previous builds...
if exist %BUILD_DIR% (
    rmdir /s /q %BUILD_DIR%
)
mkdir %BUILD_DIR%

echo.
echo ==================================================
echo      Building AirCandy Server
echo ==================================================

:: CGO_ENABLED=0 is crucial for creating static binaries
set CGO_ENABLED=0
set GO_BUILD_FLAGS=-ldflags="-w -s"

echo    Building for Windows (x86-64)...
set GOOS=windows
set GOARCH=amd64
go build -o %BUILD_DIR%\aircandy-server.exe %GO_BUILD_FLAGS% main.go

echo    Building for Linux (x86-64)...
set GOOS=linux
set GOARCH=amd64
go build -o %BUILD_DIR%\aircandy-server-linux-amd64 %GO_BUILD_FLAGS% main.go

echo    Building for macOS (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -o %BUILD_DIR%\aircandy-server-macos-arm64 %GO_BUILD_FLAGS% main.go

echo.
echo ==================================================
echo      Building XML Simulator
echo ==================================================

echo    Building for Windows (x86-64)...
set GOOS=windows
set GOARCH=amd64
go build -o %BUILD_DIR%\xml-simulator.exe %GO_BUILD_FLAGS% xml-udp-simulator/main.go

echo    Building for Linux (x86-64)...
set GOOS=linux
set GOARCH=amd64
go build -o %BUILD_DIR%\xml-simulator-linux-amd64 %GO_BUILD_FLAGS% xml-udp-simulator/main.go

echo    Building for macOS (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -o %BUILD_DIR%\xml-simulator-macos-arm64 %GO_BUILD_FLAGS% xml-udp-simulator/main.go

echo.
echo ==================================================
echo      Building JSON MQTT Simulator
echo ==================================================

echo    Building for Windows (x86-64)...
set GOOS=windows
set GOARCH=amd64
go build -o %BUILD_DIR%\json-mqtt-simulator.exe %GO_BUILD_FLAGS% json-mqtt-simulator\main.go

echo   Building for Linux (x86-64)...
set GOOS=linux
set GOARCH=amd64
go build -o %BUILD_DIR%\json-mqtt-simulator-linux-amd64 %GO_BUILD_FLAGS% json-mqtt-simulator\main.go

echo   Building for macOS (arm64)...
set GOOS=darwin
set GOARCH=arm64
go build -o %BUILD_DIR%\json-mqtt-simulator-macos-arm64 %GO_BUILD_FLAGS% json-mqtt-simulator\main.go

echo.
echo ==================================================
echo      Copying additional files
echo ==================================================
echo   Copying demo.adif...
copy xml-udp-simulator\demo.adif %BUILD_DIR%\

echo   Copying HTML files...
copy live-log.html %BUILD_DIR%\
copy swarm-viewer.html %BUILD_DIR%\

echo.
echo ==================================================
echo Build complete!
echo Binaries and files are located in the '%BUILD_DIR%' directory.
echo ==================================================
echo.

endlocal
pause