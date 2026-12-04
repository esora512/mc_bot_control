package main

/*
#include "api.h"
*/
import "C"

import (
	"fmt"
	"math"
	"os"
	"unsafe"

	"github.com/esora512/mc_bot_control/bot"
	"github.com/leNicDev/retromc/inventory"
)

// conn: a bot's player, one without a client (the API's addPlayer). It acts through the API's player actions,
// which go through the same code as a client's packets.
type conn struct {
	name    string
	p       *C.bp_player
	state   int
	ticks   int // since it last moved
	gone    bool
	x, y, z float64 // what the server has, as of the last Refresh or Sync
	yaw     float32
	pitch   float32
	hp      int16
	slot    int16
	inv     [45]inventory.Item
	shots   []*arrow
	hitBy   int32 // who hurt it last, and when (World.tick)
	hitAt   int64
	pushed  []int64 // when the server moved it lately
}

const (
	human      = iota - 1 // a real player's body (who gave a /bot command)
	connecting            // logging in, until it's in the game (its spawn chunks are loaded)
	live
)

var debug = os.Getenv("BOT_DEBUG") != ""

func cOf(b *bot.Body) *conn { return b.Handle.(*conn) }

func (c *conn) entity() *C.bp_entity { return C.bpPlayerEntity(c.p) }

// move: also how it accepts a teleport (the server's position wins while one is pending)
func (c *conn) move(x, y, z float64, yaw, pitch float32) bool {
	c.ticks = 0
	return bool(C.bpMove(c.p, C.double(x), C.double(y), C.double(z), C.float(yaw), C.float(pitch)))
}

// ---------------------------------------------------------------- the body

func (w *World) Spawn(b *bot.Body) error {
	c := &conn{name: b.Username, hp: b.HP, slot: -1}
	for i := range c.inv {
		c.inv[i] = inventory.Item{TypeId: -2} // (nothing the server has: Sync sends every slot)
	}
	n := C.CString(b.Username)
	c.p = C.bpAddPlayer(n)
	C.free(unsafe.Pointer(n))
	if c.p == nil {
		return fmt.Errorf("the server didn't add the player")
	}
	b.Handle = c
	return nil
}

func (w *World) Despawn(b *bot.Body) {
	c := cOf(b)
	delete(w.conns, b.EntityId)
	switch {
	case c.gone:
	case w.online[c.p]:
		kick(c.p)
	case c.state == connecting:
		w.leaving = append(w.leaving, c.p)
	}
	c.gone = true
}

func kick(p *C.bp_player) {
	m := C.CString("Quitting")
	C.bpKick(p, m)
	C.free(unsafe.Pointer(m))
}

