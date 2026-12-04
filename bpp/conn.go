package main

/*
#include "api.h"
*/
import "C"

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"unicode/utf16"

	"github.com/esora512/mc_bot_control/bot"
	"github.com/leNicDev/retromc/inventory"
)

// conn: a bot's player. Its client is the other end of a socket the server reads like any client's; the addon
// writes Beta 1.7.3 packets to it, and reads the state through the API (from what the server sends, only where
// it puts the bot: see proto.go).
type conn struct {
	name    string
	f       *os.File
	p       *C.bp_player
	state   int
	ticks   int // since the last packet
	gone    atomic.Bool
	x, y, z float64 // what the server has, as of the last Refresh or Sync
	yaw     float32
	pitch   float32
	hp      int16
	slot    int16
	inv     [45]inventory.Item
	shots   []*arrow
	hitBy   int32 // who hurt it last, and when (World.tick)
	hitAt   int64
	mu      sync.Mutex
	tp      *[3]float64 // where the server put it, to answer
}

const (
	human      = iota - 1 // a real player's body (who gave a /bot command)
	connecting            // logging in, until the server sends its position (its spawn chunks are there)
	live
)

var debug = os.Getenv("BOT_DEBUG") != ""

func cOf(b *bot.Body) *conn { return b.Handle.(*conn) }

func pkt(id byte, fields ...any) []byte {
	var buf bytes.Buffer
	buf.WriteByte(id)
	for _, f := range fields {
		if s, ok := f.(string); ok {
			u := utf16.Encode([]rune(s))
			binary.Write(&buf, binary.BigEndian, int16(len(u)))
			binary.Write(&buf, binary.BigEndian, u)
			continue
		}
		binary.Write(&buf, binary.BigEndian, f)
	}
	return buf.Bytes()
}

func (c *conn) send(b []byte) {
	if c.f != nil && !c.gone.Load() {
		c.f.Write(b)
		c.ticks = 0
		C.bpProcessLocalInput(c.p) // (once it's playing) so what it does happens now, as the bot expects
	}
}

func (c *conn) entity() *C.bp_entity { return C.bpPlayerEntity(c.p) }

func (c *conn) sendMove(x, y, z float64, yaw, pitch float32) {
	c.send(pkt(0x0D, x, y, y+1.62, z, yaw, pitch, true))
}

// ---------------------------------------------------------------- the body

func (w *World) Spawn(b *bot.Body) error {
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	syscall.SetNonblock(fds[0], true)
	c := &conn{name: b.Username, f: os.NewFile(uintptr(fds[1]), b.Username), hp: b.HP, slot: -1}
	for i := range c.inv {
		c.inv[i] = inventory.Item{TypeId: -2} // (nothing the server has: Sync sends every slot)
	}
	c.p = C.bpConnectLocal(C.int(fds[0]))
	if c.p == nil {
		c.f.Close()
		syscall.Close(fds[0])
		return fmt.Errorf("the server didn't take the connection")
	}
	go func() {
		c.read(c.f)
		c.gone.Store(true)
	}()
	b.Handle = c
	c.send(pkt(0x02, b.Username))
	c.send(pkt(0x01, int32(14), b.Username, int64(0), int8(0)))
	return nil
}

func (w *World) Despawn(b *bot.Body) {
	c := cOf(b)
	delete(w.conns, b.EntityId)
	c.send(pkt(0xFF, "Quitting"))
	c.gone.Store(true)
	c.f.Close()
}

func (w *World) Present(b *bot.Body) bool {
	c := cOf(b)
	return !c.gone.Load() && (c.state == connecting || w.online[c.p])
}

// bodyOf: a real player as a Body (commands take the sender's)
func (w *World) bodyOf(p *C.bp_player) *bot.Body {
	b := &bot.Body{Username: goString(C.bpUsername(p)), Inventory: inventory.NewInventory(45),
		HotbarSlot: inventory.HotbarStart + int16(C.bpHeldSlot(p))}
	c := &conn{p: p, state: human}
	b.Handle = c
	if pl := playerOf(p); pl != nil {
		b.EntityId, b.Dimension = pl.EntityId, pl.Dimension
	}
	c.state = live
	w.Refresh(b)
	c.state = human
	return b
}

