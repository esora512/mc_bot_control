package retromc

// World: the bot core's view of a retromc world. Most calls go straight to *level.World; players, mobs and items
// become the core's snapshots, and a bot's Body is backed by a real *player.Player.

import (
	"errors"
	"fmt"
	"math"
	"net"
	"time"

	"github.com/esora512/mc_bot_control/bot"
	"github.com/leNicDev/retromc/crafting"
	"github.com/leNicDev/retromc/entities"
	"github.com/leNicDev/retromc/inventory"
	"github.com/leNicDev/retromc/level"
	"github.com/leNicDev/retromc/packet/packets"
	"github.com/leNicDev/retromc/packethandler"
	"github.com/leNicDev/retromc/player"
)

type World struct {
	*level.World
	tracker *entities.EntityTracker
}

var wrapped = map[*level.World]*World{}

// Wrap: the one World for w
func Wrap(w *level.World) *World {
	if ww, ok := wrapped[w]; ok {
		return ww
	}
	ww := &World{World: w}
	wrapped[w] = ww
	return ww
}

var _ bot.World = (*World)(nil)

func (w *World) Tick() int64                     { return w.World.Tick }
func (w *World) TimeOfDay() int64                { return w.TimeTick }
func (w *World) SpawnPoint() (x, y, z float64)   { return player.SpawnX, player.SpawnY, player.SpawnZ }
func (w *World) LoadChunk(cx, cz, dim int32)     { w.GetOrCreateChunk(cx, cz, dim) }
func (w *World) DataDir() string                 { return w.WorldDir }
func (w *World) PasswordHash(name string) string { return w.PasswordOf(name) }
func (w *World) VerifyPassword(hash, password string) bool {
	return level.VerifyPassword(hash, password)
}

// MarkChestChanged: saved, and shown to whoever has it open
func (w *World) MarkChestChanged(c *inventory.Chest, dim int32) {
	w.World.MarkChestChanged(c, dim)
	packethandler.SendChestContents(w.World, nil, c)
}

func (w *World) Mobs(dim int32) []*bot.Mob {
	var out []*bot.Mob
	for _, e := range w.Entities {
		if m, ok := e.(*entities.Mob); ok && m.Dimension == dim {
			out = append(out, mobOf(m))
		}
	}
	return out
}

func (w *World) Mob(id int32) *bot.Mob {
	if m, ok := w.Entities[id].(*entities.Mob); ok {
		return mobOf(m)
	}
	return nil
}

func mobOf(m *entities.Mob) *bot.Mob {
	return &bot.Mob{EntityId: m.EntityId, MobType: m.MobType, Name: m.GetName(), X: m.X, Y: m.Y, Z: m.Z, Vx: m.Vx, Vz: m.Vz,
		HP: m.HP, MaxHP: entities.MaxHealth(m.MobType), Dimension: m.Dimension, TargetId: m.TargetId}
}

func (w *World) Items(dim int32) []*bot.Item {
	var out []*bot.Item
	for _, e := range w.Entities {
		if d, ok := e.(*entities.DroppedItem); ok && d.Dim == dim && !d.Dead && d.CollectorId == -1 {
			out = append(out, &bot.Item{EntityId: d.EntityId, Item: inventory.NewItem(int16(d.ItemId), d.Amount, d.Metadata),
				PickupDelay: int(d.PickupDelay), X: d.X, Y: d.Y, Z: d.Z, Dimension: d.Dim})
		}
	}
	return out
}

func playerOf(p *player.Player) *bot.Player {
	return &bot.Player{EntityId: p.GetEntityId(), Username: p.Username, X: p.X, Y: p.Y, Z: p.Z, Dimension: p.Dimension,
		HP: p.HP, IsBot: p.IsBot, Creative: p.IsCreative, Ready: p.LoggedIn && !p.AuthPending}
}

func (w *World) Players() []*bot.Player {
	out := make([]*bot.Player, 0, len(w.World.Players))
	for _, p := range w.World.Players {
		out = append(out, playerOf(p))
	}
	return out
}

