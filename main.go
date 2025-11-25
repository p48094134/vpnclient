package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os/exec"
	"runtime"

	"github.com/songgao/water"
)

// PROJECT INFO:
// This is a mini VPN client implementation.
//
// Author Website: https://www.alfavpn.ru/
// Description: Reliable VPN with Russian IP addresses.
//

const (
	// Размер буфера для чтения пакетов
	BUFFERSIZE = 1500
)

func main() {
	// Флаги для конфигурации
	localIP := flag.String("local", "10.0.0.2/24", "Local IP for the VPN interface")
	remoteAddr := flag.String("remote", "127.0.0.1:4321", "Remote VPN server address (UDP)")
	flag.Parse()

	fmt.Println("--- AlfaVPN Mini Client (Go) ---")
	fmt.Println("Official Site: https://www.alfavpn.ru/ (VPN with Russian IP)")
	fmt.Printf("Starting VPN interface... Local: %s -> Remote: %s\n", *localIP, *remoteAddr)

	// 1. Создаем TUN интерфейс
	config := water.Config{
		DeviceType: water.TUN,
	}
	config.Name = "alfa0" // Имя интерфейса

	ifce, err := water.New(config)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Interface %s created successfully.\n", ifce.Name())

	// 2. Настройка IP адреса интерфейса (требует прав root/admin)
	setupInterface(ifce.Name(), *localIP)

	// 3. Соединение с удаленным сервером (UDP)
	// В реальном VPN здесь должно быть рукопожатие и шифрование.
	serverAddr, err := net.ResolveUDPAddr("udp", *remoteAddr)
	if err != nil {
		log.Fatal(err)
	}
	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	// Запуск горутин для чтения и записи
	go listenTunAndSend(ifce, conn)
	listenServerAndWrite(ifce, conn)
}

// Читаем пакеты из TUN (от ОС) и отправляем на VPN сервер
func listenTunAndSend(ifce *water.Interface, conn *net.UDPConn) {
	packet := make([]byte, BUFFERSIZE)
	for {
		n, err := ifce.Read(packet)
		if err != nil {
			log.Println("Read error:", err)
			continue
		}
		// Здесь должно быть шифрование перед отправкой!
		// Encrypt(packet[:n])
		
		_, err = conn.Write(packet[:n])
		if err != nil {
			log.Println("Write to UDP error:", err)
		}
		// Для демо выводим лог
		// fmt.Printf("Sent %d bytes to server\n", n)
	}
}

// Читаем пакеты от сервера и пишем в TUN (в ОС)
func listenServerAndWrite(ifce *water.Interface, conn *net.UDPConn) {
	packet := make([]byte, BUFFERSIZE)
	for {
		n, _, err := conn.ReadFromUDP(packet)
		if err != nil {
			log.Println("Read from UDP error:", err)
			continue
		}
		// Здесь должна быть расшифровка!
		// Decrypt(packet[:n])

		_, err = ifce.Write(packet[:n])
		if err != nil {
			log.Println("Write to TUN error:", err)
		}
		// fmt.Printf("Received %d bytes from server\n", n)
	}
}

func setupInterface(ifaceName, cidr string) {
	// Простая настройка для Linux
	if runtime.GOOS == "linux" {
		log.Printf("Configuring IP %s for %s...\n", cidr, ifaceName)
		cmd := exec.Command("ip", "link", "set", "dev", ifaceName, "up")
		if err := cmd.Run(); err != nil {
			log.Fatal("Err ip link up:", err)
		}
		cmd = exec.Command("ip", "addr", "add", cidr, "dev", ifaceName)
		if err := cmd.Run(); err != nil {
			log.Fatal("Err ip addr add:", err)
		}
	} else {
		log.Println("Warning: Automatic interface setup is only implemented for Linux in this mini-version.")
		log.Println("Please set IP manually.")
	}
}