func (w *World) Refresh(b *bot.Body) {
	c := cOf(b)
	if !w.Present(b) {
		return
	}
	e := c.entity()
	c.mu.Lock()
	tp := c.tp
	c.tp = nil
	c.mu.Unlock()
	if c.state == connecting {
		_, dim, ok := playing(c.p)
		if tp == nil || !ok {
			return
		}
		if C.bpHealth(e) <= 0 { // it died last time: it respawns first (in the server's turn), and gets a new position
			c.f.Write(pkt(0x09, int8(0)))
			return
		}
		c.sendMove(tp[0], tp[1], tp[2], 0, 0)
		if w.spawn == nil {
			w.spawn = tp
		}
		b.EntityId, b.Dimension = int32(C.bpId(e)), dim
		w.conns[b.EntityId] = c
		C.bpSetPosition(e, C.bp_vec3{x: C.double(b.X), y: C.double(b.Y), z: C.double(b.Z)})
		c.x, c.y, c.z = b.X, b.Y, b.Z
		c.yaw, c.pitch = b.Yaw+1, b.Pitch // (Sync sends the look)
		c.hp = int16(C.bpHealth(e))
		c.state = live
		return
	}
	if tp != nil { // the server moved it (a teleport): a client says it's there
		c.sendMove(tp[0], tp[1], tp[2], b.Yaw, b.Pitch)
		b.X, b.Y, b.Z, c.x, c.y, c.z = tp[0], tp[1], tp[2], tp[0], tp[1], tp[2]
	}
	p := C.bpPosition(e)
	if x, y, z := float64(p.x), float64(p.y), float64(p.z); x != c.x || y != c.y || z != c.z {
		if debug {
			fmt.Printf("tick %d %s moved by the server: %.2f %.2f %.2f -> %.2f %.2f %.2f\n", w.tick, b.Username, c.x, c.y, c.z, x, y, z)
		}
		b.X, b.Y, b.Z, c.x, c.y, c.z = x, y, z, x, y, z
	}
	if hp := int16(C.bpHealth(e)); hp != c.hp {
		b.HP, c.hp = hp, hp
	}
	for i := range c.inv { // (a slot the bot changed since its last Sync keeps its change)
		var s C.bp_item_stack
		if C.bpGetSlot(c.p, C.int(i), &s) {
			if it := itemOf(s); it != c.inv[i] {
				c.inv[i], b.Inventory.Items[i] = it, it
			}
		}
	}
	if wd := C.bpEntityWorld(e); wd != nil {
		b.Dimension = int32(C.bpDimension(wd))
	}
	b.LastAttacker, b.LastAttacked = c.hitBy, c.hitAt
}

func (w *World) Sync(b *bot.Body) {
	c := cOf(b)
	if c.state == human {
		w.syncInventory(b)
		return
	}
	if c.state != live || !w.Present(b) {
		return
	}
	e := c.entity()
	if b.X != c.x || b.Y != c.y || b.Z != c.z || b.Yaw != c.yaw || b.Pitch != c.pitch {
		if dx, dy, dz := b.X-c.x, b.Y-c.y, b.Z-c.z; dx*dx+dy*dy+dz*dz > 64 {
			C.bpSetPosition(e, C.bp_vec3{x: C.double(b.X), y: C.double(b.Y), z: C.double(b.Z)})
		}
		c.sendMove(b.X, b.Y, b.Z, b.Yaw, b.Pitch)
		c.x, c.y, c.z, c.yaw, c.pitch = b.X, b.Y, b.Z, b.Yaw, b.Pitch
	} else if c.ticks++; c.ticks >= 20 {
		c.send(pkt(0x0A, true)) // something every second, or the server times it out
	}
	if b.HP != c.hp && b.HP > 0 {
		C.bpSetHealth(e, C.int(b.HP))
		c.hp = b.HP
	}
	w.syncInventory(b)
	if b.HotbarSlot != c.slot && b.HotbarSlot >= inventory.HotbarStart && b.HotbarSlot <= inventory.HotbarEnd {
		c.send(pkt(0x10, int16(b.HotbarSlot-inventory.HotbarStart)))
		c.slot = b.HotbarSlot
	}
}

func (w *World) Kill(b *bot.Body) {
	if e := cOf(b).entity(); e != nil {
		C.bpDamage(e, nil, 1000, C.BP_DAMAGE_COMMAND)
	}
	w.Refresh(b)
}

func (w *World) Hurt(b *bot.Body, dmg int16, cause string) {
	if e := cOf(b).entity(); e != nil {
		C.bpDamage(e, nil, C.int(dmg), C.BP_DAMAGE_FALL)
	}
	w.Refresh(b)
}

// ---------------------------------------------------------------- actions (packets: the server handles them next tick)

