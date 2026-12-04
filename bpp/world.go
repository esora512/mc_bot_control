package main

/*
#include "api.h"
*/
import "C"

import (
	"math"
	"os"
	"strings"
	"sync"
	"unsafe"

	"github.com/esora512/mc_bot_control/bot"
	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/inventory"
)

// World: bot.World on Betrock++'s addon API. Everything is called on the server's thread (from its events).
// A bot is a player whose client is this addon (see conn.go): what it does goes to the server as packets, so the
// server's own rules apply; what the API can set directly (inventory, health, containers) is set directly.
type World struct {
	tick      int64
	mu        sync.Mutex
	queue     []func()
	listeners []func(name, msg string, event bool)
	online    map[*C.bp_player]bool // the server's sessions, this tick
	conns     map[int32]*conn       // the bots, by entity id
	spawn     *[3]float64
	leaving   []*C.bp_player // despawned while logging in: kicked once they're in
}

var world = &World{online: map[*C.bp_player]bool{}, conns: map[int32]*conn{}}

func cs(s string) *C.char { return C.CString(s) }

func goString(p *C.char) string {
	if p == nil {
		return ""
	}
	return C.GoString(p)
}

func dimWorld(dim int32) *C.bp_world {
	if dim == -1 {
		return C.bpWorld(-1)
	}
	return C.bpWorld(0)
}

func itemOf(s C.bp_item_stack) inventory.Item {
	if s.id <= 0 || s.count <= 0 {
		return inventory.EmptyItem()
	}
	return inventory.NewItem(int16(s.id), byte(s.count), uint16(s.data))
}

func stackOf(it inventory.Item) C.bp_item_stack {
	if it.TypeId <= 0 || it.Count == 0 {
		return C.bp_item_stack{id: -1}
	}
	return C.bp_item_stack{id: C.int16_t(it.TypeId), count: C.int8_t(it.Count), data: C.int16_t(it.Metadata)}
}

// ---------------------------------------------------------------- blocks

func (w *World) GetBlock(x int32, y byte, z int32, dim int32) constants.WBlock {
	wd := dimWorld(dim)
	if y > 127 || !bool(C.bpChunkLoaded(wd, C.int(x>>4), C.int(z>>4))) {
		return constants.WBlock{}
	}
	b := C.bpGetBlock(wd, C.int(x), C.int(y), C.int(z))
	l := byte(C.bpLight(wd, C.int(x), C.int(y), C.int(z)))
	return constants.WBlock{TypeId: byte(b.id), Metadata: byte(b.meta), Light: l & 15, SkyLight: l >> 4}
}

func (w *World) IsLoaded(x, z, dim int32) bool {
	return bool(C.bpChunkLoaded(dimWorld(dim), C.int(x>>4), C.int(z>>4)))
}
func (w *World) ChunkExists(cx, cz, dim int32) bool {
	return bool(C.bpChunkLoaded(dimWorld(dim), C.int(cx), C.int(cz)))
}
func (w *World) LoadChunk(cx, cz, dim int32) {} // the server loads chunks around players, bots too

func (w *World) ReadColumn(x, z int32, dim int32, y0, n int, fn func(i int, id, meta, sky, blk byte)) bool {
	wd := dimWorld(dim)
	if !bool(C.bpChunkLoaded(wd, C.int(x>>4), C.int(z>>4))) {
		return false
	}
	for i := 0; i < n; i++ {
		y := y0 + i
		if y < 0 || y > 127 {
			fn(i, 0, 0, 15, 0)
			continue
		}
		b := C.bpGetBlock(wd, C.int(x), C.int(y), C.int(z))
		l := byte(C.bpLight(wd, C.int(x), C.int(y), C.int(z)))
		fn(i, byte(b.id), byte(b.meta), l>>4, l&15)
	}
	return true
}

func (w *World) TimeOfDay() int64 { return int64(C.bpTime(C.bpWorld(0))) % 24000 }
func (w *World) IsNight() bool    { t := w.TimeOfDay(); return t >= 13000 && t < 23000 }
func (w *World) Tick() int64      { return w.tick }