func (w *World) Present(b *bot.Body) bool {
	c := cOf(b)
	return !c.gone && (c.state == connecting || w.online[c.p])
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
	if c.state == connecting {
		if !w.online[c.p] {
			return
		}
		e := c.entity()
		if C.bpHealth(e) <= 0 { // it died last time: it respawns first, and is in the game again once it's spawned
			C.bpRespawn(c.p)
			return
		}
		p := C.bpPosition(e)
		if !c.move(float64(p.x), float64(p.y), float64(p.z), 0, 0) {
			return
		}
		e, p = c.entity(), C.bpPosition(e)
		if w.spawn == nil {
			w.spawn = &[3]float64{float64(p.x), float64(p.y), float64(p.z)}
		}
		b.EntityId = int32(C.bpId(e))
		if wd := C.bpEntityWorld(e); wd != nil {
			b.Dimension = int32(C.bpDimension(wd))
		}
		w.conns[b.EntityId] = c
		C.bpSetPosition(e, C.bp_vec3{x: C.double(b.X), y: C.double(b.Y), z: C.double(b.Z)})
		c.x, c.y, c.z = b.X, b.Y, b.Z
		c.yaw, c.pitch = b.Yaw+1, b.Pitch // (Sync sends the look)
		c.hp = int16(C.bpHealth(e))
		c.state = live
		return
	}
	e := c.entity()
	p := C.bpPosition(e)
	if x, y, z := float64(p.x), float64(p.y), float64(p.z); x != c.x || y != c.y || z != c.z {
		if debug {
			fmt.Printf("tick %d %s moved by the server: %.2f %.2f %.2f -> %.2f %.2f %.2f\n", w.tick, b.Username, c.x, c.y, c.z, x, y, z)
		}
		if c.state == live {
			c.move(x, y, z, b.Yaw, b.Pitch) // (accepts it, if it was a teleport)
			w.pushedBack(b, c)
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

// pushedBack: the server moved it back, its player box (0.6 wide) hit something the bot, which only looks at the
// column it's in, didn't see: a slab, bed or thick snow in the next column, say. Pushed back a few times, it moves
// to the middle of its column, where the box stays out of the others. Still pushed back, it says so in the log.
func (w *World) pushedBack(b *bot.Body, c *conn) {
	c.pushed = append(c.pushed, w.tick)
	for len(c.pushed) > 0 && w.tick-c.pushed[0] > 40 {
		c.pushed = c.pushed[1:]
	}
	x, y, z := int32(math.Floor(b.X)), int32(math.Floor(b.Y)), int32(math.Floor(b.Z))
	switch len(c.pushed) {
	case 3:
		b.X, b.Z = float64(x)+0.5, float64(z)+0.5
		C.bpSetPosition(c.entity(), C.bp_vec3{x: C.double(b.X), y: C.double(b.Y), z: C.double(b.Z)})
		c.x, c.z = b.X, b.Z
	case 10:
		s := fmt.Sprintf("bots: the server keeps moving %s back, to %.2f %.2f %.2f (block:meta at its feet and under, x-1..x+1 by z-1..z+1:", b.Username, b.X, b.Y, b.Z)
		for dz := int32(-1); dz <= 1; dz++ {
			for dx := int32(-1); dx <= 1; dx++ {
				f, u := w.GetBlock(x+dx, byte(y), z+dz, b.Dimension), w.GetBlock(x+dx, byte(y-1), z+dz, b.Dimension)
				s += fmt.Sprintf(" %d:%d/%d:%d", f.TypeId, f.Metadata, u.TypeId, u.Metadata)
			}
			s += " |"
		}
		fmt.Println(s + ")")
	}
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
		c.move(b.X, b.Y, b.Z, b.Yaw, b.Pitch)
		c.x, c.y, c.z, c.yaw, c.pitch = b.X, b.Y, b.Z, b.Yaw, b.Pitch
	} else if c.ticks++; c.ticks >= 20 {
		c.move(c.x, c.y, c.z, c.yaw, c.pitch) // (standing still, as a client would say)
	}
	if b.HP != c.hp && b.HP > 0 {
		C.bpSetHealth(e, C.int(b.HP))
		c.hp = b.HP
	}
	w.syncInventory(b)
	if b.HotbarSlot != c.slot && b.HotbarSlot >= inventory.HotbarStart && b.HotbarSlot <= inventory.HotbarEnd {
		C.bpSetHeldSlot(c.p, C.int(b.HotbarSlot-inventory.HotbarStart))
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

// ---------------------------------------------------------------- actions

// act: what the bot changed goes to the server first, then the action (only once it's in the game)
func (w *World) act(b *bot.Body, what string, f func(p *C.bp_player)) {
	w.Sync(b)
	c := cOf(b)
	if c.state != live || !w.Present(b) {
		return
	}
	if debug {
		fmt.Printf("tick %d %s at %.2f %.2f %.2f: %s\n", w.tick, b.Username, b.X, b.Y, b.Z, what)
	}
	f(c.p)
}

func (w *World) held(b *bot.Body) inventory.Item {
	if b.HotbarSlot >= 0 && int(b.HotbarSlot) < len(b.Inventory.Items) {
		return b.Inventory.Items[b.HotbarSlot]
	}
	return inventory.EmptyItem()
}

func (w *World) use(b *bot.Body, x, y, z int32, face int) {
	w.act(b, fmt.Sprint("use ", x, y, z, face), func(p *C.bp_player) { C.bpUse(p, C.int(x), C.int(y), C.int(z), C.int(face)) })
}

func (w *World) Swing(b *bot.Body) { w.act(b, "swing", func(p *C.bp_player) { C.bpSwing(p) }) }
func (w *World) StartDig(b *bot.Body, x, y, z int32) {
	w.act(b, fmt.Sprint("start digging ", x, y, z), func(p *C.bp_player) { C.bpDig(p, C.int(x), C.int(y), C.int(z), 1, 0) })
}
func (w *World) Dig(b *bot.Body, x, y, z int32) {
	w.act(b, fmt.Sprint("dig ", x, y, z), func(p *C.bp_player) { C.bpDig(p, C.int(x), C.int(y), C.int(z), 1, 2) })
}
func (w *World) Place(b *bot.Body, x, y, z int32, face byte) { w.use(b, x, y, z, int(face)) }
func (w *World) UseDoor(b *bot.Body, x, y, z int32)          { w.use(b, x, y, z, 1) }
func (w *World) UseBed(b *bot.Body, x, y, z int32) (bot.BlockPos, bool) {
	w.use(b, x, y, z, 1)
	return bot.BlockPos{X: x, Y: y, Z: z}, w.Present(b) && bool(C.bpIsSleeping(cOf(b).p))
}
func (w *World) LeaveBed(b *bot.Body) {
	w.act(b, "leave bed", func(p *C.bp_player) { C.bpLeaveBed(p) })
}
func (w *World) Hit(b *bot.Body, id int32) {
	w.act(b, fmt.Sprint("hit ", id), func(p *C.bp_player) {
		if e := C.bpEntityById(dimWorld(b.Dimension), C.int32_t(id)); e != nil {
			C.bpAttack(p, e)
		}
	})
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
