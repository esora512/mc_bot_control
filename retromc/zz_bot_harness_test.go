package retromc

import (
	"encoding/json"
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/entities"
	"github.com/leNicDev/retromc/inventory"
	"github.com/leNicDev/retromc/level"
	"github.com/leNicDev/retromc/packet/packets"
	"github.com/leNicDev/retromc/packethandler"
)

func harnessWorld(t *testing.T) (*World, *entities.EntityTracker) {
	dir := os.Getenv("HARNESS_DIR")
	if dir == "" {
		dir = t.TempDir()
	}
	os.MkdirAll(dir, 0o755)
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	wt := os.Getenv("HARNESS_WTYPE")
	if wt == "" {
		wt = "Default"
	}
	world := level.NewWorld("harness", 3257840388504953787, level.GetWorldType(wt))
	world.LoadAccounts()
	world.LoadBans()
	// Give world access to packethandler functions due to forbidden import cycles
	world.SetNewEntityEventPacket(packethandler.NewEntityEventPacket)
	world.SetNewInteractWithBlockPacket(packets.NewInteractWithBlockPacket)

	world.SetNewMobPositionAndRotationOrTeleportPacket(packets.NewMobPositionAndRotationPacketV2)
	world.SetNewPositionAndRotationOrTeleportPacket(packethandler.NewPositionAndRotationOrTeleportPacket)
	world.SetNewTeleportPacket(packethandler.NewTeleportPacket)
	world.SetNewPositionPacket(packethandler.NewPositionOrTeleportPacket)
	world.SetNewRotationPacket(packethandler.NewRotationPacket)
	world.SetNewEntityVelocityPacket(packethandler.NewEntityVelocityPacket)

	world.SetCollectItem(packets.CollectItem)
	world.SetSendSetSlot(packethandler.SendSetSlot)
	world.SetSendContainerData(packethandler.SendContainerData)
	world.SetBroadcastSetSlot(packethandler.BroadcastSetSlot)
	world.SetBroadcastContainerData(packethandler.BroadcastContainerData)
	world.SetBroadcastBlockChange(packets.BroadcastBlockChange)
	world.SetBroadcastMultiBlockChange(packets.BroadcastMultiBlockChange)
	world.SetSendLightRegion(packets.BroadcastChunkRegion)
	world.SetBroadcastTime(packethandler.BroadcastTime)
	world.SetBroadcastWorldMsg(packethandler.BroadcastWorldMsg)
	world.SetSendSetHealth(packethandler.SendSetHealth)
	world.SetHurtPlayer(packethandler.HurtPlayer)
	world.SetAttackEntity(packethandler.AttackEntity)
	world.SetDropItemFromMinedBlock(packethandler.DropItemFromMinedBlock)
	world.SetCloseContainer(packethandler.ForceCloseContainer)

	world.SetSpawnPlayer(packets.NewSpawnPlayerPacket)
	world.SetSpawnObject(packets.NewSpawnObjectPacket)
	world.SetSpawnMob(packets.SpawnMob)
	world.SetSpawnItem(packets.NewSpawnItem)
	world.SetSendEquipment(packets.SetEquipment3)
	world.SetDespawnEntity(packets.NewEntityDespawnPacket)

	world.SetNewAnimationPacket(packethandler.NewAnimationPacket)
	world.SetNewEntityMetadataPacket(packets.NewEntityMetadataPacket)

	world.PrepareNetherSpawn()
	tracker := entities.NewEntityTracker()
	ww := Wrap(world)
	runHarness(ww, tracker)
	return ww, tracker
}

// runHarness: retromc's tick loop (server.go Run), without chunk unloading, and the bots' tick as the addon's
func runHarness(w *World, tracker *entities.EntityTracker) {
	go w.RunCommands()
	go func() {
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			w.Enqueue(func() {
				if w.Frozen {
					w.BroadcastTime(w.TimeTick)
					w.TickPlayers()
				} else {
					for range w.Speed {
						w.AdvanceTick(w.World.Tick+1, tracker)
					}
				}
				w.tracker = tracker
				bot.TickBots(w)
				tracker.Manage(w.World)
				w.FlushBlockQueue()
				w.FlushLight()
				packethandler.FlushPendingChunks(w.World)
			})
		}
	}()
}

