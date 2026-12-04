package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"
)

func TestSwim(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "sw"
	x, y, z := int32(40), int32(70), int32(40)
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.2")
		fill(world, x-12, 1, z-14, x+24, y-1, z+14, 1)
		fill(world, x-12, y-2, z-14, x+24, y-1, z+14, 3)
		fill(world, x-12, y, z-14, x+24, y+10, z+14, 0)
		fill(world, x+3, y-5, z-14, x+12, y-1, z+14, 9) // a channel of water 10 wide, 5 deep, across the whole area
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		return true
	})
	watch := func(n int) {
		minY := int32(999)
		for k := 0; k < n; k++ {
			time.Sleep(30 * time.Millisecond)
			st := on(world, func() string {
				b := bot.Bots.Get(name)
				fx, fy, fz := bot.BotFeetForTest(b)
				if fy < minY {
					minY = fy
				}
				v := b.View(world)
				return fmt.Sprintf("feet rel %d %d %d y=%.2f task=%s status=%s", fx-x, fy-y, fz-z, v.Y, v.Task.Kind, v.Status)
			})
			if k%25 == 0 {
				fmt.Println("  ", st)
			}
		}
		fmt.Println("   lowest feet rel y:", minY-y)
	}
	fmt.Println("== across the channel")
	cmd("goto", fmt.Sprint(x+18), fmt.Sprint(y), fmt.Sprint(z))
	watch(300)
	fmt.Println(on(world, func() string { v := bot.Bots.Get(name).View(world); return "  log: " + v.Log[0].Msg }))
	fmt.Println("== to a spot in the water")
	cmd("goto", fmt.Sprint(x+8), fmt.Sprint(y-1), fmt.Sprint(z+3))
	watch(200)
	fmt.Println(on(world, func() string { v := bot.Bots.Get(name).View(world); return "  log: " + v.Log[0].Msg }))
	fmt.Println("== dropped into the water from 6 up")
	on(world, func() bool {
		bot.BotPlaceForTest(bot.Bots.Get(name), float64(x+7)+0.5, float64(y+6), float64(z-5)+0.5)
		return true
	})
	watch(80)
	fmt.Println(on(world, func() string { v := bot.Bots.Get(name).View(world); return fmt.Sprint("  hp ", v.HP) }))
	fmt.Println("== back to land")
	cmd("goto", fmt.Sprint(x), fmt.Sprint(y), fmt.Sprint(z))
	watch(250)
	fmt.Println(on(world, func() string { v := bot.Bots.Get(name).View(world); return "  log: " + v.Log[0].Msg }))
}
