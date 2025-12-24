package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

// "google.golang.org/genproto/googleapis/storage/v1"
// Ensures gofmt doesn't remove the "net" import in stage 1 (feel free to remove this!)
var _ = net.ListenUDP

type DNSMessage struct {
	Header   Header
	Question Question
}

type Question struct {
	Name  []byte
	Type  uint16
	Class uint16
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

	msg.Question.Name = []byte("\x0ccodecrafters\x02io")
	msg.Question.Type = 1
	msg.Question.Class = 1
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

	fmt.Printf("this po 16 bits: %016b\n", msg)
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
		response := make([]byte, 12) // Header is always 12 bytes   │
		// Write header fields in big-endian order
		// response[0] = byte(msg.Header.ID >> 8)
		// response[1] = byte(msg.Header.ID)
		// response[2] = byte(msg.Header.Flags >> 8)
		// response[3] = byte(msg.Header.Flags)
		// response[4] = byte(msg.Header.QDCOUNT >> 8)
		// response[5] = byte(msg.Header.QDCOUNT)
		// response[6] = byte(msg.Header.ANCOUNT >> 8)
		// response[7] = byte(msg.Header.ANCOUNT)
		// response[8] = byte(msg.Header.NSCOUNT >> 8)
		// response[9] = byte(msg.Header.NSCOUNT)
		// response[10] = byte(msg.Header.ARCOUNT >> 8)
		// response[11] = byte(msg.Header.ARCOUNT)
		//OR
		binary.BigEndian.PutUint16(response[0:2], msg.Header.ID)
		binary.BigEndian.PutUint16(response[2:4], msg.Header.Flags)
		binary.BigEndian.PutUint16(response[4:6], msg.Header.QDCOUNT)
		binary.BigEndian.PutUint16(response[6:8], msg.Header.ANCOUNT)
		binary.BigEndian.PutUint16(response[8:10], msg.Header.NSCOUNT)
		binary.BigEndian.PutUint16(response[10:12], msg.Header.ARCOUNT)

		response = append(response, msg.Question.Name...)
		response = append(response, byte('\x00'))

		classAndType := make([]byte, 4)
		binary.BigEndian.PutUint16(classAndType[0:2], msg.Question.Type)
		binary.BigEndian.PutUint16(classAndType[2:4], msg.Question.Class)
		response = append(response, classAndType...)

		fmt.Printf("this po 16 bits: %016b\n", response)
		_, err = udpConn.WriteToUDP(response, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
