package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"
)

func TestArea(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "ar"
	x, y, z := int32(40), int32(70), int32(40)
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.6")
		fill(world, x-10, 1, z-10, x+10, y-1, z+10, 1)
		fill(world, x-10, y-1, z-10, x+10, y-1, z+10, 3)
		fill(world, x-10, y, z-10, x+10, y+8, z+10, 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 274, 1)
		bot.GiveBotForTest(b, 273, 1)
		return true
	})
	fmt.Println(on(world, func() string {
		m, err := bot.BotCommand(world, bot.Bots.Get(name), "minearea",
			[]string{fmt.Sprint(x + 2), fmt.Sprint(y - 1), fmt.Sprint(z - 1), fmt.Sprint(x + 6), fmt.Sprint(y - 3), fmt.Sprint(z + 1)}, "1.2.3.4")
		return fmt.Sprint("minearea: ", m, " ", err)
	}))
	for k := 0; k < 60; k++ {
		time.Sleep(2 * time.Second)
		done := on(world, func() bool {
			b := bot.Bots.Get(name)
			v := b.View(world)
			fx, fy, fz := bot.BotFeetForTest(b)
			a := ""
			if v.Area != nil {
				a = fmt.Sprintf("%d/%d", v.Area.Done, v.Area.Want)
			}
			fmt.Printf("  t=%d feet=%d %d %d task=%s area=%s status=%q\n", 2*k+2, fx-x, fy-y, fz-z, v.Task.Kind, a, v.Status)
			return v.Task.Kind == ""
		})
		if done {
			break
		}
	}
	on(world, func() bool {
		left := 0
		for xx := x + 2; xx <= x+6; xx++ {
			for yy := y - 3; yy <= y-1; yy++ {
				for zz := z - 1; zz <= z+1; zz++ {
					if world.GetBlock(xx, byte(yy), zz, 0).TypeId != 0 {
						left++
					}
				}
			}
		}
		b := bot.Bots.Get(name)
		v := b.View(world)
		for j := min(4, len(v.Log)-1); j >= 0; j-- {
			fmt.Println("  log:", v.Log[j].Msg)
		}
		fmt.Printf("RESULT left in area: %d of 45; dirt in bag %d, cobble %d\n", left, bot.BotBagForTest(b, 3), bot.BotBagForTest(b, 4))
		return true
	})
}
