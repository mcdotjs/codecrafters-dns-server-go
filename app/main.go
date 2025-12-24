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

	msg := newDNSMessage(1234)
	msg.Header.Flags ^= qrMask
	msg.addQuestion([]byte("\x0ccodecrafters\x02io"), 1, 1)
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

		response := msg.createResponse()
		response.appendHeader(msg.Header)
		response.appendQuestion(msg.Question)

		fmt.Printf("this po 16 bits: %016b\n", response)
		_, err = udpConn.WriteToUDP(response.value, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}

func newDNSMessage(id uint16) *DNSMessage {
	return &DNSMessage{
		Header: Header{
			ID:      id,
			QDCOUNT: 0,
			ANCOUNT: 0,
			NSCOUNT: 0,
			ARCOUNT: 0,
		},
	}
}

// func (m *DNSMessage) addHeader(name []byte, t uint16, c uint16) {
// 	m.Header
// }

func (m *DNSMessage) addQuestion(name []byte, t uint16, c uint16) {
	m.Question.Name = name //[]byte("\x0ccodecrafters\x02io")
	m.Question.Type = t
	m.Question.Class = c
	m.Header.QDCOUNT++
}

type Response struct {
	value []byte
}

func newResponse() *Response {
	v := make([]byte, 12)
	return &Response{
		value: v,
	}
}

func (m *DNSMessage) createResponse() *Response {
	return newResponse() //make([]byte, 12) // Header is always 12 bytes   │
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

	// response.value = append(response.value, m.Question.Name...)
	// response.value = append(response.value, byte('\x00'))
	//
	// classAndType := make([]byte, 4)
	// binary.BigEndian.PutUint16(classAndType[0:2], m.Question.Type)
	// binary.BigEndian.PutUint16(classAndType[2:4], m.Question.Class)
	// response.value = append(response.value, classAndType...)
	//return response
}

func (r *Response) appendHeader(h Header) {
	binary.BigEndian.PutUint16(r.value[0:2], h.ID)
	binary.BigEndian.PutUint16(r.value[2:4], h.Flags)
	binary.BigEndian.PutUint16(r.value[4:6], h.QDCOUNT)
	binary.BigEndian.PutUint16(r.value[6:8], h.ANCOUNT)
	binary.BigEndian.PutUint16(r.value[8:10], h.NSCOUNT)
	binary.BigEndian.PutUint16(r.value[10:12], h.ARCOUNT)
}


func (r *Response) appendQuestion(q Question) {
	r.value = append(r.value, q.Name...)
	r.value = append(r.value, byte('\x00'))

	classAndType := make([]byte, 4)
	binary.BigEndian.PutUint16(classAndType[0:2], q.Type)
	binary.BigEndian.PutUint16(classAndType[2:4], q.Class)
	r.value = append(r.value, classAndType...)
}

