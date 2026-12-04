package bot

import (
	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/inventory"
)

// Game rules the bot plans with (the server still decides): copied from retromc's packethandler

// blocks a player walks through (retromc's entities.HasNoCollision)
var noCollision = func() (t [256]bool) {
	for _, id := range []byte{0, 6, 8, 9, 10, 11, 27, 28, 30, 31, 32, 36, 37, 38, 39, 40, 50, 51, 55, 59, 63, 66, 68, 69,
		70, 72, 75, 76, 77, 83, 90} {
		t[id] = true
	}
	return
}()

func doorOpenMeta(meta byte) bool { return meta&4 != 0 }
func doorTopMeta(meta byte) bool  { return meta&8 != 0 }

func pickaxeLevel(id int16) int {
	switch id {
	case constants.WoodenPickaxe.Value, constants.GoldPickaxe.Value:
		return 1
	case constants.StonePickaxe.Value:
		return 2
	case constants.IronPickaxe.Value:
		return 3
	case constants.DiamondPickaxe.Value:
		return 4
	}
	return 0
}
func canHarvest(block byte, held inventory.Item) bool {
	lvl := pickaxeLevel(held.TypeId)
	switch int16(block) {
	case constants.Obsidian.Value:
		return lvl >= 4
	case constants.DiamondOre.Value, constants.DiamondBlock.Value, constants.GoldOre.Value, constants.GoldBlock.Value,
		constants.RedstoneOreOff.Value, constants.RedstoneOreOn.Value:
		return lvl >= 3
	case constants.IronOre.Value, constants.IronBlock.Value, constants.LapisLazuliOre.Value, constants.LapisLazuliBlock.Value:
		return lvl >= 2
	case constants.Stone.Value, constants.Cobblestone.Value, constants.CoalOre.Value, constants.Sandstone.Value,
		constants.MossyCobblestone.Value, constants.Bricks.Value, constants.DoubleStoneSlab.Value, constants.StoneSlab.Value,
		constants.CobblestoneStairs.Value, constants.Furnace.Value, constants.FurnaceLit.Value, constants.Dispenser.Value,
		constants.Netherrack.Value, constants.StonePressurePlate.Value, constants.MonsterSpawner.Value,
		constants.IronDoor.Value:
		return lvl >= 1
	case constants.SnowLayer.Value, constants.SnowBlock.Value:
		return held.IsShovel()
	case constants.Cobweb.Value:
		return held.TypeId == constants.Shears.Value || held.TypeId == constants.WoodenSword.Value ||
			held.TypeId == constants.StoneSword.Value || held.TypeId == constants.IronSword.Value ||
			held.TypeId == constants.GoldSword.Value || held.TypeId == constants.DiamondSword.Value
	}
	return true
}
