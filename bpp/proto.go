package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// read follows what the server sends the bot (Beta 1.7.3 packets) for the one thing a client must answer:
// a position packet (it spawned, respawned or was teleported) is echoed back, or the server ignores its moves.
func (c *conn) read(r io.Reader) {
	p := proto{bufio.NewReaderSize(r, 64<<10)}
	defer func() {
		if e := recover(); e != nil && e != io.EOF && e != io.ErrUnexpectedEOF && !c.gone.Load() {
			fmt.Println("bots:", c.name, "can't follow the server's packets:", e)
		}
		io.Copy(io.Discard, r)
	}()
	for {
		id := p.u8()
		switch id {
		case 0x00:
		case 0x01:
			p.skip(4)
			p.str()
			p.skip(9)
		case 0x02, 0x03, 0xFF:
			p.str()
		case 0x04:
			p.skip(8)
		case 0x05:
			p.skip(10)
		case 0x06:
			p.skip(12)
		case 0x08:
			p.skip(2)
		case 0x09, 0x0A, 0x46, 0x65:
			p.skip(1)
		case 0x0B:
			p.skip(33)
		case 0x0C:
			p.skip(9)
		case 0x0D:
			x, _, y, z := p.f64(), p.f64(), p.f64(), p.f64()
			p.skip(9)
			c.mu.Lock()
			c.tp = &[3]float64{x, y, z}
			c.mu.Unlock()
		case 0x11:
			p.skip(14)
		case 0x12, 0x13, 0x26:
			p.skip(5)
		case 0x14:
			p.skip(4)
			p.str()
			p.skip(16)
		case 0x15:
			p.skip(24)
		case 0x16, 0x27:
			p.skip(8)
		case 0x17:
			p.skip(17)
			if p.i32() > 0 {
				p.skip(6)
			}
		case 0x18:
			p.skip(19)
			p.meta()
		case 0x19:
			p.skip(4)
			p.str()
			p.skip(16)
		case 0x1B, 0x22:
			p.skip(18)
		case 0x1C:
			p.skip(10)
		case 0x1D, 0x1E:
			p.skip(4)
		case 0x1F:
			p.skip(7)
		case 0x20:
			p.skip(6)
		case 0x21:
			p.skip(9)
		case 0x28:
			p.skip(4)
			p.meta()
		case 0x32:
			p.skip(9)
		case 0x33:
			p.skip(13)
			p.skip(int(p.i32()))
		case 0x34:
			p.skip(8)
			p.skip(int(p.i16()) * 4)
		case 0x35:
			p.skip(11)
		case 0x36:
			p.skip(12)
		case 0x3C:
			p.skip(28)
			p.skip(int(p.i32()) * 3)
		case 0x3D, 0x47:
			p.skip(17)
		case 0x64:
			p.skip(2)
			p.skip(int(p.i16()))
			p.skip(1)
		case 0x67:
			p.skip(3)
			p.item()
		case 0x68:
			p.skip(1)
			for n := p.i16(); n > 0; n-- {
				p.item()
			}
		case 0x69:
			p.skip(5)
		case 0x6A:
			p.skip(4)
		case 0x82:
			p.skip(10)
			for i := 0; i < 4; i++ {
				p.str()
			}
		case 0x83:
			p.skip(4)
			p.skip(int(p.u8()))
		case 0xC8:
			p.skip(5)
		default:
			panic(fmt.Sprintf("packet 0x%02x", id))
		}
	}
}

type proto struct{ r *bufio.Reader }

func (p proto) skip(n int) {
	if _, err := p.r.Discard(n); err != nil {
		panic(err)
	}
}

func (p proto) bytes(n int) []byte {
	b := make([]byte, n)
	if _, err := io.ReadFull(p.r, b); err != nil {
		panic(err)
	}
	return b
}

func (p proto) u8() byte     { return p.bytes(1)[0] }
func (p proto) i16() int16   { return int16(binary.BigEndian.Uint16(p.bytes(2))) }
func (p proto) i32() int32   { return int32(binary.BigEndian.Uint32(p.bytes(4))) }
func (p proto) f64() float64 { return math.Float64frombits(binary.BigEndian.Uint64(p.bytes(8))) }
func (p proto) str()         { p.skip(int(p.i16()) * 2) }

func (p proto) item() {
	if p.i16() >= 0 {
		p.skip(3)
	}
}

func (p proto) meta() {
	for {
		x := p.u8()
		if x == 127 {
			return
		}
		switch x >> 5 {
		case 0:
			p.skip(1)
		case 1:
			p.skip(2)
		case 2, 3:
			p.skip(4)
		case 4:
			p.str()
		case 5:
			p.skip(5)
		case 6:
			p.skip(12)
		}
	}
}
