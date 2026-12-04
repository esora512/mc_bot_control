package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/packethandler"
)

// TestFightBackPlayer: its owner's hit is ignored; anyone else's is fought back
func TestFightBackPlayer(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	x, y, z := int32(40), int32(70), int32(40)
	on(world, func() bool {
		b, r := bot.Bots.Get("pv"), bot.Bots.Get("rival")
		bot.Bots.Spawn(world, b, "1.2.3.2")
		bot.Bots.Spawn(world, r, "1.2.3.3")
		fill(world, x-14, 1, z-14, x+14, y-1, z+14, 1)
		fill(world, x-14, y, z-14, x+14, y+8, z+14, 0)
		fill(world, x-14, y+4, z-14, x+14, y+4, z+14, 1)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.BotPlaceForTest(r, float64(x)+6.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 267, 1)
		_, rp := hOf(bot.BodyForTest(r))
		rp.IsBot = false // stands in for a human player
		bot.SetNoDefendForTest(r, true)
		world.TimeTick = 6000
		return true
	})
	state := func() string {
		return on(world, func() string {
			b, r := bot.Bots.Get("pv"), bot.Bots.Get("rival")
			v := b.View(world)
			en := ""
			if v.Combat != nil {
				for _, e := range v.Combat.Enemies {
					en += fmt.Sprintf("%s %d/%d %.1fm; ", e.Name, e.HP, e.Max, e.Dist)
				}
			}
			rhp := int16(-1)
			if rb := bot.BodyForTest(r); rb != nil {
				rhp = rb.HP
			}
			return fmt.Sprintf("task=%s status=%q panel=[%s] rivalHP=%d", v.Task.Kind, v.Status, en, rhp)
		})
	}
	hit := func(as string) {
		on(world, func() bool {
			b, r := bot.Bots.Get("pv"), bot.Bots.Get("rival")
			_, rp := hOf(bot.BodyForTest(r))
			_, bp := hOf(bot.BodyForTest(b))
			rp.Username = as
			packethandler.HurtPlayer(world.World, bp, rp, 1)
			return true
		})
	}
	hit(on(world, func() string { return bot.Bots.Get("pv").Owner }))
	time.Sleep(time.Second)
	own := state()
	fmt.Println("== hit by its owner:", own)
	hit("Griefer")
	for k := 0; k < 16; k++ {
		time.Sleep(500 * time.Millisecond)
		if k%2 == 0 {
			fmt.Println("  ", state())
		}
	}
	fmt.Println(on(world, func() string {
		v := bot.Bots.Get("pv").View(world)
		s := ""
		for i := len(v.Log) - 1; i >= 0 && i >= len(v.Log)-6; i-- {
			s += "\n     " + v.Log[i].Msg
		}
		return "log:" + s
	}))
}
