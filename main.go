package main

import (
	"encoding/binary"
	"flag"
	"log"
	"net"
	"time"
)

const ntpEpochOffset = 2208988800

func putNTPTime(b []byte, t time.Time) {
	binary.BigEndian.PutUint32(b[0:4], uint32(t.Unix()+ntpEpochOffset))
	binary.BigEndian.PutUint32(b[4:8], uint32(uint64(t.Nanosecond())*(1<<32)/1e9))
}

func main() {
	listen := flag.String("listen", ":123", "UDP listen address")
	stratum := flag.Int("stratum", 2, "NTP stratum (1-15)")
	flag.Parse()

	if *stratum < 1 || *stratum > 15 {
		log.Fatalf("stratum harus 1-15, dapat: %d", *stratum)
	}

	addr, err := net.ResolveUDPAddr("udp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	log.Printf("time123 listening on udp %s (stratum %d)", *listen, *stratum)

	buf := make([]byte, 128)
	for {
		n, raddr, err := conn.ReadFromUDP(buf)
		if err != nil || n < 48 {
			continue
		}
		recvTime := time.Now()
		var resp [48]byte
		vn := buf[0] & 0x38
		if vn == 0 {
			vn = 4 << 3
		}
		resp[0] = vn | 4              // LI=0, VN klien, Mode=4 (server)
		resp[1] = byte(*stratum)      // Stratum 2 (diterima Android)
		resp[2] = buf[2]              // Poll
		resp[3] = 0xec                // Precision (~1 us)
		copy(resp[12:16], "LOCL")     // Reference ID
		copy(resp[24:32], buf[40:48]) // Originate Timestamp
		putNTPTime(resp[16:24], recvTime)
		putNTPTime(resp[32:40], recvTime)
		putNTPTime(resp[40:48], time.Now())
		_, _ = conn.WriteToUDP(resp[:], raddr)
	}
}