func (w *World) GetPlayerByUsername(name string) (*bot.Player, bool) {
	if p, ok := w.World.GetPlayerByUsername(name); ok {
		return playerOf(p), true
	}
	return nil, false
}

func (w *World) Tell(name string, msg ...string) {
	if p, ok := w.World.GetPlayerByUsername(name); ok {
		packethandler.SendMessage(p, msg...)
	}
}

// webConn stands in for the browser where the chat checks look at a player's connection (its address, and
// where they'd send "you're sending messages too fast", which the page gets as the error instead)
type webConn struct {
	botConn
	ip net.IP
}

func (c webConn) RemoteAddr() net.Addr { return &net.TCPAddr{IP: c.ip} }

func (w *World) ChatCheck(name, ip string) error {
	as := player.NewPlayer(webConn{ip: net.ParseIP(ip)})
	as.Username = name
	now := time.Now()
	if left := packethandler.MuteLeft(as, now); left > 0 {
		return fmt.Errorf("you're muted for %s", left.Round(time.Second))
	}
	if !packethandler.ChatAllowed(w.World, as) {
		if left := packethandler.MuteLeft(as, now); left > 0 {
			return fmt.Errorf("you've been muted for %s for spamming", left.Round(time.Second))
		}
		return errors.New("you're sending messages too fast")
	}
	return nil
}

// ---------------------------------------------------------------- bodies

// handle: a body's player, and what the server and the bot last agreed on (so each side's changes win)
type handle struct {
	pl         *player.Player
	x, y, z    float64
	yaw, pitch float32
	hp         int16
	slot       int16
	held       inventory.Item
}

func (w *World) bodyOf(pl *player.Player) *bot.Body {
	b := &bot.Body{Handle: &handle{pl: pl}}
	h := b.Handle.(*handle)
	h.x, h.y, h.z, h.yaw, h.pitch, h.hp, h.slot = pl.X, pl.Y, pl.Z, pl.Yaw, pl.Pitch, pl.HP, pl.HotbarSlot
	h.held = pl.Inventory.Items[pl.HotbarSlot]
	b.X, b.Y, b.Z, b.Yaw, b.Pitch, b.HP, b.HotbarSlot = h.x, h.y, h.z, h.yaw, h.pitch, h.hp, h.slot
	b.EntityId, b.Username, b.Dimension, b.Inventory = pl.GetEntityId(), pl.Username, pl.Dimension, pl.Inventory
	b.LastAttacker, b.LastAttacked = pl.LastAttacker, pl.LastAttackedAt
	return b
}

func hOf(b *bot.Body) (*handle, *player.Player) {
	h := b.Handle.(*handle)
	return h, h.pl
}

func (w *World) Refresh(b *bot.Body) {
	h, pl := hOf(b)
	if pl.X != h.x || pl.Y != h.y || pl.Z != h.z {
		b.X, b.Y, b.Z, h.x, h.y, h.z = pl.X, pl.Y, pl.Z, pl.X, pl.Y, pl.Z
	}
	if pl.Yaw != h.yaw || pl.Pitch != h.pitch {
		b.Yaw, b.Pitch, h.yaw, h.pitch = pl.Yaw, pl.Pitch, pl.Yaw, pl.Pitch
	}
	if pl.HP != h.hp {
		b.HP, h.hp = pl.HP, pl.HP
	}
	if pl.HotbarSlot != h.slot {
		b.HotbarSlot, h.slot = pl.HotbarSlot, pl.HotbarSlot
	}
	b.Inventory, b.Dimension = pl.Inventory, pl.Dimension
	b.LastAttacker, b.LastAttacked = pl.LastAttacker, pl.LastAttackedAt
	if ms := &pl.MovementState; ms.VelocityChanged || ms.UntrackVelocityIn > 0 {
		// knockback only tells clients to push the player; a bot has no client and doesn't move, so other players
		// would see it slide away for a few seconds and jump back
		ms.VelocityX, ms.VelocityY, ms.VelocityZ = 0, 0, 0
		ms.VelocityChanged, ms.UntrackVelocityIn = false, 0
	}
}

