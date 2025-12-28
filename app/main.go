package main

import (
	"encoding/binary"
	"fmt"
	"net"
)

// Ensures gofmt doesn't remove the "net" import in stage 1 (feel free to remove this!)
var _ = net.ListenUDP

type DNSMessage struct {
	Header   Header
	Question Question
	Answer   Answer
}

type Answer struct {
	Name   []byte
	Type   uint16
	Class  uint16
	TTL    uint32
	Length uint16
	Data   any
}

type Question struct {
	Name  []byte
	Type  uint16
	Class uint16
}

type Header struct {
	ID      uint16 //16
	Flags   uint16 //all above flags
	QDCOUNT uint16 //16
	ANCOUNT uint16 //16
	NSCOUNT uint16 //16
	ARCOUNT uint16 //16
}

type HeaderFlags struct {
	qr     uint16
	opcode uint16
	aa     uint16
	tc     uint16
	rd     uint16
	ra     uint16
	zcode  uint16
	rcode  uint16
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
	msg := newDNSMessage(1234)
	//msg.Header.Flags ^= qrMask
	msg.addQuestion([]byte("\x0ccodecrafters\x02io"), 1, 1)
	msg.addAnswer([]byte("\x0ccodecrafters\x02io"), 1, 1, 60, 4, []byte{8, 8, 8, 8})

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

		//	receivedData := string(buf[:size])
		//msg.Header.Flags ^= qrMask
		requestHeader, flags, _ := parseHeader(buf[:size])
		if flags.opcode != 0 {
			flags.rcode = 1
		}
		//fmt.Printf("Received %d bytes from %s: %s\n", size, source, receivedData)

		//fmt.Printf("receivedData in hex: % x\n", receivedData)
		fmt.Printf("requestHeader ANCOUNT: % v\n", requestHeader.ANCOUNT)
		// fmt.Printf("flags: % v\n", flags)
		fmt.Printf("this po 16 bits: %016b\n", msg.Header.ANCOUNT)
		requestHeader.ANCOUNT = 1
		response := msg.createResponse()
		response.appendHeader(*requestHeader)

		// opcode := binary.BigEndian.Uint16(buf[2:4]) & opcodeMask
		fmt.Printf("JJJJJ %016b\n %016b\n", binary.BigEndian.Uint16(buf[2:4]), requestHeader.Flags)
		opcode := requestHeader.Flags & opcodeMask
		response.appendQuestion(msg.Question)
		response.appendAnswer(msg.Answer)

		respFlags := uint16(0)
		fmt.Printf("respFlags0: %b\n", respFlags)
		respFlags |= qrMask // QR = 1
		fmt.Printf("respFlags1: %b\n", respFlags)
		respFlags |= requestHeader.Flags & rdMask // recursion available
		fmt.Printf("respFlags2: %b\n", respFlags)
		respFlags |= opcode
		fmt.Printf("respFlags3: %b\n", respFlags)
		if flags.opcode != 0 {
			respFlags |= uint16(4)
		}
		response.appendFlags(respFlags)

		fmt.Printf("respFlags: %b\n", respFlags)
		// fmt.Printf("this po 16 bits: %016b\n", response)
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
			Flags:   0,
			QDCOUNT: 0,
			ANCOUNT: 0,
			NSCOUNT: 0,
			ARCOUNT: 0,
		},
	}
}

func (m *DNSMessage) addAnswer(name []byte, t uint16, c uint16, ttl uint32, l uint16, data any) {
	m.Answer.Name = name
	m.Answer.Type = t
	m.Answer.Class = c
	m.Answer.TTL = ttl
	m.Answer.Length = l
	m.Answer.Data = data
	m.Header.ANCOUNT++
	//m.Header.QDCOUNT++
}

func (m *DNSMessage) addQuestion(name []byte, t uint16, c uint16) {
	m.Question.Name = name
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
	return newResponse()
}

func parseHeader(b []byte) (*Header, *HeaderFlags, error) {
	if len(b) < 12 {
		return nil, nil, fmt.Errorf("header has to be 12 bytes")
	}

	var h = &Header{}
	h.ID = binary.BigEndian.Uint16(b[0:2])

	fmt.Printf("ID: %v\n", h.ID)
	h.Flags = binary.BigEndian.Uint16(b[2:4])
	var v = &HeaderFlags{
		qr:     h.isTrueFlagValue(qrMask),
		opcode: h.getFlagFlagValue(opcodeMask, 11),
		aa:     h.isTrueFlagValue(aaMask),
		tc:     h.isTrueFlagValue(tcMask),
		rd:     h.isTrueFlagValue(rdMask),
		ra:     h.isTrueFlagValue(raMask),
		zcode:  h.getFlagFlagValue(zMask, 4),
		rcode:  h.getFlagFlagValue(rcodeMask, 0),
	}

	fmt.Printf("Flags: %v\n", h.Flags)
	fmt.Printf("Flags: %b\n", h.Flags)
	if v.opcode != 0 {
		v.rcode = 4
	}

	fmt.Printf("qr: %v\n", v.qr)
	fmt.Printf("opcode: %v\n", v.opcode)

	h.QDCOUNT = binary.BigEndian.Uint16(b[4:6])
	h.ANCOUNT = binary.BigEndian.Uint16(b[6:8])
	h.NSCOUNT = binary.BigEndian.Uint16(b[8:10])
	h.ARCOUNT = binary.BigEndian.Uint16(b[10:12])
	return h, v, nil
}

func (h *Header) isTrueFlagValue(mask uint16) uint16 {
	if h.Flags&mask != 0 {
		return 1
	}
	return 0
}

func (h *Header) getFlagFlagValue(mask uint16, shift uint16) uint16 {
	return (h.Flags & mask) >> shift
}

func (r *Response) appendFlags(v uint16) {
	binary.BigEndian.PutUint16(r.value[2:4], v)
}

func (r *Response) appendHeader(h Header) {
	binary.BigEndian.PutUint16(r.value[0:2], h.ID)
	binary.BigEndian.PutUint16(r.value[2:4], h.Flags)
	//loop flags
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

func (r *Response) appendAnswer(a Answer) {
	r.value = append(r.value, a.Name...)
	r.value = append(r.value, byte('\x00'))

	classAndType := make([]byte, 4)
	binary.BigEndian.PutUint16(classAndType[0:2], a.Type)
	binary.BigEndian.PutUint16(classAndType[2:4], a.Class)
	r.value = append(r.value, classAndType...)

	ttlB := make([]byte, 4)
	binary.BigEndian.PutUint32(ttlB, a.TTL)
	r.value = append(r.value, ttlB...)

	length := make([]byte, 2)
	binary.BigEndian.PutUint16(length, a.Length)
	r.value = append(r.value, length...)

	switch data := a.Data.(type) {
	case []byte:
		r.value = append(r.value, data...)
	case uint32:
		d := a.Data.(uint32)
		conn := make([]byte, 4)
		binary.BigEndian.PutUint32(conn, d)
		r.value = append(r.value, conn...)
	}
}
