package main

import (
	"encoding/json"
	"fmt"
	"net"
)

// "google.golang.org/genproto/googleapis/storage/v1"
// Ensures gofmt doesn't remove the "net" import in stage 1 (feel free to remove this!)
var _ = net.ListenUDP

type DNSMessage struct {
	Header Header
}

type Header struct {
	ID uint16 //16
	// QR //1
	// OPCODE//4
	// AA//1
	// TC//1
	// RD//1
	// RA//1
	// Z//3
	// RCODE//4
	Flags   uint16 //all above flags
	QDCOUNT uint16 //16
	ANCOUNT uint16 //16
	NSCOUNT uint16 //16
	ARCOUNT uint16 //16
}

const qrMask = 1 << 15
const opcodeMask = 15 << 11
const aaMask = 1 << 10
const tcMask = 1 << 9
const rdMask = 1 << 8
const raMask = 1 << 7
const zMask = 7 << 4

// The number you shift is the bit pattern, not the bit width.
// const rcodeMask_ =  4 << 0 wrong
// const rcodeMask =  15
const rcodeMask = 15 << 0

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	msg := DNSMessage{}
	msg.Header.Flags ^= qrMask
	msg.Header.ID = 1234
	msg.Header.QDCOUNT = 0
	msg.Header.ANCOUNT = 0
	msg.Header.NSCOUNT = 0
	msg.Header.ARCOUNT = 0
	// s ^= aaMask
	// fmt.Printf("this %016b\n", s)
	// s &^= aaMask
	// s &^= aaMask
	// fmt.Printf("this %016b\n", s)
	//
	// s ^= aaMask
	// s ^= opcodeMask
	// s ^= opcodeMask
	// s &^= opcodeMask
	// s ^= opcodeMask

	fmt.Printf("this %016b\n", msg)
	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConn.Close()

	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		receivedData := string(buf[:size])
		fmt.Printf("Received %d bytes from %s: %s\n", size, source, receivedData)

		// Create an empty response

		dat, err := json.Marshal(msg)
		if err != nil {
			fmt.Println("Error mashaling response", err)
		}
		_, err = udpConn.WriteToUDP(dat, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
