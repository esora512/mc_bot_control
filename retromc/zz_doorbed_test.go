package retromc

import (
	"fmt"
	"github.com/esora512/mc_bot_control/bot"
	"os"
	"testing"
	"time"

	"github.com/leNicDev/retromc/constants"
)

func TestDoorBed(t *testing.T) {
	if os.Getenv("HARNESS") == "" {
		t.Skip()
	}
	world, _ := harnessWorld(t)
	name := "db"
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
		fill(world, x-10, 1, z-10, x+10, y-1, z+10, 1)
		fill(world, x-10, y-1, z-10, x+10, y-1, z+10, 3)
		fill(world, x-10, y, z-10, x+10, y+8, z+10, 0)
		// a cobblestone room 5x5 inside (x-2..x+2, z-2..z+2), roof, a door in the south wall at (x, z+3)
		fill(world, x-3, y, z-3, x+3, y+2, z+3, 4)
		fill(world, x-2, y, z-2, x+2, y+1, z+2, 0)
		PlaceDoorForTest(world, x, y, z+3)
		// a bed inside: foot at (x+2, z-2), head at (x+2, z-1) (pointing +Z: meta 0)
		world.SetBlock(x+2, byte(y), z-2, constants.NewBedBlock(0), 0)
		world.SetBlock(x+2, byte(y), z-1, constants.NewBedBlock(8), 0)
		bot.BotPlaceForTest(b, float64(x)+0.5, float64(y), float64(z)+0.5)
		bot.GiveBotForTest(b, 274, 1)
		world.TimeTick = 6000
		return true
	})
	fmt.Println("== walk out through the door (no digging allowed: cobblestone)")
	cmd("goto", fmt.Sprint(x), fmt.Sprint(y), fmt.Sprint(z+7))
	opened := false
	for k := 0; k < 200; k++ {
		time.Sleep(30 * time.Millisecond)
		st := on(world, func() string {
			b := bot.Bots.Get(name)
			fx, fy, fz := bot.BotFeetForTest(b)
			o := bot.DoorOpenForTest(world, x, y, z+3)
			if o {
				opened = true
			}
			return fmt.Sprintf("feet rel %d %d %d door open=%v task=%s", fx-x, fy-y, fz-z, o, b.View(world).Task.Kind)
		})
		if k%20 == 0 {
			fmt.Println("  ", st)
		}
	}
	fmt.Println("  door was opened on the way:", opened, " closed again now:", !on(world, func() bool { return bot.DoorOpenForTest(world, x, y, z+3) }),
		" door still there:", on(world, func() byte { return world.GetBlock(x, byte(y), z+3, 0).TypeId }) == 64)
	fmt.Println("== sleep in the daytime")
	cmd("sleep")
	fmt.Println("== at night: go back in (through the door) and sleep")
	on(world, func() bool { world.TimeTick = 14000; return true })
	cmd("sleep")
	for k := 0; k < 30; k++ {
		time.Sleep(500 * time.Millisecond)
		if on(world, func() bool { return bot.BotAsleepForTest(bot.Bots.Get(name)) }) {
			break
		}
	}
	fmt.Println("  asleep:", on(world, func() bool { return bot.BotAsleepForTest(bot.Bots.Get(name)) }), "bed spawn:", on(world, func() string {
		return fmt.Sprint(bot.BotBedSpawnForTest(bot.Bots.Get(name)))
	}))
	time.Sleep(4 * time.Second) // the server skips the night after 30 ticks of sleep
	fmt.Println(on(world, func() string {
		b := bot.Bots.Get(name)
		v := b.View(world)
		fx, fy, fz := bot.BotFeetForTest(b)
		return fmt.Sprintf("  time=%d asleep=%v feet rel %d %d %d log: %s | %s", world.TimeTick%24000, bot.BotAsleepForTest(b), fx-x, fy-y, fz-z, v.Log[0].Msg, v.Log[1].Msg)
	}))
	fmt.Println("== respawn: back at its bed")
	cmd("kill")
	time.Sleep(2 * time.Second)
	cmd("spawn")
	time.Sleep(2 * time.Second)
	fmt.Println(on(world, func() string {
		b := bot.Bots.Get(name)
		v := b.View(world)
		return fmt.Sprintf("  pos %.1f %.1f %.1f (bed at %d %d %d) log: %s", v.X, v.Y, v.Z, x+2, y, z-1, v.Log[0].Msg)
	}))
}