// SpawnPoint: the API doesn't tell, so where a bot first came into the world (BOT_SPAWN=x,y,z overrides it)
func (w *World) SpawnPoint() (x, y, z float64) {
	if w.spawn != nil {
		return w.spawn[0], w.spawn[1], w.spawn[2]
	}
	return 0.5, 72, 0.5
}

// ---------------------------------------------------------------- containers

// GetChest: a snapshot of the chest there, both halves of a double chest (the west or north one first, as in vanilla)
func (w *World) GetChest(x, y, z, dim int32) *inventory.Chest {
	if w.GetBlock(x, byte(y), z, dim).TypeId != byte(constants.Chest.Value) {
		return nil
	}
	a, b := [3]int32{x, y, z}, [3]int32{}
	double := false
	for _, d := range [][2]int32{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		if w.GetBlock(x+d[0], byte(y), z+d[1], dim).TypeId == byte(constants.Chest.Value) {
			b, double = [3]int32{x + d[0], y, z + d[1]}, true
			if d[0] < 0 || d[1] < 0 {
				a, b = b, a
			}
			break
		}
	}
	c := &inventory.Chest{Size: 27}
	c.SetPosition(a[0], a[1], a[2])
	c.Items = w.containerItems(a, dim, 27)
	if double {
		c.Size = 54
		c.SetSecondPosition(b[0], b[1], b[2])
		c.Items = append(c.Items, w.containerItems(b, dim, 27)...)
	}
	return c
}

func (w *World) containerItems(p [3]int32, dim int32, n int) []inventory.Item {
	wd := dimWorld(dim)
	items := make([]inventory.Item, n)
	for i := range items {
		var s C.bp_item_stack
		items[i] = inventory.EmptyItem()
		if C.bpContainerSlot(wd, C.int(p[0]), C.int(p[1]), C.int(p[2]), C.int(i), &s) {
			items[i] = itemOf(s)
		}
	}
	return items
}

func (w *World) writeItems(p inventory.ContainerPosition, dim int32, items []inventory.Item) {
	wd := dimWorld(dim)
	old := w.containerItems([3]int32{p.X, p.Y, p.Z}, dim, len(items))
	for i, it := range items {
		if it != old[i] {
			C.bpSetContainerSlot(wd, C.int(p.X), C.int(p.Y), C.int(p.Z), C.int(i), stackOf(it))
		}
	}
}

func (w *World) MarkChestChanged(c *inventory.Chest, dim int32) {
	w.writeItems(c.Position, dim, c.Items[:min(27, len(c.Items))])
	if c.Size == 54 && len(c.Items) == 54 {
		w.writeItems(c.SecondPosition, dim, c.Items[27:])
	}
}

func (w *World) GetFurnace(x, y, z, dim int32) *inventory.Furnace {
	id := w.GetBlock(x, byte(y), z, dim).TypeId
	if id != byte(constants.Furnace.Value) && id != byte(constants.FurnaceLit.Value) {
		return nil
	}
	return &inventory.Furnace{Size: 3, Items: w.containerItems([3]int32{x, y, z}, dim, 3),
		Position: inventory.ContainerPosition{X: x, Y: y, Z: z}, IsBurning: id == byte(constants.FurnaceLit.Value), Dim: dim}
}

func (w *World) FurnaceSlotChanged(f *inventory.Furnace, slot int16) {
	p := f.Position
	C.bpSetContainerSlot(dimWorld(f.Dim), C.int(p.X), C.int(p.Y), C.int(p.Z), C.int(slot), stackOf(f.Items[slot]))
}

func (w *World) MarkContainerChanged(x, z, dim int32) {} // the server saves its containers

func (w *World) ClaimOwner(x, y, z, dim int32) (string, bool) { return "", false }
func (w *World) IsClaimed(x, y, z, dim int32) bool            { return false }

// ---------------------------------------------------------------- entities