func on[T any](w *World, f func() T) T { v, _ := bot.OnWorld(w, f); return v }

func TestBotHarness(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	_ = packets.KeepAlivePacket{}
	token := on(world, func() string {
		b := bot.Bots.Get("tester")
		if err := bot.Bots.Spawn(world, b, "1.2.3.4"); err != nil {
			t.Fatal(err)
		}
		if os.Getenv("HARNESS_KIT") != "" {
			b2 := bot.Bots.Get("tester")
			_ = b2
		}
		return bot.Bots.NewSession("tester")
	})
	fmt.Println("TOKEN", token)
	if os.Getenv("HARNESS_KIT") != "" {
		on(world, func() bool {
			b := bot.Bots.BySession(token)
			bot.GiveBotForTest(b, 274, 1)
			bot.GiveBotForTest(b, 273, 1)
			bot.GiveBotForTest(b, 320, 8)
			return true
		})
	}
	if os.Getenv("HARNESS_CHEST") != "" {
		fmt.Println("CHEST", on(world, func() string {
			b := bot.Bots.BySession(token)
			v := b.View(world)
			x, z := int32(v.X)+3, int32(v.Z)+1
			y := int32(v.Y)
			for y > 1 && world.GetBlock(x, byte(y-1), z, 0).TypeId == 0 {
				y--
			}
			world.SetBlockInQueue(x, y, z, constants.WBlock{TypeId: 54}, 0)
			world.PlaceChest(x, y, z, 0)
			if os.Getenv("HARNESS_DCHEST") != "" { // and a second half next to it
				world.SetBlockInQueue(x+1, y, z, constants.WBlock{TypeId: 54}, 0)
				world.PlaceChest(x+1, y, z, 0)
			}
			c := world.GetChest(x, y, z, 0)
			if len(c.Items) > 30 {
				c.Items[30] = inventory.NewItem(265, 7, 0)
				c.Items[40] = inventory.NewItem(4, 33, 0)
			}
			c.Items[0] = inventory.NewItem(257, 1, 0)
			c.Items[1] = inventory.NewItem(278, 1, 0)
			c.Items[2] = inventory.NewItem(297, 12, 0)
			c.Items[3] = inventory.NewItem(3, 64, 0)
			c.Items[9] = inventory.NewItem(4, 40, 0)
			m, err := bot.BotCommand(world, b, "sethome", []string{fmt.Sprint(x), fmt.Sprint(y), fmt.Sprint(z)}, "1.2.3.4")
			return fmt.Sprint(m, err)
		}))
	}
	if n := os.Getenv("HARNESS_ZOMBIES"); n != "" {
		var k int
		fmt.Sscanf(n, "%d", &k)
		go func() {
			time.Sleep(8 * time.Second)
			on(world, func() bool {
				b := bot.Bots.BySession(token)
				v := b.View(world)
				if os.Getenv("HARNESS_SWORD") != "" {
					bot.GiveBotForTest(b, 267, 1)
				}
				for i := 0; i < k; i++ {
					world.SpawnMobType(constants.Zombie, int32(v.X)+2+int32(i), int32(v.Y)+1, int32(v.Z)+2, 0, int32(-1))
				}
				return true
			})
			fmt.Println("ZOMBIES SPAWNED")
		}()
	}
	if t := os.Getenv("HARNESS_TIME"); t != "" {
		var tt int64
		fmt.Sscanf(t, "%d", &tt)
		on(world, func() bool { world.TimeTick = tt; world.Frozen = os.Getenv("HARNESS_FREEZE") != ""; return true })
	}
	if os.Getenv("HARNESS_TORCHES") != "" {
		on(world, func() bool {
			v := bot.Bots.BySession(token).View(world)
			for _, d := range [][2]int32{{4, 3}, {-5, 2}, {2, -6}, {-3, -4}, {8, -1}} {
				x, z := int32(v.X)+d[0], int32(v.Z)+d[1]
				y := int32(110)
				for y > 1 && world.GetBlock(x, byte(y-1), z, 0).TypeId == 0 {
					y--
				}
				world.SetBlockInQueue(x, y, z, constants.WBlock{TypeId: 50, Metadata: 5}, 0)
			}
			return true
		})
	}
	if os.Getenv("HARNESS_HOLE") != "" {
		time.Sleep(4 * time.Second) // let it land
		fmt.Println("HOLE", on(world, func() string {
			b := bot.Bots.BySession(token)
			for _, it := range [][2]int16{{3, 64}, {4, 40}, {58, 1}, {61, 1}, {54, 2}, {50, 16}, {274, 1}, {263, 4}, {15, 6}} {
				bot.GiveBotForTest(b, it[0], byte(it[1]))
			}
			bot.GiveBotMetaForTest(b, 35, 8, 14)
			x, y, z := bot.BotFeetForTest(b)
			for xx := x - 8; xx <= x+8; xx++ { // flat ground first, nothing overhead
				for zz := z - 8; zz <= z+8; zz++ {
					for yy := y - 6; yy < y+12; yy++ {
						id := byte(0)
						if yy < y-1 {
							id = 3
						} else if yy == y-1 {
							id = 2
						}
						world.SetBlock(xx, byte(yy), zz, constants.WBlock{TypeId: id}, 0)
					}
				}
			}
			for yy := y - 3; yy < y; yy++ { // a 1x1 hole 3 deep, 3 east
				world.SetBlock(x+3, byte(yy), z, constants.WBlock{}, 0)
			}
			for xx := x - 3; xx <= x-1; xx++ { // and a 3x1 trench 2 deep, west
				for yy := y - 2; yy < y; yy++ {
					world.SetBlock(xx, byte(yy), z+2, constants.WBlock{}, 0)
				}
			}
			return fmt.Sprint(x, y, z)
		}))
	}
	job := os.Getenv("HARNESS_JOB")
	if job == "" {
		job = "stone 20"
	}
	var args []string
	json.Unmarshal([]byte(`["`+job[:len(job)-len(" 20")]+`","20"]`), &args)
	msg := on(world, func() string {
		b := bot.Bots.BySession(token)
		m, err := bot.BotCommand(world, b, "mine", args, "1.2.3.4")
		if err != nil {
			return "ERR " + err.Error()
		}
		return m
	})
	fmt.Println("CMD", msg)
	if addr := os.Getenv("HARNESS_WEB"); addr != "" {
		bot.StartWeb(world, addr)
	}
	secs := 60
	if os.Getenv("HARNESS_SECS") != "" {
		fmt.Sscanf(os.Getenv("HARNESS_SECS"), "%d", &secs)
	}
	for i := 0; i < secs; i += 5 {
		time.Sleep(5 * time.Second)
		line := on(world, func() string {
			v := bot.Bots.BySession(token).View(world)
			return fmt.Sprintf("t=%d pos=%.1f %.1f %.1f hp=%d status=%q anim=%s task=%+v items=%d path=%d", i+5, v.X, v.Y, v.Z, v.HP, v.Status, v.Anim, v.Task, len(v.Items), len(v.Path))
		})
		fmt.Println(line)
	}
	out := on(world, func() string {
		v := bot.Bots.BySession(token).View(world)
		j, _ := json.MarshalIndent(map[string]any{"stats": v.Stats, "log": v.Log, "items": v.Items}, "", " ")
		return string(j)
	})
	fmt.Println(out)
}

func TestBotReload(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	on(world, func() bool { bot.Bots.Load(world); return true })
	time.Sleep(3 * time.Second)
	fmt.Println(on(world, func() string {
		b := bot.Bots.Get("tester")
		v := b.View(world)
		return fmt.Sprintf("out=%v pos=%.1f %.1f %.1f items=%d status=%q task=%+v mined=%v home=%v online=%d", v.Out, v.X, v.Y, v.Z, len(v.Items), v.Status, v.Task, v.Stats.Mined, v.Home, world.OnlineCount())
	}))
}

// PlaceDoorForTest: a closed wooden door in a wall along X (you walk through it along Z)
func PlaceDoorForTest(w *World, x, y, z int32) {
	lo, hi := constants.NewWoodenDoorBlock(), constants.NewWoodenDoorBlock()
	lo.Metadata, hi.Metadata = 2, 10 // closed, facing +X (Facing(1))
	w.SetBlock(x, byte(y), z, lo, 0)
	w.SetBlock(x, byte(y+1), z, hi, 0)
}
