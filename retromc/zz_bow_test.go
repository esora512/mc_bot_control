package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
	"github.com/leNicDev/retromc/entities"
)

func TestBowRealtime(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "bow"
	x, y, z := int32(40), int32(70), int32(40)
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	var zs []int32
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.2")
		fill(world, x-20, 1, z-20, x+20, y-1, z+20, 1)
		fill(world, x-20, y-1, z-20, x+20, y-1, z+20, 2)
		fill(world, x-20, y, z-20, x+20, y+8, z+20, 0)
		fill(world, x-20, y+5, z-20, x+20, y+5, z+20, 1)
		for id, e := range world.Entities {
			if _, ok := e.(*entities.Mob); ok {
				delete(world.Entities, id)
			}
		}
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, constants.Bow.Value, 1)
		bot.GiveBotForTest(b, constants.Arrow.Value, 6)
		bot.HoldForTest(b, constants.Bow.Value)
		world.TimeTick = 6000
		zs = append(zs, world.SpawnMobType(constants.Zombie, x+12, y, z, 0, int32(-1)))
		zs = append(zs, world.SpawnMobType(constants.Zombie, x+12, y, z+3, 0, int32(-1)))
		return true
	})
	cmd("attack", fmt.Sprint(zs[0]))
	for k := 0; k < 40; k++ {
		time.Sleep(500 * time.Millisecond)
		fmt.Println(on(world, func() string {
			b := bot.Bots.Get(name)
			v := b.View(world)
			s := fmt.Sprintf("hp=%d pos=%.1f,%.1f arrows=%d shots=%d task=%s %q |", v.HP, v.X, v.Z, countArrows(v), bot.ShotsForTest(b), v.Task.Kind, v.Status)
			for _, id := range zs {
				if m, ok := world.Entities[id].(*entities.Mob); ok {
					s += fmt.Sprintf(" z%d hp=%d at %.1f,%.1f", id, m.HP, m.X, m.Z)
				}
			}
			n := 0
			for _, e := range world.Entities {
				if _, ok := e.(*entities.Arrow); ok {
					n++
				}
			}
			return s + fmt.Sprintf(" | arrows flying %d", n)
		}))
	}
	fmt.Println(on(world, func() string {
		v := bot.Bots.Get(name).View(world)
		s := ""
		for i := len(v.Log) - 1; i >= 0 && i >= len(v.Log)-10; i-- {
			s += "\n     " + v.Log[i].Msg
		}
		return s
	}))
	fmt.Println("== auto-defend with a bow: a zombie comes at it, no order")
	zid := on(world, func() int32 {
		b := bot.Bots.Get(name)
		bot.GiveBotForTest(b, constants.Arrow.Value, 6)
		v := b.View(world)
		return world.SpawnMobType(constants.Zombie, int32(v.X)-12, y, int32(v.Z), 0, int32(-1))
	})
	for k := 0; k < 12; k++ {
		time.Sleep(500 * time.Millisecond)
		fmt.Println(on(world, func() string {
			b := bot.Bots.Get(name)
			v := b.View(world)
			s := fmt.Sprintf("hp=%d arrows=%d task=%s %q |", v.HP, countArrows(v), v.Task.Kind, v.Status)
			if m, ok := world.Entities[zid].(*entities.Mob); ok {
				s += fmt.Sprintf(" zombie hp=%d dist=%.1f", m.HP, (m.X - v.X))
			}
			return s
		}))
	}
}

func countArrows(v bot.BotView) int {
	n := 0
	for _, it := range v.Items {
		if it.Id == constants.Arrow.Value {
			n += int(it.Count)
		}
	}
	return n
}