var mobKinds = map[C.bp_entity_type]struct {
	id    byte
	name  string
	maxHP int16
}{
	C.BP_ENTITY_CREEPER: {50, "Creeper", 20}, C.BP_ENTITY_SKELETON: {51, "Skeleton", 20},
	C.BP_ENTITY_SPIDER: {52, "Spider", 16}, C.BP_ENTITY_GIANT_ZOMBIE: {53, "Giant", 100},
	C.BP_ENTITY_ZOMBIE: {54, "Zombie", 20}, C.BP_ENTITY_SLIME: {55, "Slime", 16},
	C.BP_ENTITY_GHAST: {56, "Ghast", 10}, C.BP_ENTITY_ZOMBIE_PIGMAN: {57, "Zombie Pigman", 20},
	C.BP_ENTITY_PIG: {90, "Pig", 10}, C.BP_ENTITY_SHEEP: {91, "Sheep", 8}, C.BP_ENTITY_COW: {92, "Cow", 10},
	C.BP_ENTITY_CHICKEN: {93, "Chicken", 4}, C.BP_ENTITY_SQUID: {94, "Squid", 10}, C.BP_ENTITY_WOLF: {95, "Wolf", 8},
}

func entities(dim int32) []*C.bp_entity {
	wd := dimWorld(dim)
	n := int(C.bpEntities(wd, nil, 0))
	if n == 0 {
		return nil
	}
	out := make([]*C.bp_entity, n+16)
	n = min(int(C.bpEntities(wd, (**C.bp_entity)(unsafe.Pointer(&out[0])), C.int(len(out)))), len(out))
	return out[:n]
}

func mobOf(e *C.bp_entity, dim int32) *bot.Mob {
	k, ok := mobKinds[C.bpType(e)]
	if !ok {
		return nil
	}
	p, v := C.bpPosition(e), C.bpVelocity(e)
	m := &bot.Mob{EntityId: int32(C.bpId(e)), MobType: k.id, Name: k.name, X: float64(p.x), Y: float64(p.y), Z: float64(p.z),
		Vx: float64(v.x), Vz: float64(v.z), HP: int16(C.bpHealth(e)), MaxHP: k.maxHP, Dimension: dim}
	if t := C.bpTarget(e); t != nil {
		m.TargetId = int32(C.bpId(t))
	}
	return m
}

func (w *World) Mobs(dim int32) []*bot.Mob {
	var out []*bot.Mob
	for _, e := range entities(dim) {
		if m := mobOf(e, dim); m != nil && m.HP > 0 {
			out = append(out, m)
		}
	}
	return out
}

func (w *World) Mob(id int32) *bot.Mob {
	for _, dim := range []int32{0, -1} {
		if e := C.bpEntityById(dimWorld(dim), C.int32_t(id)); e != nil {
			if m := mobOf(e, dim); m != nil && m.HP > 0 {
				return m
			}
		}
	}
	return nil
}

func (w *World) Items(dim int32) []*bot.Item {
	var out []*bot.Item
	for _, e := range entities(dim) {
		var s C.bp_item_stack
		if C.bpType(e) != C.BP_ENTITY_ITEM || !C.bpItem(e, &s) {
			continue
		}
		p := C.bpPosition(e)
		out = append(out, &bot.Item{EntityId: int32(C.bpId(e)), Item: itemOf(s), X: float64(p.x), Y: float64(p.y), Z: float64(p.z), Dimension: dim})
	}
	return out
}

func sessions() []*C.bp_player {
	n := int(C.bpPlayerCount())
	out := make([]*C.bp_player, 0, n)
	for i := 0; i < n; i++ {
		if p := C.bpPlayerAt(C.int(i)); p != nil {
			out = append(out, p)
		}
	}
	return out
}

// playing: the player is in its world (logged in, and placed: until then the server keeps it far above or below)
func playing(p *C.bp_player) (*C.bp_entity, int32, bool) {
	e := C.bpPlayerEntity(p)
	if e == nil {
		return nil, 0, false
	}
	wd := C.bpEntityWorld(e)
	if y := C.bpPosition(e).y; wd == nil || C.bpId(e) < 0 || y < -64 || y > 256 {
		return e, 0, false
	}
	return e, int32(C.bpDimension(wd)), true
}

