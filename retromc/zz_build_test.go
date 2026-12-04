package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
)

type sc struct {
	name  string
	setup func(w *World, x, y, z int32) []bot.PlanBlock // x,y,z: bot's feet
	dig   [3]int32                                      // with digOrder: relative block to dig
	isDig bool
	secs  int
}

func fill(w *World, x0, y0, z0, x1, y1, z1 int32, id byte) {
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			for z := z0; z <= z1; z++ {
				w.SetBlock(x, byte(y), z, constants.WBlock{TypeId: id}, 0)
			}
		}
	}
}

func TestBuildScenarios(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	scs := []sc{
		{name: "fill a 1x1 hole 3 deep", secs: 15, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+3, y-3, z, x+3, y-1, z, 0)
			return []bot.PlanBlock{{X: x + 3, Y: y - 3, Z: z, Id: 3}, {X: x + 3, Y: y - 2, Z: z, Id: 3}, {X: x + 3, Y: y - 1, Z: z, Id: 3}}
		}},
		{name: "fill a 3x3 pit 2 deep", secs: 20, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+3, y-2, z-1, x+5, y-1, z+1, 0)
			var p []bot.PlanBlock
			for xx := x + 3; xx <= x+5; xx++ {
				for zz := z - 1; zz <= z+1; zz++ {
					for yy := y - 2; yy <= y-1; yy++ {
						p = append(p, bot.PlanBlock{X: xx, Y: yy, Z: zz, Id: 4})
					}
				}
			}
			return p
		}},
		{name: "pillar in a cave 15 below", secs: 60, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+2, y-20, z-4, x+12, y-11, z+6, 1) // solid stone shell
			fill(w, x+3, y-18, z-3, x+11, y-15, z+5, 0) // the cave
			var p []bot.PlanBlock
			for yy := y - 18; yy <= y-15; yy++ {
				p = append(p, bot.PlanBlock{X: x + 7, Y: yy, Z: z + 1, Id: 4})
			}
			return p
		}},
		{name: "remove stone 10 below + dirt bridge underground", secs: 60, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+2, y-14, z-3, x+10, y-6, z+3, 1)
			fill(w, x+3, y-12, z-2, x+9, y-9, z+2, 0) // a room
			fill(w, x+6, y-12, z-2, x+6, y-12, z+2, 0)
			return []bot.PlanBlock{{X: x + 9, Y: y - 13, Z: z, Id: 0}, {X: x + 3, Y: y - 13, Z: z, Id: 0},
				{X: x + 5, Y: y - 9, Z: z, Id: 3}, {X: x + 6, Y: y - 9, Z: z, Id: 3}, {X: x + 7, Y: y - 9, Z: z, Id: 3}}
		}},
		{name: "dig order 8 below in a cave", secs: 40, isDig: true, dig: [3]int32{4, -11, 0}, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+1, y-12, z-3, x+8, y-5, z+3, 1)
			fill(w, x+2, y-10, z-2, x+7, y-7, z+2, 0)
			return nil
		}},
		{name: "fill a 1x1 hole 8 deep", secs: 60, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+3, y-8, z, x+3, y-1, z, 0)
			var p []bot.PlanBlock
			for yy := y - 8; yy <= y-1; yy++ {
				p = append(p, bot.PlanBlock{X: x + 3, Y: yy, Z: z, Id: 3})
			}
			return p
		}},
		{name: "floor at the bottom of an open 3x3 pit 7 deep", secs: 60, setup: func(w *World, x, y, z int32) []bot.PlanBlock {
			fill(w, x+3, y-7, z-1, x+5, y-1, z+1, 0)
			var p []bot.PlanBlock
			for xx := x + 3; xx <= x+5; xx++ {
				for zz := z - 1; zz <= z+1; zz++ {
					p = append(p, bot.PlanBlock{X: xx, Y: y - 7, Z: zz, Id: 4})
				}
			}
			return p
		}},
	}
	only := os.Getenv("ONLY")
	for i, s := range scs {
		if only != "" && only != fmt.Sprint(i) {
			continue
		}
		name := fmt.Sprintf("b%d", i)
		var x, y, z int32
		var plan []bot.PlanBlock
		msg := on(world, func() string {
			b := bot.Bots.Get(name)
			if err := bot.Bots.Spawn(world, b, fmt.Sprintf("1.2.3.%d", i)); err != nil {
				return "spawn: " + err.Error()
			}
			// spread them out: each scenario in its own spot, on a flat patch
			x, y, z = int32(200*i+40), 70, 40
			fill(world, x-6, 1, z-6, x+14, y-1, z+8, 1)
			fill(world, x-6, y-1, z-6, x+14, y-1, z+8, 3)
			fill(world, x-6, y, z-6, x+14, y+8, z+8, 0)
			bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
			bot.GiveBotForTest(b, 274, 1)
			bot.GiveBotForTest(b, 3, 64)
			bot.GiveBotForTest(b, 4, 64)
			plan = s.setup(world, x, y, z)
			for _, p := range plan {
				fmt.Println("   plan", p, "below:", world.GetBlock(p.X, byte(p.Y-1), p.Z, 0).TypeId, "loaded", world.IsLoaded(p.X, p.Z, 0))
				break
			}
			if s.isDig {
				m, err := bot.BotCommand(world, b, "dig", []string{fmt.Sprint(x + s.dig[0]), fmt.Sprint(y + s.dig[1]), fmt.Sprint(z + s.dig[2])}, "1.2.3.4")
				return fmt.Sprint(m, err)
			}
			if err := b.SetPlan(world, plan); err != nil {
				return "plan: " + err.Error()
			}
			m, err := bot.BotCommand(world, b, "build", nil, "1.2.3.4")
			fmt.Println("   dbg", bot.BotDebugBuild(world, b))
			return fmt.Sprint(m, err)
		})
		fmt.Printf("== %s: %s\n", s.name, msg)
		for k := 0; k < s.secs; k += 5 {
			time.Sleep(5 * time.Second)
			done := on(world, func() bool {
				b := bot.Bots.Get(name)
				v := b.View(world)
				fx, fy, fz := bot.BotFeetForTest(b)
				fmt.Printf("  t=%d feet=%d %d %d (rel %d %d %d) task=%s status=%q\n", k+5, fx, fy, fz, fx-x, fy-y, fz-z, v.Task.Kind, v.Status)
				return v.Task.Kind == ""
			})
			if done {
				break
			}
		}
		on(world, func() bool {
			b := bot.Bots.Get(name)
			v := b.View(world)
			for j := len(v.Log) - 1; j >= 0 && j >= len(v.Log)-6; j-- {
				fmt.Println("  log:", v.Log[j].Msg)
			}
			dug := 0
			for xx := x - 6; xx <= x+14; xx++ {
				for zz := z - 6; zz <= z+8; zz++ {
					if world.GetBlock(xx, byte(y-1), zz, 0).TypeId == 0 {
						dug++
					}
				}
			}
			fmt.Printf("  surface holes left: %d\n", dug)
			if os.Getenv("BACKUP") != "" {
				m, err := bot.BotCommand(world, b, "goto", []string{fmt.Sprint(x - 4), fmt.Sprint(y), fmt.Sprint(z + 4)}, "1.2.3.4")
				fmt.Println("  goto:", m, err)
			}
			ok := 0
			for _, p := range plan {
				if world.GetBlock(p.X, byte(p.Y), p.Z, 0).TypeId == p.Id {
					ok++
				}
			}
			if s.isDig {
				id := world.GetBlock(x+s.dig[0], byte(y+s.dig[1]), z+s.dig[2], 0).TypeId
				fmt.Printf("  RESULT dig target now id=%d\n", id)
			} else {
				fmt.Printf("  RESULT %d/%d of the plan in place\n", ok, len(plan))
			}
			return true
		})
		if os.Getenv("BACKUP") != "" {
			for k := 0; k < 30; k += 5 {
				time.Sleep(5 * time.Second)
				if on(world, func() bool {
					b := bot.Bots.Get(name)
					v := b.View(world)
					fx, fy, fz := bot.BotFeetForTest(b)
					fmt.Printf("  back t=%d rel %d %d %d task=%s log=%s\n", k+5, fx-x, fy-y, fz-z, v.Task.Kind, v.Log[0].Msg)
					return v.Task.Kind == ""
				}) {
					break
				}
			}
		}
	}
}
