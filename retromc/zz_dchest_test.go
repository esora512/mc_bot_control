package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
)

func TestDoubleChest(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "dc"
	x, y, z := int32(44), int32(70), int32(40)
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.5")
		fill(world, x-8, 1, z-8, x+8, y-1, z+8, 1)
		fill(world, x-8, y-1, z-8, x+8, y-1, z+8, 3)
		fill(world, x-8, y, z-8, x+8, y+8, z+8, 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		// a double chest across the chunk border at x = 48
		for _, cx := range []int32{47, 48} {
			world.SetBlock(cx, byte(y), z+2, constants.WBlock{TypeId: 54}, 0)
			world.PlaceChest(cx, y, z+2, 0)
		}
		for i := 0; i < 30; i++ {
			bot.GiveBotForTest(b, 3, 64)
		}
		return true
	})
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	cmd("sethome", "47", fmt.Sprint(y), fmt.Sprint(z+2))
	on(world, func() bool {
		world.GetOrCreateChunk(2, 2, 0).HasChanged = false
		world.GetOrCreateChunk(3, 2, 0).HasChanged = false
		return true
	})
	cmd("deposit")
	time.Sleep(5 * time.Second)
	fmt.Println(on(world, func() string {
		c := world.GetChest(47, y, z+2, 0)
		first, second := 0, 0
		for i, it := range c.Items {
			if it.TypeId == 3 {
				if i < 27 {
					first++
				} else {
					second++
				}
			}
		}
		v := bot.Bots.Get(name).View(world)
		return fmt.Sprintf("size=%d stacks in first half=%d second half=%d; page sees %d slots; chunk x=47 changed=%v, x=48 changed=%v; log=%s",
			c.Size, first, second, v.HomeSize, world.GetOrCreateChunk(2, 2, 0).HasChanged, world.GetOrCreateChunk(3, 2, 0).HasChanged, v.Log[0].Msg)
	}))
	fmt.Println("== break the half home was set on (x=47)")
	on(world, func() bool {
		world.BreakContainer(47, y, z+2, 54, 0)
		world.SetBlock(47, byte(y), z+2, constants.WBlock{}, 0)
		bot.GiveBotForTest(bot.Bots.Get(name), 4, 10)
		return true
	})
	cmd("deposit")
	time.Sleep(5 * time.Second)
	fmt.Println(on(world, func() string {
		v := bot.Bots.Get(name).View(world)
		return fmt.Sprintf("home=%v homeSize=%d log: %s | %s", *v.Home, v.HomeSize, v.Log[0].Msg, v.Log[1].Msg)
	}))
}
