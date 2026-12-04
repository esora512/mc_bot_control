package bot

// Helpers for the harness tests (zz_*_test.go): they reach into a bot from outside its normal flow.

import (
	"fmt"
)

func GiveBotForTest(b *Bot, id int16, n byte) { b.pl.Inventory.AddItem(id, 0, n) }

func BotFeetForTest(b *Bot) (int32, int32, int32) { f := b.feet(); return f.X, f.Y, f.Z }

func BotPlaceForTest(b *Bot, x, y, z float64) { b.path = nil; b.stepping = false; b.place(x, y, z) }

func BotBuiltForTest(b *Bot, x, y, z int32) bool { return b.builtSet()[BlockPos{x, y, z}] }

func BotDebugBuild(w World, b *Bot) string {
	s := ""
	for _, p := range b.planLeft(w) {
		t := BlockPos{p.X, p.Y, p.Z}
		s += fmt.Sprintf("%v repl=%v failed=%d bag=%d support=%v; ", t, replaceable(blockAt(w, t, 0).TypeId), b.failed[t], b.bagCount(int16(p.Id)), hasSupport(w, t, 0))
	}
	return s
}

func GiveBotMetaForTest(b *Bot, id int16, n byte, meta uint16) { b.pl.Inventory.AddItem(id, meta, n) }

func BotBagForTest(b *Bot, id int16) int { return b.bagCount(id) }

func SetBotHPForTest(w World, b *Bot, hp int16) { b.pl.HP = hp; w.Sync(b.pl) }

func BotHPForTest(b *Bot) int16 { return b.pl.HP }

func BotSlotForTest(b *Bot, i int) int16 { return b.pl.Inventory.Items[i].TypeId }

func SetDeathForTest(b *Bot, x, y, z float64) { b.Death = &BotMark{X: x, Y: y, Z: z, Dim: 0} }

func DoorOpenForTest(w World, x, y, z int32) bool { return doorOpen(w, BlockPos{x, y, z}, 0) }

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

func BodyForTest(b *Bot) *Body { return b.pl }

func SetNoDefendForTest(b *Bot, v bool) { b.NoDefend = v }