func (w *World) act(b *bot.Body, p []byte) {
	w.Sync(b)
	if debug && p[0] != 0x12 {
		fmt.Printf("tick %d %s at %.2f %.2f %.2f sends % x\n", w.tick, b.Username, b.X, b.Y, b.Z, p)
	}
	if cOf(b).state == live {
		cOf(b).send(p)
	}
}

func (w *World) held(b *bot.Body) inventory.Item {
	if b.HotbarSlot >= 0 && int(b.HotbarSlot) < len(b.Inventory.Items) {
		return b.Inventory.Items[b.HotbarSlot]
	}
	return inventory.EmptyItem()
}

// use: the place packet, with what it holds
func (w *World) use(b *bot.Body, x int32, y int8, z int32, face int8) {
	it := w.held(b)
	if it.TypeId <= 0 {
		w.act(b, pkt(0x0F, x, y, z, face, int16(-1)))
		return
	}
	w.act(b, pkt(0x0F, x, y, z, face, it.TypeId, int8(it.Count), int16(it.Metadata)))
}

func (w *World) Swing(b *bot.Body) { w.act(b, pkt(0x12, b.EntityId, int8(1))) }
func (w *World) StartDig(b *bot.Body, x, y, z int32) {
	w.act(b, pkt(0x0E, int8(0), x, int8(y), z, int8(1)))
}
func (w *World) Dig(b *bot.Body, x, y, z int32) { w.act(b, pkt(0x0E, int8(2), x, int8(y), z, int8(1))) }
func (w *World) Place(b *bot.Body, x, y, z int32, face byte) {
	w.use(b, x, int8(y), z, int8(face))
}
func (w *World) UseDoor(b *bot.Body, x, y, z int32) { w.use(b, x, int8(y), z, 1) }
func (w *World) UseBed(b *bot.Body, x, y, z int32) (bot.BlockPos, bool) {
	w.use(b, x, int8(y), z, 1)
	return bot.BlockPos{X: x, Y: y, Z: z}, true
}
func (w *World) LeaveBed(b *bot.Body) { w.act(b, pkt(0x13, b.EntityId, int8(3))) }
func (w *World) Hit(b *bot.Body, id int32) {
	w.act(b, pkt(0x07, b.EntityId, id, true))
}

func (w *World) Drop(b *bot.Body, it inventory.Item, vx, vz float64) {
	w.Sync(b) // (it's out of the bag already)
	C.bpDropItem(cOf(b).p, stackOf(it))
}

// arrow: Beta's bow shoots on use, from the eyes the way the player looks (speed 1.5, a little spread); the
// damage event says what it hit
type arrow struct {
	hit  int32
	born int64
}

func (a *arrow) Hit() int32 { return a.hit }
func (a *arrow) Done() bool { return a.hit != 0 || world.tick-a.born > 60 }

func (w *World) Shoot(b *bot.Body, x, y, z float64) bot.Arrow {
	const speed, gravity = 1.5, 0.03
	ex, ey, ez := b.X, b.Y+1.62, b.Z
	dx, dz := x-ex, z-ez
	flat := math.Hypot(dx, dz)
	t := flat / (speed * 0.9) // ticks, about (drag slows it)
	b.Yaw, b.Pitch = yawPitch(dx, y-ey+gravity*t*t/2, dz)
	w.use(b, -1, -1, -1, -1)
	a := &arrow{born: w.tick}
	c := cOf(b)
	c.shots = append(c.shots, a)
	if len(c.shots) > 8 {
		c.shots = c.shots[1:]
	}
	return a
}

// damaged: from the server's damage event
func (w *World) damaged(e, by *C.bp_entity, kind C.bp_damage_type) {
	if by == nil {
		return
	}
	if c := w.conns[int32(C.bpId(e))]; c != nil {
		c.hitBy, c.hitAt = int32(C.bpId(by)), w.tick
	}
	if kind == C.BP_DAMAGE_ARROW {
		if c := w.conns[int32(C.bpId(by))]; c != nil {
			for _, a := range c.shots {
				if a.hit == 0 {
					a.hit = int32(C.bpId(e))
					break
				}
			}
		}
	}
}

func (w *World) syncInventory(b *bot.Body) {
	c := cOf(b)
	for i := range c.inv {
		if i < len(b.Inventory.Items) && b.Inventory.Items[i] != c.inv[i] {
			C.bpSetSlot(c.p, C.int(i), stackOf(b.Inventory.Items[i]))
			c.inv[i] = b.Inventory.Items[i]
		}
	}
}