func (w *World) Sync(b *bot.Body) {
	h, pl := hOf(b)
	moved := b.X != h.x || b.Y != h.y || b.Z != h.z
	if moved { // the way a client's position packet tells the entity tracker
		pl.X, pl.Y, pl.Z = b.X, b.Y, b.Z
		pl.Stance = b.Y + 1.62
		pl.OnGround = true
		pl.Yaw, pl.Pitch = b.Yaw, b.Pitch
		ms := &pl.MovementState
		ms.X, ms.Y, ms.Z = b.X, b.Y, b.Z
		ms.Yaw, ms.Pitch = b.Yaw, b.Pitch
		ms.PositionAndRotationChanged = true
		ms.UntrackPositionAndRotationIn = 10
	} else if b.Yaw != h.yaw || b.Pitch != h.pitch {
		pl.Yaw, pl.Pitch = b.Yaw, b.Pitch
		ms := &pl.MovementState
		ms.Yaw, ms.Pitch = b.Yaw, b.Pitch
		ms.RotationChanged = true
		ms.UntrackRotationIn = 10
	}
	h.x, h.y, h.z, h.yaw, h.pitch = b.X, b.Y, b.Z, b.Yaw, b.Pitch
	if b.HP != h.hp {
		pl.SetHP(b.HP)
		h.hp = b.HP
	}
	if len(b.Inventory.Items) == len(pl.Inventory.Items) && &b.Inventory.Items[0] != &pl.Inventory.Items[0] {
		copy(pl.Inventory.Items, b.Inventory.Items) // (the same slice unless the server swapped it)
	}
	pl.HotbarSlot = b.HotbarSlot
	if held := pl.Inventory.Items[pl.HotbarSlot]; b.HotbarSlot != h.slot || held != h.held {
		packethandler.SendHeldItem(w.World, pl)
		h.slot, h.held = b.HotbarSlot, held
	}
}

func (w *World) Spawn(b *bot.Body) error {
	pl := player.NewPlayer(botConn{})
	pl.IsBot = true
	pl.Username = b.Username
	pl.LoggedIn = true
	pl.Dimension = b.Dimension
	copy(pl.Inventory.Items, b.Inventory.Items)
	pl.HotbarSlot = b.HotbarSlot
	b.Handle = &handle{pl: pl, x: math.NaN()} // (NaN: Sync moves it into place)
	b.Inventory = pl.Inventory
	w.Sync(b)
	w.AddPlayer(pl)
	b.EntityId, b.HP = pl.GetEntityId(), pl.HP
	b.Handle.(*handle).hp = pl.HP
	return nil
}

func (w *World) Despawn(b *bot.Body) {
	_, pl := hOf(b)
	w.BroadcastPacket(packets.NewEntityDespawnPacket(pl.GetEntityId()))
	w.RemovePlayer(pl)
	if w.tracker != nil {
		w.tracker.ResetEntity(pl.GetEntityId())
	}
}

func (w *World) Present(b *bot.Body) bool { _, pl := hOf(b); return w.HasPlayer(pl) }

func (w *World) Kill(b *bot.Body) {
	_, pl := hOf(b)
	pl.SetHP(0)
	packethandler.KillPlayer(w.World, pl)
	w.Refresh(b)
}

func (w *World) Hurt(b *bot.Body, dmg int16, cause string) {
	_, pl := hOf(b)
	packethandler.DamagePlayer(w.World, pl, nil, dmg, cause)
	w.Refresh(b)
}

func (w *World) Swing(b *bot.Body) {
	w.Sync(b)
	_, pl := hOf(b)
	pl.MovementState.ArmSwing = true
}

func (w *World) dig(b *bot.Body, status byte, x, y, z int32) {
	w.Sync(b)
	_, pl := hOf(b)
	packethandler.Dig(w.World, pl, packets.MineBlockPacket{Status: status, X: x, Y: byte(y), Z: z, Face: 1})
	w.Refresh(b)
}

func (w *World) StartDig(b *bot.Body, x, y, z int32) { w.dig(b, 0, x, y, z) }
func (w *World) Dig(b *bot.Body, x, y, z int32)      { w.dig(b, 2, x, y, z) }