func playerOf(p *C.bp_player) *bot.Player {
	e, dim, ok := playing(p)
	if !ok {
		return nil
	}
	pos := C.bpPosition(e)
	name := goString(C.bpUsername(p))
	return &bot.Player{EntityId: int32(C.bpId(e)), Username: name, X: float64(pos.x), Y: float64(pos.y), Z: float64(pos.z),
		Dimension: dim, HP: int16(C.bpHealth(e)), IsBot: strings.HasPrefix(name, "~"), Ready: true}
}

func (w *World) Players() []*bot.Player {
	var out []*bot.Player
	for _, p := range sessions() {
		if pl := playerOf(p); pl != nil {
			out = append(out, pl)
		}
	}
	return out
}

func sessionByName(name string) *C.bp_player {
	for _, p := range sessions() {
		if strings.EqualFold(goString(C.bpUsername(p)), name) {
			return p
		}
	}
	return nil
}

func (w *World) GetPlayerByUsername(name string) (*bot.Player, bool) {
	if p := sessionByName(name); p != nil {
		if pl := playerOf(p); pl != nil {
			return pl, true
		}
	}
	return nil, false
}

// ---------------------------------------------------------------- chat

func tell(p *C.bp_player, msg string) {
	m := cs(msg)
	C.bpSendMessage(p, m)
	C.free(unsafe.Pointer(m))
}

func (w *World) BroadcastWorldMsg(msg string) {
	for _, p := range sessions() {
		if _, _, ok := playing(p); ok && !strings.HasPrefix(goString(C.bpUsername(p)), "~") {
			tell(p, msg)
		}
	}
	m := cs(msg)
	C.bpLog(m)
	C.free(unsafe.Pointer(m))
}

func (w *World) RelayEvent(name, msg string) {} // (no chat relay on Betrock++)
func (w *World) RelayChat(name, msg string)  {}

func (w *World) Tell(name string, msg ...string) {
	if p := sessionByName(name); p != nil {
		for _, m := range msg {
			tell(p, m)
		}
	}
}

func (w *World) AddChatListener(f func(name, msg string, event bool)) {
	w.listeners = append(w.listeners, f)
}
func (w *World) hear(name, msg string, event bool) {
	for _, f := range w.listeners {
		f(name, msg, event)
	}
}

func (w *World) ChatCheck(name, ip string) error { return nil }

// No accounts on Betrock++: the bot page signs in with a code from /bot link
func (w *World) IsBanned(name, ip string) bool             { return false }
func (w *World) PasswordHash(name string) string           { return "" }
func (w *World) VerifyPassword(hash, password string) bool { return false }

func (w *World) DataDir() string {
	dir := os.Getenv("BOT_DATA")
	if dir == "" {
		dir = "bots"
	}
	os.MkdirAll(dir, 0o755)
	return dir
}

func (w *World) Enqueue(fn func()) {
	w.mu.Lock()
	w.queue = append(w.queue, fn)
	w.mu.Unlock()
}

func (w *World) runQueue() {
	w.mu.Lock()
	q := w.queue
	w.queue = nil
	w.mu.Unlock()
	for _, fn := range q {
		fn()
	}
}

func (w *World) turn() {
	w.tick++
	clear(w.online)
	for _, p := range sessions() {
		w.online[p] = true
	}
	for i := 0; i < len(w.leaving); i++ {
		if p := w.leaving[i]; w.online[p] {
			kick(p)
			w.leaving = append(w.leaving[:i], w.leaving[i+1:]...)
			i--
		}
	}
	w.runQueue()
	bot.TickBots(w)
}

func yawPitch(dx, dy, dz float64) (float32, float32) {
	yaw := math.Atan2(-dx, dz) * 180 / math.Pi
	pitch := -math.Atan2(dy, math.Hypot(dx, dz)) * 180 / math.Pi
	return float32(yaw), float32(pitch)
}
