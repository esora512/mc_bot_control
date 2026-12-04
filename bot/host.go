package bot

import (
	"math"

	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/inventory"
)

// World: the server the bots live in. Each server has an adapter (retromc: ../retromc; Betrock++: ../bpp).
// Everything runs on the server's game loop (Enqueue gets there from elsewhere). Block, chest and furnace calls
// keep retromc's names and types; players, mobs and items come as snapshots; actions take the bot's Body.
type World interface {
	GetBlock(x int32, y byte, z int32, dim int32) constants.WBlock
	IsLoaded(x, z, dim int32) bool // the chunk holding column x, z is in memory
	ChunkExists(cx, cz, dim int32) bool
	LoadChunk(cx, cz, dim int32)
	// ReadColumn calls fn for blocks y0..y0+n-1 of column x, z (light 0-15); false: not loaded
	ReadColumn(x, z int32, dim int32, y0, n int, fn func(i int, id, meta, sky, blk byte)) bool
	IsNight() bool
	SpawnPoint() (x, y, z float64)
	TimeOfDay() int64 // the world's time, in ticks (0: sunrise)
	Tick() int64      // counts up once a tick

	GetChest(x, y, z, dim int32) *inventory.Chest // nil: no chest there (a double chest: both halves)
	MarkChestChanged(c *inventory.Chest, dim int32)
	GetFurnace(x, y, z, dim int32) *inventory.Furnace
	FurnaceSlotChanged(f *inventory.Furnace, slot int16)
	MarkContainerChanged(x, z, dim int32) // a container in that chunk changed: it needs saving

	ClaimOwner(x, y, z, dim int32) (string, bool) // land claims (none: "", false)
	IsClaimed(x, y, z, dim int32) bool

	Mobs(dim int32) []*Mob
	Mob(id int32) *Mob       // nil: no such mob (dead and gone)
	Items(dim int32) []*Item // dropped items
	Players() []*Player      // everyone online, bots too
	GetPlayerByUsername(name string) (*Player, bool)

	BroadcastWorldMsg(msg string)    // a chat line for everyone
	RelayEvent(name, msg string)     // to the chat relay (Discord): joins, deaths...
	RelayChat(name, msg string)      // to the chat relay: something said
	Tell(name string, msg ...string) // chat lines for one player
	AddChatListener(f func(name, msg string, event bool))
	ChatCheck(name, ip string) error // nil: name may chat now from ip (counts as a message); else why not

	IsBanned(name, ip string) bool
	PasswordHash(name string) string           // "": no account (or no password)
	VerifyPassword(hash, password string) bool // slow on purpose: call it off the game loop
	DataDir() string                           // where the bots save
	Enqueue(fn func())

	// the bots' bodies
	Spawn(b *Body) error // b: name, position, dimension, inventory and held slot already set
	Despawn(b *Body)
	Present(b *Body) bool // still in the world (not kicked, banned or killed by a command)
	Kill(b *Body)
	Hurt(b *Body, dmg int16, cause string)   // damage from no one (a fall)
	Refresh(b *Body)                         // b gets what changed on the server (hurt, picked something up) since the last Sync
	Sync(b *Body)                            // the server takes b's position, look, health, inventory and held slot
	Swing(b *Body)                           // its arm, for everyone to see
	StartDig(b *Body, x, y, z int32)         // starts digging
	Dig(b *Body, x, y, z int32)              // breaks the block (it has spent the time digging): drops, tool wear
	Place(b *Body, x, y, z int32, face byte) // what it holds against that face of that block (-1: in the air)
	UseDoor(b *Body, x, y, z int32)
	UseBed(b *Body, x, y, z int32) (bed BlockPos, ok bool) // where it lies
	LeaveBed(b *Body)
	Hit(b *Body, id int32)                // with what it holds, as a player hits
	Shoot(b *Body, x, y, z float64) Arrow // a fully drawn bow, no spread, aimed there
	Drop(b *Body, it inventory.Item, vx, vz float64)
}

// Body: a bot's player as the bot sees it. The adapter fills it before the bot's turn (Pull) and the bot's changes
// reach the server with Sync, and with every action.
type Body struct {
	EntityId     int32
	Username     string
	X, Y, Z      float64
	Yaw, Pitch   float32
	HP           int16
	Dimension    int32
	Inventory    inventory.Inventory
	HotbarSlot   int16
	LastAttacker int32 // who hurt it last, and when (World.Tick)
	LastAttacked int64
	Handle       any // the adapter's
}

type Mob struct {
	EntityId  int32
	MobType   byte
	Name      string
	X, Y, Z   float64
	Vx, Vz    float64
	HP, MaxHP int16
	Dimension int32
	TargetId  int32
}

type Item struct {
	EntityId    int32
	Item        inventory.Item
	PickupDelay int // ticks before it can be picked up
	X, Y, Z     float64
	Dimension   int32
}

type Player struct {
	EntityId  int32
	Username  string
	X, Y, Z   float64
	Dimension int32
	HP        int16
	IsBot     bool
	Creative  bool
	Ready     bool // logged in and playing (not still authenticating)
}

type Arrow interface {
	Hit() int32 // whom it hit (0: no one yet)
	Done() bool // stuck or gone
}

const (
	playerEyeHeight = 1.62
	skyDim          = 1 // retromc's sky dimension (the Nether is -1)
)

func chunkCoord(x int32) int32 { return x >> 4 }
func chunkOf(x float64) int32  { return int32(math.Floor(x)) >> 4 }

func playerById(w World, id int32) *Player {
	for _, p := range w.Players() {
		if p.EntityId == id {
			return p
		}
	}
	return nil
}
