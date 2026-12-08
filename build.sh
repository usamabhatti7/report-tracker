#!/bin/sh
# Builds ReportTracker.exe and the installer (ReportTracker-Setup-<version>.exe) for Windows. Needs Go.
set -e
VERSION=$(cat VERSION)
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
LD="-H windowsgui -s -w"
go build -ldflags "$LD -X main.Version=$VERSION" -o ReportTracker.exe .
mkdir -p installer/payload
cp ReportTracker.exe logo.svg icon.ico installer/payload/
go build -ldflags "$LD -X main.version=$VERSION" -o "ReportTracker-Setup-$VERSION.exe" ./installer
echo "Built ReportTracker.exe and ReportTracker-Setup-$VERSION.exe"
