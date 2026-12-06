package retromc

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/esora512/mc_bot_control/bot"
)

// TestDigSight: on a bridge over a drop, asked to mine a block under the bridge, the bot can't: the bridge is in
// the way of its eyes, and there's nowhere else to stand. A block it can see is mined.
func TestDigSight(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "sight"
	x, y, z := int32(40), int32(80), int32(40)
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	block := func(dx, dy, dz int32) byte {
		return on(world, func() byte { return world.GetBlock(x+dx, byte(y+dy), z+dz, 0).TypeId })
	}
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.2")
		fill(world, x-12, y-20, z-12, x+12, y+6, z+12, 0)
		fill(world, x-5, y-1, z, x+5, y-1, z, 4) // the bridge (cobblestone)
		fill(world, x, y-3, z, x, y-3, z, 1)     // stone, two under the bridge
		fill(world, x+3, y, z, x+3, y, z, 1)     // stone on the bridge, in sight
		bot.BotPlaceForTest(b, float64(x+1)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 278, 1) // a diamond pickaxe, and nothing to build with
		return true
	})
	wait := func(s int) {
		for k := 0; k < s*10; k++ {
			time.Sleep(100 * time.Millisecond)
			if on(world, func() string { return bot.Bots.Get(name).View(world).Task.Kind }) == "" {
				return
			}
		}
	}
	cmd("dig", fmt.Sprint(x), fmt.Sprint(y-3), fmt.Sprint(z))
	wait(15)
	under := block(0, -3, 0)
	fmt.Println("  under the bridge still there:", under == 1, " bridge intact:", block(0, -1, 0) == 4 && block(1, -1, 0) == 4)
	cmd("dig", fmt.Sprint(x+3), fmt.Sprint(y), fmt.Sprint(z))
	wait(15)
	seen := block(3, 0, 0)
	fmt.Println("  the one in sight mined:", seen == 0)
	if under != 1 {
		t.Errorf("mined the block under the bridge, through the bridge")
	}
	if seen != 0 {
		t.Errorf("didn't mine the block in sight")
	}
}

// TestPlaceSight: the same, putting a block down: not on a block under the bridge (it would have to click its top
// through the bridge), but on one in sight.
func TestPlaceSight(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "sightplace"
	x, y, z := int32(-40), int32(80), int32(40)
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	block := func(dx, dy, dz int32) byte {
		return on(world, func() byte { return world.GetBlock(x+dx, byte(y+dy), z+dz, 0).TypeId })
	}
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.2")
		fill(world, x-12, y-20, z-12, x+12, y+6, z+12, 0)
		fill(world, x-5, y-1, z, x+5, y-1, z, 4) // the bridge (cobblestone)
		fill(world, x, y-4, z, x, y-4, z, 1)     // stone, under the bridge
		bot.BotPlaceForTest(b, float64(x+1)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 5, 2) // planks (not what it builds pillars and bridges with)
		return true
	})
	wait := func(s int) {
		for k := 0; k < s*10; k++ {
			time.Sleep(100 * time.Millisecond)
			if on(world, func() string { return bot.Bots.Get(name).View(world).Task.Kind }) == "" {
				return
			}
		}
	}
	for i := 36; i <= 44; i++ {
		if on(world, func() int16 { return bot.BotSlotForTest(bot.Bots.Get(name), i) }) == 5 {
			cmd("hold", fmt.Sprint(i))
		}
	}
	cmd("place", fmt.Sprint(x), fmt.Sprint(y-3), fmt.Sprint(z))
	wait(15)
	under := block(0, -3, 0)
	fmt.Println("  put under the bridge:", under == 5)
	cmd("place", fmt.Sprint(x+3), fmt.Sprint(y), fmt.Sprint(z))
	wait(15)
	seen := block(3, 0, 0)
	fmt.Println("  put on the bridge, in sight:", seen == 5)
	if under != 0 {
		t.Errorf("put a block under the bridge, clicking through the bridge")
	}
	if seen != 5 {
		t.Errorf("didn't put the block in sight down")
	}
}
