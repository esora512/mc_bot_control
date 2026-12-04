package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
)

func TestTwoMobs(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "tm"
	x, y, z := int32(40), int32(70), int32(40)
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.3")
		fill(world, x-12, 1, z-12, x+12, y-1, z+12, 1)
		fill(world, x-12, y-1, z-12, x+12, y-1, z+12, 3)
		fill(world, x-12, y, z-12, x+12, y+8, z+12, 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 276, 1)
		for i := int32(0); i < 4; i++ {
			world.SpawnMobType(constants.Zombie, x+2+i, y, z+2, 0, -1)
		}
		world.TimeTick = 18000
		return true
	})
	most := 0
	for k := 0; k < 40; k++ {
		time.Sleep(time.Second)
		n := on(world, func() int {
			v := bot.Bots.Get(name).View(world)
			if v.Combat == nil {
				return 0
			}
			return len(v.Combat.Enemies)
		})
		most = max(most, n)
		if k < 8 {
			fmt.Printf("t=%d enemies=%d %s\n", k, n, on(world, func() string {
				v := bot.Bots.Get(name).View(world)
				if v.Combat != nil && len(v.Combat.Log) > 0 {
					return fmt.Sprintf("hp=%d | %v", v.HP, v.Combat.Log[max(0, len(v.Combat.Log)-4):])
				}
				return v.Log[0].Msg
			}))
		}
	}
	fmt.Println("RESULT most mobs in the fight at once:", most)
	fmt.Println("== death mark next to it")
	on(world, func() bool {
		bot.SetDeathForTest(bot.Bots.Get(name), float64(x)+1.5, float64(y), float64(z)+0.5)
		return true
	})
	time.Sleep(2 * time.Second)
	fmt.Println(on(world, func() string {
		v := bot.Bots.Get(name).View(world)
		return fmt.Sprintf("death mark still there: %v; log: %s", v.Death != nil, v.Log[0].Msg)
	}))
	on(world, func() bool {
		bot.SetDeathForTest(bot.Bots.Get(name), float64(x)+40, float64(y), float64(z))
		return true
	})
	fmt.Println(on(world, func() string {
		m, err := bot.BotCommand(world, bot.Bots.Get(name), "forgetdeath", nil, "1.2.3.4")
		return fmt.Sprint("forgetdeath: ", m, " ", err, " still there: ", bot.Bots.Get(name).View(world).Death != nil)
	}))
}
