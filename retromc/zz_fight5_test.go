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

func TestFightRealtime(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "rt"
	x, y, z := int32(40), int32(70), int32(40)
	cmd := func(c string, args ...string) {
		fmt.Println(">", c, args, on(world, func() string {
			m, err := bot.BotCommand(world, bot.Bots.Get(name), c, args, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
	}
	mobs := func() string {
		return on(world, func() string {
			s := ""
			for _, e := range world.Entities {
				if m, ok := e.(*entities.Mob); ok && m.HP > 0 {
					s += fmt.Sprintf("%s(%d) ", m.GetName(), m.HP)
				}
			}
			return s
		})
	}
	on(world, func() bool {
		b := bot.Bots.Get(name)
		bot.Bots.Spawn(world, b, "1.2.3.2")
		fill(world, x-14, 1, z-14, x+14, y-1, z+14, 1)
		fill(world, x-14, y-1, z-14, x+14, y-1, z+14, 2)
		fill(world, x-14, y, z-14, x+14, y+8, z+14, 0)
		fill(world, x-14, y+4, z-14, x+14, y+4, z+14, 1) // a roof: daytime (no monsters spawn), and these don't burn
		for id, e := range world.Entities {              // a clean field: no wandering animals
			if _, ok := e.(*entities.Mob); ok {
				delete(world.Entities, id)
			}
		}
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 267, 1) // an iron sword
		world.TimeTick = 6000
		for i := int32(0); i < 3; i++ {
			world.SpawnMobType(constants.Zombie, x+5+i, y, z+4-2*i, 0, int32(-1))
		}
		return true
	})
	held := on(world, func() string { v := bot.Bots.Get(name).View(world); return fmt.Sprint(v.Held) })
	fmt.Println("== three zombies (under a roof, by day); it holds slot", held, " mobs:", mobs())
	for k := 0; k < 40; k++ {
		time.Sleep(500 * time.Millisecond)
		st := on(world, func() string {
			b := bot.Bots.Get(name)
			v := b.View(world)
			en := ""
			if v.Combat != nil {
				for _, e := range v.Combat.Enemies {
					en += fmt.Sprintf("%s %d/%d %.1fm target=%v; ", e.Name, e.HP, e.Max, e.Dist, e.Turn)
				}
			}
			return fmt.Sprintf("hp=%d task=%s status=%q panel=[%s]", v.HP, v.Task.Kind, v.Status, en)
		})
		if k%4 == 0 {
			fmt.Println("  ", st, "| mobs:", mobs())
		}
	}
	fmt.Println(on(world, func() string {
		v := bot.Bots.Get(name).View(world)
		s := ""
		for i := len(v.Log) - 1; i >= 0 && i >= len(v.Log)-12; i-- {
			s += "\n     " + v.Log[i].Msg
		}
		return fmt.Sprintf("  kills=%d hp=%d log:%s", v.Stats.Kills, v.HP, s)
	}))
	fmt.Println("== a pig, ordered")
	pig := on(world, func() int32 { return world.SpawnMobType(constants.Pig, x-6, y, z-6, 0, int32(-1)) })
	pid := pig
	cmd("attack", fmt.Sprint(pid))
	for k := 0; k < 8; k++ {
		time.Sleep(time.Second)
		fmt.Println("  ", on(world, func() string {
			v := bot.Bots.Get(name).View(world)
			return fmt.Sprintf("task=%s status=%q", v.Task.Kind, v.Status)
		}))
	}
	fmt.Println("  the pig:", on(world, func() string {
		if m, ok := world.Entities[pid].(*entities.Mob); ok {
			return fmt.Sprint(m.GetName(), " hp ", m.HP)
		}
		return "gone"
	}))
	fmt.Println("  mobs:", mobs(), on(world, func() string {
		v := bot.Bots.Get(name).View(world)
		return "task=" + v.Task.Kind + " last: " + v.Log[0].Msg
	}))

	fmt.Println("== auto-defend off: a zombie right next to it")
	cmd("defend", "off")
	zid := on(world, func() int32 { return world.SpawnMobType(constants.Zombie, x+1, y, z, 0, int32(-1)) })
	zhp := func() string {
		return on(world, func() string {
			if m, ok := world.Entities[zid].(*entities.Mob); ok {
				return fmt.Sprint("zombie hp ", m.HP)
			}
			return "zombie gone"
		})
	}
	for k := 0; k < 4; k++ {
		time.Sleep(time.Second)
		fmt.Println("  ", zhp(), on(world, func() string {
			v := bot.Bots.Get(name).View(world)
			return fmt.Sprintf("bot hp=%d task=%s defend=%v status=%q", v.HP, v.Task.Kind, v.Defend, v.Status)
		}))
	}
	cmd("defend", "on")
	for k := 0; k < 4; k++ {
		time.Sleep(time.Second)
		fmt.Println("  ", zhp(), on(world, func() string {
			v := bot.Bots.Get(name).View(world)
			return fmt.Sprintf("bot hp=%d task=%s defend=%v status=%q", v.HP, v.Task.Kind, v.Defend, v.Status)
		}))
	}
}