func (w *World) Place(b *bot.Body, x, y, z int32, face byte) {
	w.Sync(b)
	_, pl := hOf(b)
	held := pl.Inventory.Items[pl.HotbarSlot]
	packethandler.Place(w.World, pl, packets.PlaceBlockPacket{X: x, Y: byte(y), Z: z, Face: face,
		ItemId: held.TypeId, Amount: held.Count, Damage: int16(held.Metadata)})
	w.Refresh(b)
}

func (w *World) UseDoor(b *bot.Body, x, y, z int32) {
	w.Sync(b)
	_, pl := hOf(b)
	packethandler.UseDoor(w.World, pl, x, y, z, pl.Dimension)
}

func (w *World) UseBed(b *bot.Body, x, y, z int32) (bot.BlockPos, bool) {
	w.Sync(b)
	_, pl := hOf(b)
	blk := w.GetBlock(x, byte(y), z, pl.Dimension)
	if !packethandler.UseBed(w.World, pl, &blk, packets.PlaceBlockPacket{X: x, Y: byte(y), Z: z, Face: 1}) {
		return bot.BlockPos{}, false
	}
	return bot.BlockPos{X: pl.BedX, Y: int32(pl.BedY), Z: pl.BedZ}, true
}

func (w *World) LeaveBed(b *bot.Body) {
	_, pl := hOf(b)
	w.RemoveSleeper(pl)
	pl.MovementState.GotUp = true
}

// Hit: what it holds does its damage (and wears), with knockback; a mob then goes after the bot
func (w *World) Hit(b *bot.Body, id int32) {
	w.Sync(b)
	_, pl := hOf(b)
	dmg := int16(1)
	item := pl.Inventory.Items[pl.HotbarSlot]
	if item.TypeId != -1 {
		if d, given := packethandler.WeaponDamage(item.TypeId); given {
			dmg = d
			if crafting.HasDurability(item.TypeId) {
				item.Metadata++
				if item.Metadata >= crafting.Durability(item.TypeId) {
					item = inventory.EmptyItem()
				}
				pl.Inventory.Items[pl.HotbarSlot] = item
			}
		}
	}
	if m, ok := w.Entities[id].(*entities.Mob); ok && m.HP > 0 {
		if _, fresh := m.Hurt(w.World, dmg); fresh {
			packethandler.Knockback(w.World, pl, m)
		}
		m.SetTargetForced(pl.GetEntityId())
	} else if p, ok := w.World.Players[id]; ok && p.HP > 0 {
		packethandler.HurtPlayer(w.World, p, pl, dmg)
		packethandler.Knockback(w.World, pl, p)
	}
	w.Sync(b) // (the worn weapon)
}

type arrow struct{ a *entities.Arrow }

func (a arrow) Hit() int32 { return a.a.HitId }
func (a arrow) Done() bool { return a.a.Dead || a.a.InGround }

const arrowDrop = 0.03 // retromc's entities.arrowGravity

// Shoot: a real arrow, as a player's bow shoots, but full strength and without spread, allowing for the drop
func (w *World) Shoot(b *bot.Body, x, y, z float64) bot.Arrow {
	w.Sync(b)
	_, pl := hOf(b)
	a := entities.NewArrow(w.NextEntityId(), pl, pl.X, pl.Y+packethandler.PlayerEyeHeight, pl.Z, pl.Yaw, pl.Pitch, pl.Dimension)
	const speed = 3.0
	dx, dy, dz := x-a.X, y-a.Y, z-a.Z
	t := math.Sqrt(dx*dx+dy*dy+dz*dz) / speed
	a.SetHeading(dx, dy+arrowDrop*t*t/2, dz, speed, 0)
	w.AddEntity(a)
	return arrow{a}
}

func (w *World) Drop(b *bot.Body, it inventory.Item, vx, vz float64) {
	w.Sync(b)
	_, pl := hOf(b)
	packethandler.CreateDroppedItem(w.World, pl.X, pl.Y+1.3, pl.Z, int32(it.TypeId), it.Count, it.Metadata, vx, 0.2, vz, 200, pl.Dimension)
}
