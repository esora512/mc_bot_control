package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"
)

func TestStations(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "st"
	var x, y, z int32
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	wait := func(secs int) {
		for k := 0; k < secs; k += 2 {
			time.Sleep(2 * time.Second)
			if on(world, func() bool { return bot.Bots.Get(name).View(world).Task.Kind == "" }) {
				break
			}
		}
		on(world, func() bool {
			v := bot.Bots.Get(name).View(world)
			for j := min(5, len(v.Log)-1); j >= 0; j-- {
				fmt.Println("   log:", v.Log[j].Msg)
			}
			return true
		})
	}
	bag := func(ids ...int16) {
		fmt.Println("   bag:", on(world, func() string {
			s := ""
			for _, id := range ids {
				s += fmt.Sprintf("%d=%d ", id, bot.BotBagForTest(bot.Bots.Get(name), id))
			}
			return s
		}))
	}
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.9")
		x, y, z = 40, 70, 40
		fill(world, x-8, 1, z-8, x+8, y-1, z+8, 1)
		fill(world, x-8, y-1, z-8, x+8, y-1, z+8, 3)
		fill(world, x-8, y, z-8, x+8, y+8, z+8, 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		for _, it := range [][2]int16{{274, 1}, {58, 1}, {61, 1}, {54, 1}, {50, 4}, {5, 20}, {280, 8}, {15, 5}, {263, 2}, {4, 10}} {
			bot.GiveBotForTest(b, it[0], byte(it[1]))
		}
		bot.GiveBotMetaForTest(b, 35, 3, 14) // red wool
		bot.GiveBotMetaForTest(b, 35, 3, 0)  // white wool
		return true
	})
	fmt.Println("== 1: plan a table, furnace, chest, torch, red wool")
	on(world, func() bool {
		b := bot.Bots.Get(name)
		err := b.SetPlan(world, []bot.PlanBlock{{X: x + 3, Y: y, Z: z, Id: 58}, {X: x + 3, Y: y, Z: z + 2, Id: 61}, {X: x + 3, Y: y, Z: z - 2, Id: 54},
			{X: x - 3, Y: y, Z: z, Id: 50}, {X: x - 3, Y: y, Z: z + 2, Id: 35, M: 14}})
		fmt.Println("   setplan:", err, len(b.Plan))
		return true
	})
	cmd("build")
	wait(20)
	on(world, func() bool {
		for _, p := range [][3]int32{{3, 0, 0}, {3, 0, 2}, {3, 0, -2}, {-3, 0, 0}, {-3, 0, 2}} {
			blk := world.GetBlock(x+p[0], byte(y+p[1]), z+p[2], 0)
			fmt.Printf("   at %v: id=%d meta=%d\n", p, blk.TypeId, blk.Metadata)
		}
		fmt.Println("   furnace container:", world.GetFurnace(x+3, y, z+2, 0) != nil, "chest:", world.GetChest(x+3, y, z-2, 0) != nil)
		return true
	})
	fmt.Println("== 2: make the bot-built chest home (trusted?)")
	cmd("sethome", fmt.Sprint(x+3), fmt.Sprint(y), fmt.Sprint(z-2))
	fmt.Println("   trusted:", on(world, func() bool { return bot.Bots.Get(name).View(world).HomeTrusted }))
	fmt.Println("== 3: smelt 5 iron ore at the furnace it built")
	cmd("smelt", "15", "5")
	wait(70)
	bag(15, 265, 263, 61)
	fmt.Println("== 4: take the built table away, then craft a pickaxe (3x3): its own table, picked up after")
	on(world, func() bool {
		b := bot.Bots.Get(name)
		b.SetPlan(world, []bot.PlanBlock{{X: x + 3, Y: y, Z: z, Id: 0}})
		return true
	})
	cmd("build")
	wait(15)
	bag(58)
	cmd("craft", "stone_pickaxe", "1")
	wait(25)
	bag(58, 274)
	fmt.Println("== 5: smelt with its own furnace: take the built one away first")
	on(world, func() bool {
		bot.GiveBotForTest(bot.Bots.Get(name), 12, 3)
		bot.Bots.Get(name).SetPlan(world, []bot.PlanBlock{{X: x + 3, Y: y, Z: z + 2, Id: 0}})
		return true
	})
	cmd("build")
	wait(15)
	bag(61, 12, 20)
	cmd("smelt", "12", "3")
	wait(50)
	bag(61, 12, 20, 5)
}
