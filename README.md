Global Reachability Network Monitor

A simple tool that checks if websites are online and measures response time.

## Features

- Checks if a website is online (UP/DOWN)
- Measures response time (latency)
- Supports custom URLs from user input

## How it works

The tool sends a request to the website and checks:
- if it responds (status)
- how long it takes (ms)

## Installation

```bash
git clone https://github.com/sinkainc3-jpg/global-network-monitor
cd ./global-network-monitor/backend
go run ./cmd/server

