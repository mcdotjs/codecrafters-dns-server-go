package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"strings"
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
	var resolver string
	flag.StringVar(&resolver, "resolver", "127.0.0.1:2054", "resolver address")
	flag.Parse()
	fmt.Println("resolver: ", resolver)
	msg := newDNSMessage(1234)
	//msg.addQuestion([]byte("\x0ccodecrafters\x02io"), 1, 1)
	//msg.addAnswer([]byte("\x0ccodecrafters\x02io"), 1, 1, 60, 4, []byte{8, 8, 8, 8})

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

		requestHeader, flags, _ := parseHeader(buf[:size])
		// loop requestHeader.QDCOUNT times
		fmt.Println("requestHeader:", requestHeader.QDCOUNT)
		response := msg.createResponse()
		offset := 12
		requestHeader.ANCOUNT = requestHeader.QDCOUNT
		response.appendHeader(*requestHeader)
		opcode := requestHeader.Flags & opcodeMask

		respFlags := uint16(0)
		respFlags |= qrMask                       // QR = 1
		respFlags |= requestHeader.Flags & rdMask // recursion available
		respFlags |= opcode
		if flags.opcode != 0 {
			respFlags |= uint16(4)
		}

		response.appendFlags(respFlags)
		var tempAnswers []Answer
		for qcount := range requestHeader.QDCOUNT {
			fmt.Println(qcount, "kolecko")
			requestHeader.ANCOUNT++
			requestQuestion, _ := parseQuestion(buf[offset:size])
			response.appendQuestion(*requestQuestion)
			//fmt.Println("length", l)

			respAnswer := &Answer{
				Name:   requestQuestion.Name,
				Type:   requestQuestion.Type,
				Class:  requestQuestion.Class,
				TTL:    60,
				Length: 4,
				Data:   []byte{8, 8, 8, 8},
			}
			//fmt.Println("lllll", string(requestQuestion.Name))

			//fmt.Println("rdata??", respAnswer.Data)
			tempAnswers = append(tempAnswers, *respAnswer)
			//		response.appendAnswer(*respAnswer)
		}

		for _, a := range tempAnswers {
			fmt.Println(a, "answers kolecko")
			response.appendAnswer(a)

			resolverUdpAddr, err := net.ResolveUDPAddr("udp", resolver)
			if err != nil {
				fmt.Println("Failed to resolve UDP address:", err)
				return
			}
			conn, _ := net.DialUDP("udp", nil, resolverUdpAddr)
			resolverResponse := []byte{}
			conn.Write(response.value)
			conn.Read(resolverResponse)
			fmt.Println(resolverResponse)
			//response.forwardAnswer(a, resolver)
		}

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
func parseQuestion(b []byte) (*Question, int) {
	fmt.Println("len", len(b))
	q := &Question{}
	i := 0
	var labels []string

	for {
		// fmt.Println("start: ", i)
		l := int(b[i])
		if l == 0 {
			i++
			break
		}
		i++
		labels = append(labels, string(b[i:i+l]))
		i += l
		// fmt.Println("end: ", i)
	}

	q.Name = []byte(strings.Join(labels, "."))
	q.Type = binary.BigEndian.Uint16(b[i : i+2])
	q.Class = binary.BigEndian.Uint16(b[i+2 : i+4])

	return q, i + 4
}
func parseAnswer(b []byte) *Answer {
	var a = &Answer{}
	var c int
	var res string
	for {
		ch := b[c]
		if ch == byte('\x00') {
			break
		}
		fmt.Println(c, "__", (rune(ch)))
		res += string(ch)
		c++
	}
	a.Name = b[:c]
	k := c + 1
	a.Type = binary.BigEndian.Uint16(b[k : k+2])
	a.Class = binary.BigEndian.Uint16(b[k+2 : k+4])

	var idx int = k + 4
	a.TTL = binary.BigEndian.Uint32(b[idx : idx+4])

	idx += 4
	a.Length = binary.BigEndian.Uint16(b[idx : idx+2])

	idx += 2
	a.Data = b[idx : idx+int(a.Length)]
	fmt.Println("ANSWER", string(a.Name), a.Type, a.Class, a.Data, res)
	return a

}

