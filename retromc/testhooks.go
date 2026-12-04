package bot

// Helpers for the harness tests (zz_*_test.go): they reach into a bot from outside its normal flow.

import (
	"fmt"

	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/level"
)

func GiveBotForTest(b *Bot, id int16, n byte) { b.pl.Inventory.AddItem(id, 0, n) }

func BotFeetForTest(b *Bot) (int32, int32, int32) { f := b.feet(); return f.X, f.Y, f.Z }

func BotPlaceForTest(b *Bot, x, y, z float64) { b.path = nil; b.stepping = false; b.place(x, y, z) }

func BotBuiltForTest(b *Bot, x, y, z int32) bool { return b.builtSet()[BlockPos{x, y, z}] }

var _ = level.NewWorld

func BotDebugBuild(w *level.World, b *Bot) string {
	s := ""
	for _, p := range b.planLeft(w) {
		t := BlockPos{p.X, p.Y, p.Z}
		s += fmt.Sprintf("%v repl=%v failed=%d bag=%d support=%v; ", t, replaceable(blockAt(w, t, 0).TypeId), b.failed[t], b.bagCount(int16(p.Id)), hasSupport(w, t, 0))
	}
	return s
}

func GiveBotMetaForTest(b *Bot, id int16, n byte, meta uint16) { b.pl.Inventory.AddItem(id, meta, n) }

func BotBagForTest(b *Bot, id int16) int { return b.bagCount(id) }

func SetBotHPForTest(b *Bot, hp int16) { b.pl.SetHP(hp) }

func BotHPForTest(b *Bot) int16 { return b.pl.HP }

func BotSlotForTest(b *Bot, i int) int16 { return b.pl.Inventory.Items[i].TypeId }

func SetDeathForTest(b *Bot, x, y, z float64) { b.Death = &BotMark{X: x, Y: y, Z: z, Dim: 0} }

// PlaceDoorForTest: a closed wooden door in a wall along X (you walk through it along Z)
func PlaceDoorForTest(w *level.World, x, y, z int32) {
	lo, hi := constants.NewWoodenDoorBlock(), constants.NewWoodenDoorBlock()
	lo.Metadata, hi.Metadata = 2, 10 // closed, facing +X (Facing(1))
	w.SetBlock(x, byte(y), z, lo, 0)
	w.SetBlock(x, byte(y+1), z, hi, 0)
}

func DoorOpenForTest(w *level.World, x, y, z int32) bool { return doorOpen(w, BlockPos{x, y, z}, 0) }

func BotAsleepForTest(b *Bot) bool { return b.asleep }

func BotBedSpawnForTest(b *Bot) *BlockPos { return b.BedSpawn }

func HoldForTest(b *Bot, id int16) {
	inv := &b.pl.Inventory
	for i := 9; i <= 44; i++ {
		if inv.Items[i].TypeId == id {
			inv.Items[i], inv.Items[36] = inv.Items[36], inv.Items[i]
			b.pl.HotbarSlot = 36
			b.Manual = true
			return
		}
	}
}

func ShotsForTest(b *Bot) int { return len(b.shots) }
