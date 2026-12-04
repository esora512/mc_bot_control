package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
)

func TestHunt(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "hu"
	var pig int32
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.7")
		x, y, z := int32(40), int32(70), int32(40)
		fill(world, x-30, 1, z-8, x+30, y-1, z+8, 1)
		fill(world, x-30, y-1, z-8, x+30, y-1, z+8, 3)
		fill(world, x-30, y, z-8, x+30, y+8, z+8, 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 272, 1)
		pig = world.SpawnMobType(constants.Pig, x+25, y, z, 0, -1)
		return true
	})
	time.Sleep(2 * time.Second)
	fmt.Println(on(world, func() string {
		m, err := bot.BotCommand(world, bot.Bots.Get(name), "attack", []string{fmt.Sprint(pig), "heavy"}, "1.2.3.4")
		return fmt.Sprint("attack: ", m, " ", err)
	}))
	for k := 0; k < 20; k++ {
		time.Sleep(time.Second)
		s := on(world, func() string {
			b := bot.Bots.Get(name)
			v := b.View(world)
			x, y, z := bot.BotFeetForTest(b)
			c := "no fight"
			if v.Combat != nil {
				c = fmt.Sprintf("fight with %d", len(v.Combat.Enemies))
			}
			return fmt.Sprintf("t=%d feet=%d %d %d task=%s %s status=%q log=%s", k, x, y, z, v.Task.Kind, c, v.Status, v.Log[0].Msg)
		})
		fmt.Println(s)
	}
}