func parseQuetion(b []byte) (*Question, int) {
	var q = &Question{}
	var res string
	var length int = 0
	var i int = 0
	for {
		length = int(b[i])
		if length == 0 {
			i++
			break
		}
		i++
		res += string(b[i : i+length])
		if length > 0 {
			res += "."
		}
		i += length
	}
	q.Name = []byte(res)
	q.Type = binary.BigEndian.Uint16(b[i : i+2])
	q.Class = binary.BigEndian.Uint16(b[i+2 : i+4])
	fmt.Println("QUESTION", string(q.Name), q.Type, q.Class, res)
	return q, i + 4
}

func parseHeader(b []byte) (*Header, *HeaderFlags, error) {
	if len(b) < 12 {
		return nil, nil, fmt.Errorf("header has to be 12 bytes")
	}
	var h = &Header{}
	fmt.Println(h.QDCOUNT)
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

	if v.opcode != 0 {
		v.rcode = 4
	}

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

func (r *Response) forwardAnswer(a Answer, resolver string) {
	fmt.Println("answers forwarding start")
	resolverUdpAddr, err := net.ResolveUDPAddr("udp", resolver)
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConnResolver, err := net.ListenUDP("udp", resolverUdpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConnResolver.Close()

	buf := make([]byte, 512)

	msg := newDNSMessage(1234)

	for {
		size, source, err := udpConnResolver.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		requestHeader, flags, _ := parseHeader(buf[:size])
		fmt.Println("requestHeader:", requestHeader.QDCOUNT)
		response := msg.createResponse()
		offset := 12
		requestHeader.ANCOUNT = requestHeader.QDCOUNT
		response.appendHeader(*requestHeader)
		opcode := requestHeader.Flags & opcodeMask

		respFlags := uint16(0)
		respFlags |= qrMask                       // QR = 1
		respFlags |= requestHeader.Flags & rdMask // recursion available
		respFlags |= opcode
		if flags.opcode != 0 {
			respFlags |= uint16(4)
		}

		response.appendFlags(respFlags)
		var tempAnswers []Answer
		for qcount := range requestHeader.QDCOUNT {
			fmt.Println(qcount, "kolecko")
			requestHeader.ANCOUNT++
			requestQuestion, _ := parseQuestion(buf[offset:size])
			response.appendQuestion(*requestQuestion)
			//fmt.Println("length", l)

			respAnswer := &Answer{
				Name:   requestQuestion.Name,
				Type:   requestQuestion.Type,
				Class:  requestQuestion.Class,
				TTL:    60,
				Length: 4,
				Data:   []byte{8, 8, 8, 8},
			}
			//fmt.Println("lllll", string(requestQuestion.Name))

			//fmt.Println("rdata??", respAnswer.Data)
			tempAnswers = append(tempAnswers, *respAnswer)
			response.appendAnswer(*respAnswer)
		}

		fmt.Println(a, "answers forwarding end")

		_, err = udpConnResolver.WriteToUDP(response.value, source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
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
func encodeName(name string) []byte {
	var out []byte
	var splits = strings.Split(name, ".")
	for _, p := range splits {
		out = append(out, byte(len(p)))
		//nice
		out = append(out, []byte(p)...)
	}
	out = append(out, 0)
	return out
}
func (r *Response) appendQuestion(q Question) {
	r.value = append(r.value, encodeName(string(q.Name))...)
	//bs!!
	//r.value = append(r.value, q.Name...)
	//r.value = append(r.value, byte('\x00'))

	classAndType := make([]byte, 4)
	binary.BigEndian.PutUint16(classAndType[0:2], q.Type)
	binary.BigEndian.PutUint16(classAndType[2:4], q.Class)
	r.value = append(r.value, classAndType...)
}

func (r *Response) appendAnswer(a Answer) {
	fmt.Println("NAME: append: ", string(a.Name))
	r.value = append(r.value, encodeName(string(a.Name))...)
	fmt.Println("response: append: ", string(r.value))
	// r.value = append(r.value, a.Name...)
	// r.value = append(r.value, byte('\x00'))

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
