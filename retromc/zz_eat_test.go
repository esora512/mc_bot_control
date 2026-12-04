package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
)

func TestEatStore(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "ea"
	x, y, z := int32(40), int32(70), int32(40)
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	show := func() {
		fmt.Println("  ", on(world, func() string {
			b := bot.Bots.Get(name)
			v := b.View(world)
			return fmt.Sprintf("hp=%d bread=%d stew=%d bowl=%d pork=%d dirt=%d task=%s log=%s", bot.BotHPForTest(b), bot.BotBagForTest(b, 297),
				bot.BotBagForTest(b, 282), bot.BotBagForTest(b, 281), bot.BotBagForTest(b, 320), bot.BotBagForTest(b, 3), v.Task.Kind, v.Log[0].Msg)
		}))
	}
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.8")
		fill(world, x-10, 1, z-10, x+10, y-1, z+10, 1)
		fill(world, x-10, y-1, z-10, x+10, y-1, z+10, 3)
		fill(world, x-10, y, z-10, x+10, y+8, z+10, 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		for _, it := range [][2]int16{{297, 3}, {282, 1}, {320, 2}, {3, 20}, {54, 1}, {272, 1}} {
			bot.GiveBotForTest(b, it[0], byte(it[1]))
		}
		bot.SetBotHPForTest(world, b, 12)
		return true
	})
	fmt.Println("== eat (best fit for 8 missing: cooked pork)")
	cmd("eat")
	show()
	cmd("eat")
	fmt.Println("== hurt to 4, eat the stew slot -> bowl back")
	on(world, func() bool { bot.SetBotHPForTest(world, bot.Bots.Get(name), 4); return true })
	cmd("eat")
	show()
	fmt.Println("== store the dirt stack in a chest it puts down")
	chestSlot := on(world, func() int {
		for i := 9; i <= 44; i++ {
			if bot.BotSlotForTest(bot.Bots.Get(name), i) == 54 {
				return i
			}
		}
		return -1
	})
	cmd("hold", fmt.Sprint(chestSlot))
	cmd("place", fmt.Sprint(x+3), fmt.Sprint(y), fmt.Sprint(z))
	time.Sleep(3 * time.Second)
	cmd("sethome", fmt.Sprint(x+3), fmt.Sprint(y), fmt.Sprint(z))
	slot := on(world, func() int {
		for i := 9; i <= 44; i++ {
			if bot.BotSlotForTest(bot.Bots.Get(name), i) == 3 {
				return i
			}
		}
		return -1
	})
	cmd("store", fmt.Sprint(slot))
	time.Sleep(4 * time.Second)
	show()
	fmt.Println("   chest has dirt:", on(world, func() int {
		n := 0
		for _, it := range world.GetChest(x+3, y, z, 0).Items {
			if it.TypeId == 3 {
				n += int(it.Count)
			}
		}
		return n
	}), " bread still in bag (not stored)")
	fmt.Println("== a fight at low health: it eats on its turn when nobody watches")
	on(world, func() bool {
		bot.SetBotHPForTest(world, bot.Bots.Get(name), 6)
		world.SpawnMobType(constants.Zombie, x-2, y, z, 0, -1)
		return true
	})
	for k := 0; k < 12; k++ {
		time.Sleep(2 * time.Second)
		show()
	}
}
