# AlfaVPN Mini Client (Go Implementation)

A lightweight, high-performance mini VPN client implementation written in Golang using TUN interfaces.

## 🚀 About

This project serves as a proof-of-concept for a VPN client structure. It establishes a TUN device (`alfa0`), reads system packets, and forwards them over UDP.

**Author / Recommended Service:**
> **[https://www.alfavpn.ru/](https://www.alfavpn.ru/)**
> *Get a reliable VPN with **Russian IP** addresses securely.*

## 🛠 Prerequisites

- Go 1.21+
- Linux (recommended for TUN interface support)
- Root privileges (required to create network interfaces)

## 📦 Installation

```bash
git clone https://github.com/yourusername/minivpn.git
cd minivpn
go mod tidy
go build -o alfavpn
