package retromc

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/esora512/mc_bot_control/bot"
)

// TestHouse: bigger plans, like the ones people draw on the page: a house with a door and a flat roof, a tall
// tower, a beam sticking out. The bot builds every block of them.
func TestHouse(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	type plan struct {
		name   string
		blocks func(x, y, z int32) []bot.PlanBlock
		secs   int
	}
	box := func(x0, y0, z0, x1, y1, z1 int32, keep func(x, y, z int32) bool) []bot.PlanBlock {
		var p []bot.PlanBlock
		for x := x0; x <= x1; x++ {
			for y := y0; y <= y1; y++ {
				for z := z0; z <= z1; z++ {
					if keep(x, y, z) {
						p = append(p, bot.PlanBlock{X: x, Y: y, Z: z, Id: 4})
					}
				}
			}
		}
		return p
	}
	plans := []plan{
		{"house 7x7, walls 4 high, a door, a flat roof", func(x, y, z int32) []bot.PlanBlock {
			x0, z0 := x+3, z-3
			return box(x0, y, z0, x0+6, y+4, z0+6, func(xx, yy, zz int32) bool {
				wall := xx == x0 || xx == x0+6 || zz == z0 || zz == z0+6
				door := xx == x0 && zz == z0+3 && yy < y+2
				return (yy == y+4 || wall) && !door
			})
		}, 240},
		{"tower 2x2, 10 high", func(x, y, z int32) []bot.PlanBlock {
			return box(x+3, y, z, x+4, y+9, z+1, func(int32, int32, int32) bool { return true })
		}, 150},
		{"a beam 4 out from a pillar, 3 up", func(x, y, z int32) []bot.PlanBlock {
			p := box(x+3, y, z, x+3, y+2, z, func(int32, int32, int32) bool { return true })
			return append(p, box(x+4, y+2, z, x+7, y+2, z, func(int32, int32, int32) bool { return true })...)
		}, 90},
	}
	only := os.Getenv("ONLY")
	failed := 0
	for i, pl := range plans {
		if only != "" && only != fmt.Sprint(i) {
			continue
		}
		name := fmt.Sprintf("h%d", i)
		x, y, z := int32(-300*i-300), int32(70), int32(-300)
		var blocks []bot.PlanBlock
		fmt.Printf("== %s: %s\n", pl.name, on(world, func() string {
			b := bot.Bots.Get(name)
			if err := bot.Bots.Spawn(world, b, fmt.Sprintf("1.2.4.%d", i)); err != nil {
				return "spawn: " + err.Error()
			}
			fill(world, x-10, 1, z-10, x+18, y-1, z+12, 1)
			fill(world, x-10, y-1, z-10, x+18, y-1, z+12, 3)
			fill(world, x-10, y, z-10, x+18, y+16, z+12, 0)
			bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
			bot.GiveBotForTest(b, 274, 1)
			for k := 0; k < 4; k++ {
				bot.GiveBotForTest(b, 4, 64)
			}
			bot.GiveBotForTest(b, 3, 64)
			blocks = pl.blocks(x, y, z)
			if err := b.SetPlan(world, blocks); err != nil {
				return "plan: " + err.Error()
			}
			m, err := bot.BotCommand(world, b, "build", nil, "1.2.3.4")
			return fmt.Sprint(m, " ", err)
		}))
		for k := 0; k < pl.secs; k += 5 {
			time.Sleep(5 * time.Second)
			if on(world, func() bool {
				b := bot.Bots.Get(name)
				v := b.View(world)
				fx, fy, fz := bot.BotFeetForTest(b)
				if k%30 == 25 {
					fmt.Printf("  t=%d rel %d %d %d task=%s status=%q\n", k+5, fx-x, fy-y, fz-z, v.Task.Kind, v.Status)
				}
				return v.Task.Kind == ""
			}) {
				break
			}
		}
		on(world, func() bool {
			b := bot.Bots.Get(name)
			v := b.View(world)
			for j := len(v.Log) - 1; j >= 0 && j >= len(v.Log)-4; j-- {
				fmt.Println("  log:", v.Log[j].Msg)
			}
			ok := 0
			var missing []string
			for _, p := range blocks {
				if world.GetBlock(p.X, byte(p.Y), p.Z, 0).TypeId == byte(p.Id) {
					ok++
				} else {
					missing = append(missing, fmt.Sprintf("%d %d %d=%d", p.X-x, p.Y-y, p.Z-z, world.GetBlock(p.X, byte(p.Y), p.Z, 0).TypeId))
				}
			}
			fx, fy, fz := bot.BotFeetForTest(b)
			fmt.Printf("  RESULT %d/%d built, task=%q, bot at rel %d %d %d; missing (rel): %v\n", ok, len(blocks), v.Task.Kind, fx-x, fy-y, fz-z, missing)
			if ok != len(blocks) {
				failed++
			}
			return true
		})
	}
	if failed > 0 {
		t.Errorf("%d plan(s) not finished", failed)
	}
}
