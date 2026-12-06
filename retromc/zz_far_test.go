package retromc

import (
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/esora512/mc_bot_control/bot"
)

// TestFarWalk: told to walk 200 blocks away with only x and z, over land nobody has loaded yet, the bot gets there
// and finds the height to stand at by itself.
func TestFarWalk(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "far"
	on(world, func() bool {
		bot.Bots.Spawn(world, bot.Bots.Get(name), "1.2.3.2")
		world.TimeTick = 1000
		return true
	})
	time.Sleep(2 * time.Second)
	feet := func() (int32, int32, int32) {
		return bot.BotFeetForTest(bot.Bots.Get(name))
	}
	x0, _, z0 := on(world, func() [3]int32 { x, y, z := feet(); return [3]int32{x, y, z} })[0], 0, on(world, func() int32 { _, _, z := feet(); return z })
	gx, gz := x0+200, z0
	fmt.Println("  goal column loaded before:", on(world, func() bool { return world.IsLoaded(gx, gz, 0) }))
	fmt.Println(">", on(world, func() string {
		m, err := bot.BotCommand(world, bot.Bots.Get(name), "goto", []string{fmt.Sprint(gx), fmt.Sprint(gz)}, "1.2.3.4")
		return fmt.Sprint(m, " ", err)
	}))
	var last string
	for k := 0; k < 180; k++ {
		time.Sleep(time.Second)
		st := on(world, func() string {
			b := bot.Bots.Get(name)
			x, y, z := feet()
			v := b.View(world)
			return fmt.Sprintf("at %d %d %d, %.0f to go, task %q, %s", x, y, z, math.Hypot(float64(gx-x), float64(gz-z)), v.Task.Kind, v.Status)
		})
		if k%15 == 0 {
			fmt.Println("  ", st)
		}
		last = st
		if on(world, func() string { return bot.Bots.Get(name).View(world).Task.Kind }) == "" {
			break
		}
	}
	fmt.Println("  end:", last)
	x, _, z := on(world, func() [3]int32 { x, y, z := feet(); return [3]int32{x, y, z} })[0], 0, on(world, func() int32 { _, _, z := feet(); return z })
	if d := math.Hypot(float64(gx-x), float64(gz-z)); d > 3 {
		t.Errorf("stopped %.0f blocks short of the goal", d)
	}
}
