// Command bpp is the bots as a Betrock++ addon: build it as a shared library (../build-bpp.sh) and put it in the
// server's addons folder. It needs Betrock++'s addon API 7.
package main

/*
#include "api.h"
*/
import "C"

import (
	"fmt"
	"os"
	"strings"
	"unsafe"

	"github.com/esora512/mc_bot_control/bot"
)

func main() {}

const (
	cmdBot = iota
	cmdBots
)

//export goLoad
func goLoad() {
	if s := os.Getenv("BOT_SPAWN"); s != "" {
		var p [3]float64
		if n, _ := fmt.Sscanf(s, "%f,%f,%f", &p[0], &p[1], &p[2]); n == 3 {
			world.spawn = &p
		}
	}
	world.AddChatListener(bot.Bots.HearChat)
	world.Enqueue(func() { bot.Bots.Load(world) }) // on the first tick: the worlds aren't loaded yet
	reg := func(name, help string, op bool, id int) {
		n, h := cs(name), cs(help)
		C.bpRegisterCommand(n, h, C.bool(op), C.int(id))
		C.free(unsafe.Pointer(n))
		C.free(unsafe.Pointer(h))
	}
	reg("bot", "spawn | despawn | stop | kill | mine <block> [count] | come | home | deposit | give | take | status | link", false, cmdBot)
	reg("bots", "off | on | status | stop <player> (the bot kill switch)", true, cmdBots)
	addr := os.Getenv("BOT_WEB_ADDR")
	if addr == "" {
		addr = "localhost:8080"
	}
	bot.StartWeb(world, addr)
}

//export goUnload
func goUnload() { bot.Bots.SaveSync(world) }

//export goTick
func goTick() {
	world.turn()
	if world.tick%(20*60) == 0 {
		bot.Bots.SaveSync(world)
	}
}

//export goJoin
func goJoin(p *C.bp_player, joined C.int) {
	name := goString(C.bpUsername(p))
	if strings.HasPrefix(name, "~") {
		return
	}
	if joined != 0 {
		world.hear(name, name+" joined the game", true)
	} else {
		world.hear(name, name+" left the game", true)
	}
}

//export goChat
func goChat(p *C.bp_player, msg *C.char) {
	world.hear(goString(C.bpUsername(p)), goString(msg), false)
}

//export goDamage
func goDamage(e, by *C.bp_entity, amount C.int, kind C.bp_damage_type) {
	world.damaged(e, by, kind)
}

//export goCommand
func goCommand(ctx *C.bp_cmd_action_ctx, id C.int) {
	var args []string
	a := cs("args")
	if s := C.bpStringArg(ctx, a); s != nil {
		args = strings.Fields(C.GoString(s))
	}
	C.free(unsafe.Pointer(a))
	e := C.bpExecutor(ctx)
	var p *C.bp_player
	if e != nil {
		p = C.bpToPlayer(e)
	}
	if id == cmdBots {
		name := "console"
		if p != nil {
			name = goString(C.bpUsername(p))
		}
		bot.HandleBotsAdmin(world, name, args)
		return
	}
	if p == nil {
		m := cs("Only players have bots")
		C.bpFeedback(ctx, m)
		C.free(unsafe.Pointer(m))
		return
	}
	by := world.bodyOf(p)
	bot.HandleBotCommand(world, by, "", args)
	world.Sync(by)
}
