package bot

// The bots as a retromc addon: retromc calls these at its load, tick and save points, for /bot and /bots, and
// for the bot page. A retromc built with -tags bots imports this package (retromc's bots.go).

import (
	"github.com/leNicDev/retromc/addon"
	"github.com/leNicDev/retromc/level"
	"github.com/leNicDev/retromc/player"
)

func init() {
	addon.Register(&addon.Addon{
		Name: "bots",
		Load: func(w *level.World) {
			w.AddChatListener(Bots.HearChat) // the bot page shows the chat
			Bots.Load(w)
		},
		Tick: TickBots,
		Save: Bots.SaveSync,
		Web:  registerBotWeb,
		Home: "/bot/",
		Commands: []addon.Command{
			{Name: "/bot", Help: "/bot <spawn | despawn | stop | kill | mine <block> [count] | come | home | deposit | give | take | status | link>",
				Run: handleBotCommand},
			{Name: "/bots", Help: "/bots <off | on | status | stop <player>> (the bot kill switch)", Mod: true,
				Run: func(w *level.World, pl *player.Player, args []string) bool {
					handleBotsAdmin(w, pl, args)
					return false
				}},
		},
	})
}
